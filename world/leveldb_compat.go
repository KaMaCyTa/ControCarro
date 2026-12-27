//   _____            _             _____
//  / ____|          | |           / ____|
// | |     ___  _ __ | |_ _ __ ___| |     __ _ _ __ _ __ ___
// | |    / _ \| '_ \| __| '__/ _ \ |    / _` | '__| '__/ _ \
// | |___| (_) | | | | |_| | | (_) | |___| (_| | |  | | | (_) |
//  \_____\___/|_| |_|\__|_|  \___/ \_____\__,_|_|  |_|  \___/
// author: vk.com/kamacyta

package world

import (
	"bytes"
	"compress/zlib"
	"encoding/binary"
	"fmt"
	"hash/crc32"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
)

const (
	ldbBlockSize       = 32768
	ldbTableMagic      = uint64(0xdb4775248b80fb57)
	ldbTableFooterSize = 48
	ldbRestartInterval = 16
	ldbDataBlockTarget = 16 * 1024

	ldbCompressionNone = byte(0)
	ldbCompressionZlib = byte(2)

	ldbValueTypeDeletion = byte(0)
	ldbValueTypeValue    = byte(1)
)

var ldbCRC32CTable = crc32.MakeTable(crc32.Castagnoli)

type levelDBKV struct {
	Key   []byte
	Value []byte
}

type ldbBlockHandle struct {
	Offset uint64
	Size   uint64
}

type levelDBTable struct {
	path       string
	index      []levelDBIndexEntry
	fileSize   int64
	smallest   []byte
	largest    []byte
	sequence   uint64
	fileNumber uint64
}

type levelDBIndexEntry struct {
	LastUserKey []byte
	Handle      ldbBlockHandle
}

type ldbLookupStatus uint8

const (
	ldbNotFound ldbLookupStatus = iota
	ldbFoundValue
	ldbFoundDeleted
)

type levelDBSnapshot struct {
	mu             sync.RWMutex
	dir            string
	manifestPath   string
	tables         []*levelDBTable
	overlay        map[string]*[]byte
	lastSequence   uint64
	logNumber      uint64
	nextFileNumber uint64
}

func ldbPutUvarint(dst []byte, v uint64) []byte {
	for v >= 0x80 {
		dst = append(dst, byte(v)|0x80)
		v >>= 7
	}
	return append(dst, byte(v))
}

func ldbReadUvarint(src []byte, pos *int) (uint64, error) {
	var v uint64
	for shift := uint(0); shift < 64; shift += 7 {
		if *pos >= len(src) {
			return 0, io.ErrUnexpectedEOF
		}
		b := src[*pos]
		(*pos)++
		v |= uint64(b&0x7f) << shift
		if b < 0x80 {
			return v, nil
		}
	}
	return 0, fmt.Errorf("leveldb varint overflow")
}

func ldbSharedPrefix(a, b []byte) int {
	n := len(a)
	if len(b) < n {
		n = len(b)
	}
	for i := 0; i < n; i++ {
		if a[i] != b[i] {
			return i
		}
	}
	return n
}

func ldbInternalKey(user []byte, seq uint64, valueType byte) []byte {
	out := make([]byte, 0, len(user)+8)
	out = append(out, user...)
	var trailer [8]byte
	binary.LittleEndian.PutUint64(trailer[:], (seq<<8)|uint64(valueType))
	out = append(out, trailer[:]...)
	return out
}

func ldbParseInternalKey(internal []byte) (user []byte, sequence uint64, valueType byte, err error) {
	if len(internal) < 8 {
		return nil, 0, 0, fmt.Errorf("leveldb internal key too short: %d", len(internal))
	}
	trailer := binary.LittleEndian.Uint64(internal[len(internal)-8:])
	return internal[:len(internal)-8], trailer >> 8, byte(trailer & 0xff), nil
}

func ldbUserKey(internal []byte) ([]byte, error) {
	user, _, _, err := ldbParseInternalKey(internal)
	return user, err
}

func ldbEncodeBlock(entries []levelDBKV) []byte {
	var out []byte
	restarts := []uint32{0}
	var prev []byte
	counter := 0
	for _, e := range entries {
		shared := 0
		if counter < ldbRestartInterval {
			shared = ldbSharedPrefix(prev, e.Key)
		} else {
			restarts = append(restarts, uint32(len(out)))
			counter = 0
		}
		nonShared := len(e.Key) - shared
		out = ldbPutUvarint(out, uint64(shared))
		out = ldbPutUvarint(out, uint64(nonShared))
		out = ldbPutUvarint(out, uint64(len(e.Value)))
		out = append(out, e.Key[shared:]...)
		out = append(out, e.Value...)
		prev = e.Key
		counter++
	}
	for _, r := range restarts {
		var tmp [4]byte
		binary.LittleEndian.PutUint32(tmp[:], r)
		out = append(out, tmp[:]...)
	}
	var count [4]byte
	binary.LittleEndian.PutUint32(count[:], uint32(len(restarts)))
	out = append(out, count[:]...)
	return out
}

func ldbDecodeBlock(data []byte) ([]levelDBKV, error) {
	if len(data) < 4 {
		return nil, fmt.Errorf("leveldb block too short")
	}
	restartCount := int(binary.LittleEndian.Uint32(data[len(data)-4:]))
	if restartCount <= 0 || len(data) < 4+restartCount*4 {
		return nil, fmt.Errorf("leveldb bad restart count %d", restartCount)
	}
	limit := len(data) - 4 - restartCount*4
	pos := 0
	var prev []byte
	var out []levelDBKV
	for pos < limit {
		shared64, err := ldbReadUvarint(data[:limit], &pos)
		if err != nil {
			return nil, err
		}
		nonShared64, err := ldbReadUvarint(data[:limit], &pos)
		if err != nil {
			return nil, err
		}
		valueLen64, err := ldbReadUvarint(data[:limit], &pos)
		if err != nil {
			return nil, err
		}
		shared, nonShared, valueLen := int(shared64), int(nonShared64), int(valueLen64)
		if shared > len(prev) || nonShared < 0 || valueLen < 0 || pos+nonShared+valueLen > limit {
			return nil, fmt.Errorf("leveldb malformed block entry")
		}
		key := make([]byte, shared+nonShared)
		copy(key, prev[:shared])
		copy(key[shared:], data[pos:pos+nonShared])
		pos += nonShared
		value := append([]byte(nil), data[pos:pos+valueLen]...)
		pos += valueLen
		out = append(out, levelDBKV{Key: key, Value: value})
		prev = key
	}
	if pos != limit {
		return nil, fmt.Errorf("leveldb block ended at %d, entries end at %d", pos, limit)
	}
	return out, nil
}

func ldbMaskCRC(crc uint32) uint32 {
	return ((crc >> 15) | (crc << 17)) + 0xa282ead8
}

func ldbBlockCRC(payload []byte, compression byte) uint32 {
	crc := crc32.Update(0, ldbCRC32CTable, payload)
	crc = crc32.Update(crc, ldbCRC32CTable, []byte{compression})
	return ldbMaskCRC(crc)
}

func ldbCompressBlock(raw []byte) ([]byte, byte, error) {
	var b bytes.Buffer
	zw, err := zlib.NewWriterLevel(&b, zlib.BestSpeed)
	if err != nil {
		return nil, 0, err
	}
	if _, err := zw.Write(raw); err != nil {
		_ = zw.Close()
		return nil, 0, err
	}
	if err := zw.Close(); err != nil {
		return nil, 0, err
	}

	if b.Len()+8 >= len(raw) {
		return raw, ldbCompressionNone, nil
	}
	return b.Bytes(), ldbCompressionZlib, nil
}

func ldbWritePhysicalBlock(f *os.File, raw []byte) (ldbBlockHandle, error) {
	off, err := f.Seek(0, io.SeekCurrent)
	if err != nil {
		return ldbBlockHandle{}, err
	}
	payload, compression, err := ldbCompressBlock(raw)
	if err != nil {
		return ldbBlockHandle{}, err
	}
	if _, err := f.Write(payload); err != nil {
		return ldbBlockHandle{}, err
	}
	var trailer [5]byte
	trailer[0] = compression
	binary.LittleEndian.PutUint32(trailer[1:], ldbBlockCRC(payload, compression))
	if _, err := f.Write(trailer[:]); err != nil {
		return ldbBlockHandle{}, err
	}
	return ldbBlockHandle{Offset: uint64(off), Size: uint64(len(payload))}, nil
}

func ldbEncodeHandle(h ldbBlockHandle) []byte {
	var out []byte
	out = ldbPutUvarint(out, h.Offset)
	out = ldbPutUvarint(out, h.Size)
	return out
}

func ldbDecodeHandle(src []byte, pos *int) (ldbBlockHandle, error) {
	off, err := ldbReadUvarint(src, pos)
	if err != nil {
		return ldbBlockHandle{}, err
	}
	sz, err := ldbReadUvarint(src, pos)
	if err != nil {
		return ldbBlockHandle{}, err
	}
	return ldbBlockHandle{Offset: off, Size: sz}, nil
}

func ldbWriteTable(path string, userEntries []levelDBKV) (fileSize int64, smallest, largest []byte, sequence uint64, err error) {
	entries := make([]levelDBKV, len(userEntries))
	for i, e := range userEntries {
		entries[i] = levelDBKV{Key: append([]byte(nil), e.Key...), Value: append([]byte(nil), e.Value...)}
	}
	sort.Slice(entries, func(i, j int) bool { return bytes.Compare(entries[i].Key, entries[j].Key) < 0 })

	if len(entries) > 1 {
		dedup := entries[:0]
		for _, e := range entries {
			if len(dedup) != 0 && bytes.Equal(dedup[len(dedup)-1].Key, e.Key) {
				dedup[len(dedup)-1] = e
			} else {
				dedup = append(dedup, e)
			}
		}
		entries = dedup
	}

	f, err := os.OpenFile(path, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0644)
	if err != nil {
		return 0, nil, nil, 0, err
	}
	defer func() {
		if closeErr := f.Close(); err == nil && closeErr != nil {
			err = closeErr
		}
	}()

	var internal []levelDBKV
	sequence = uint64(len(entries))
	for i, e := range entries {
		seq := uint64(len(entries) - i)
		internal = append(internal, levelDBKV{Key: ldbInternalKey(e.Key, seq, ldbValueTypeValue), Value: e.Value})
	}
	if len(internal) != 0 {
		smallest = append([]byte(nil), internal[0].Key...)
		largest = append([]byte(nil), internal[len(internal)-1].Key...)
	}

	var indexEntries []levelDBKV
	for start := 0; start < len(internal); {
		end := start
		estimate := 0
		for end < len(internal) {
			e := internal[end]
			estimate += len(e.Key) + len(e.Value) + 12
			end++
			if estimate >= ldbDataBlockTarget {
				break
			}
		}
		block := ldbEncodeBlock(internal[start:end])
		h, werr := ldbWritePhysicalBlock(f, block)
		if werr != nil {
			return 0, nil, nil, 0, werr
		}

		indexEntries = append(indexEntries, levelDBKV{Key: append([]byte(nil), internal[end-1].Key...), Value: ldbEncodeHandle(h)})
		start = end
	}

	metaHandle, err := ldbWritePhysicalBlock(f, ldbEncodeBlock(nil))
	if err != nil {
		return 0, nil, nil, 0, err
	}
	indexHandle, err := ldbWritePhysicalBlock(f, ldbEncodeBlock(indexEntries))
	if err != nil {
		return 0, nil, nil, 0, err
	}

	footer := make([]byte, 0, ldbTableFooterSize)
	footer = append(footer, ldbEncodeHandle(metaHandle)...)
	footer = append(footer, ldbEncodeHandle(indexHandle)...)
	if len(footer) > 40 {
		return 0, nil, nil, 0, fmt.Errorf("leveldb footer handles too large")
	}
	footer = append(footer, make([]byte, 40-len(footer))...)
	var magic [8]byte
	binary.LittleEndian.PutUint64(magic[:], ldbTableMagic)
	footer = append(footer, magic[:]...)
	if _, err := f.Write(footer); err != nil {
		return 0, nil, nil, 0, err
	}
	if err := f.Sync(); err != nil {
		return 0, nil, nil, 0, err
	}
	st, err := f.Stat()
	if err != nil {
		return 0, nil, nil, 0, err
	}
	return st.Size(), smallest, largest, sequence, nil
}

func ldbAppendVersionTag(dst []byte, tag uint64, value uint64) []byte {
	dst = ldbPutUvarint(dst, tag)
	dst = ldbPutUvarint(dst, value)
	return dst
}

func ldbAppendLengthPrefixed(dst []byte, value []byte) []byte {
	dst = ldbPutUvarint(dst, uint64(len(value)))
	return append(dst, value...)
}

func ldbWriteLogRecord(f *os.File, data []byte) error {
	first := true
	for len(data) > 0 {
		off, err := f.Seek(0, io.SeekCurrent)
		if err != nil {
			return err
		}
		left := ldbBlockSize - int(off%ldbBlockSize)
		if left < 7 {
			if _, err := f.Write(make([]byte, left)); err != nil {
				return err
			}
			continue
		}
		n := len(data)
		if n > left-7 {
			n = left - 7
		}
		fragment := data[:n]
		last := n == len(data)
		var recordType byte
		switch {
		case first && last:
			recordType = 1
		case first:
			recordType = 2
		case last:
			recordType = 4
		default:
			recordType = 3
		}
		crc := crc32.Update(0, ldbCRC32CTable, []byte{recordType})
		crc = crc32.Update(crc, ldbCRC32CTable, fragment)
		var header [7]byte
		binary.LittleEndian.PutUint32(header[:4], ldbMaskCRC(crc))
		binary.LittleEndian.PutUint16(header[4:6], uint16(len(fragment)))
		header[6] = recordType
		if _, err := f.Write(header[:]); err != nil {
			return err
		}
		if _, err := f.Write(fragment); err != nil {
			return err
		}
		data = data[n:]
		first = false
	}
	return nil
}

func ldbWriteManifest(path string, tableNumber, logNumber uint64, fileSize uint64, smallest, largest []byte, lastSequence uint64) error {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	defer f.Close()

	var comparator []byte
	comparator = ldbPutUvarint(comparator, 1)
	comparator = ldbAppendLengthPrefixed(comparator, []byte("leveldb.BytewiseComparator"))
	if err := ldbWriteLogRecord(f, comparator); err != nil {
		return err
	}

	var edit []byte
	edit = ldbAppendVersionTag(edit, 2, logNumber)
	edit = ldbAppendVersionTag(edit, 9, 0)
	nextFile := tableNumber + 1
	if logNumber >= nextFile {
		nextFile = logNumber + 1
	}
	edit = ldbAppendVersionTag(edit, 3, nextFile)
	edit = ldbAppendVersionTag(edit, 4, lastSequence)
	if fileSize != 0 && len(smallest) != 0 && len(largest) != 0 {
		edit = ldbPutUvarint(edit, 7)
		edit = ldbPutUvarint(edit, 0)
		edit = ldbPutUvarint(edit, tableNumber)
		edit = ldbPutUvarint(edit, fileSize)
		edit = ldbAppendLengthPrefixed(edit, smallest)
		edit = ldbAppendLengthPrefixed(edit, largest)
	}
	if err := ldbWriteLogRecord(f, edit); err != nil {
		return err
	}
	return f.Sync()
}

func stageLevelDBDirectory(dir string, entries []levelDBKV) (string, error) {
	parent := filepath.Dir(dir)
	base := filepath.Base(dir)
	newDir := filepath.Join(parent, base+".new")
	_ = os.RemoveAll(newDir)
	if err := os.MkdirAll(newDir, 0755); err != nil {
		return "", err
	}
	ok := false
	defer func() {
		if !ok {
			_ = os.RemoveAll(newDir)
		}
	}()

	const manifestNumber = uint64(4)
	const tableNumber = uint64(5)
	const logNumber = uint64(6)
	tablePath := filepath.Join(newDir, fmt.Sprintf("%06d.ldb", tableNumber))
	fileSize, smallest, largest, seq, err := ldbWriteTable(tablePath, entries)
	if err != nil {
		return "", err
	}
	manifestName := fmt.Sprintf("MANIFEST-%06d", manifestNumber)
	if err := ldbWriteManifest(filepath.Join(newDir, manifestName), tableNumber, logNumber, uint64(fileSize), smallest, largest, seq); err != nil {
		return "", err
	}
	if err := os.WriteFile(filepath.Join(newDir, "CURRENT"), []byte(manifestName+"\n"), 0644); err != nil {
		return "", err
	}
	if err := os.WriteFile(filepath.Join(newDir, fmt.Sprintf("%06d.log", logNumber)), nil, 0644); err != nil {
		return "", err
	}
	if err := os.WriteFile(filepath.Join(newDir, "LOCK"), nil, 0644); err != nil {
		return "", err
	}
	ok = true
	return newDir, nil
}

func commitLevelDBDirectory(dir, newDir string) error {
	parent := filepath.Dir(dir)
	base := filepath.Base(dir)
	oldDir := filepath.Join(parent, base+".old")
	_ = os.RemoveAll(oldDir)
	if _, err := os.Stat(dir); err == nil {
		if err := renameWithRetry(dir, oldDir); err != nil {
			_ = os.RemoveAll(newDir)
			return err
		}
	} else if !os.IsNotExist(err) {
		_ = os.RemoveAll(newDir)
		return err
	}
	if err := renameWithRetry(newDir, dir); err != nil {
		if _, oldErr := os.Stat(oldDir); oldErr == nil {
			_ = renameWithRetry(oldDir, dir)
		}
		_ = os.RemoveAll(newDir)
		return err
	}
	_ = os.RemoveAll(oldDir)
	return nil
}

func writeLevelDBDirectory(dir string, entries []levelDBKV) error {
	newDir, err := stageLevelDBDirectory(dir, entries)
	if err != nil {
		return err
	}
	return commitLevelDBDirectory(dir, newDir)
}

func recoverLevelDBSwap(dir string) error {
	oldDir := dir + ".old"
	newDir := dir + ".new"
	if _, err := os.Stat(dir); os.IsNotExist(err) {
		if _, oldErr := os.Stat(oldDir); oldErr == nil {
			if err := renameWithRetry(oldDir, dir); err != nil {
				return err
			}
		}
	}
	_ = os.RemoveAll(newDir)
	if _, err := os.Stat(dir); err == nil {
		_ = os.RemoveAll(oldDir)
	}
	return nil
}

func ldbDecodeBlockSliceReuse(fileData []byte, name string, h ldbBlockHandle, zr *io.ReadCloser, outBuf *bytes.Buffer) ([]byte, error) {
	n := uint64(len(fileData))
	if h.Offset > n || n-h.Offset < 5 || h.Size > n-h.Offset-5 {
		return nil, fmt.Errorf("leveldb block outside %s", name)
	}
	payload := fileData[h.Offset : h.Offset+h.Size]
	compression := fileData[h.Offset+h.Size]
	wantCRC := binary.LittleEndian.Uint32(fileData[h.Offset+h.Size+1 : h.Offset+h.Size+5])
	if got := ldbBlockCRC(payload, compression); got != wantCRC {
		return nil, fmt.Errorf("leveldb block checksum mismatch in %s", name)
	}
	switch compression {
	case ldbCompressionNone:
		return payload, nil
	case ldbCompressionZlib:
		if *zr == nil {
			r, err := zlib.NewReader(bytes.NewReader(payload))
			if err != nil {
				return nil, err
			}
			*zr = r
		} else {
			if err := (*zr).(zlib.Resetter).Reset(bytes.NewReader(payload), nil); err != nil {
				return nil, err
			}
		}
		outBuf.Reset()
		if _, err := outBuf.ReadFrom(*zr); err != nil {
			return nil, err
		}
		return outBuf.Bytes(), nil
	default:
		return nil, fmt.Errorf("unsupported leveldb compression type %d", compression)
	}
}

func ldbDecodeBlockSlice(fileData []byte, name string, h ldbBlockHandle) ([]byte, error) {
	n := uint64(len(fileData))
	if h.Offset > n || n-h.Offset < 5 || h.Size > n-h.Offset-5 {
		return nil, fmt.Errorf("leveldb block outside %s", name)
	}
	payload := fileData[h.Offset : h.Offset+h.Size]
	compression := fileData[h.Offset+h.Size]
	wantCRC := binary.LittleEndian.Uint32(fileData[h.Offset+h.Size+1 : h.Offset+h.Size+5])
	if got := ldbBlockCRC(payload, compression); got != wantCRC {
		return nil, fmt.Errorf("leveldb block checksum mismatch in %s", name)
	}
	switch compression {
	case ldbCompressionNone:
		return append([]byte(nil), payload...), nil
	case ldbCompressionZlib:
		zr, err := zlib.NewReader(bytes.NewReader(payload))
		if err != nil {
			return nil, err
		}
		defer zr.Close()
		return io.ReadAll(zr)
	default:
		return nil, fmt.Errorf("unsupported leveldb compression type %d", compression)
	}
}

func ldbReadBlock(path string, h ldbBlockHandle) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		return nil, err
	}
	if h.Offset > uint64(st.Size()) || uint64(st.Size())-h.Offset < 5 || h.Size > uint64(st.Size())-h.Offset-5 {
		return nil, fmt.Errorf("leveldb block outside %s", filepath.Base(path))
	}
	buf := make([]byte, h.Size+5)
	if _, err := f.ReadAt(buf, int64(h.Offset)); err != nil {
		return nil, err
	}
	payload := buf[:h.Size]
	compression := buf[h.Size]
	wantCRC := binary.LittleEndian.Uint32(buf[h.Size+1:])
	if got := ldbBlockCRC(payload, compression); got != wantCRC {
		return nil, fmt.Errorf("leveldb block checksum mismatch in %s", filepath.Base(path))
	}
	switch compression {
	case ldbCompressionNone:
		return append([]byte(nil), payload...), nil
	case ldbCompressionZlib:
		zr, err := zlib.NewReader(bytes.NewReader(payload))
		if err != nil {
			return nil, err
		}
		defer zr.Close()
		return io.ReadAll(zr)
	default:
		return nil, fmt.Errorf("unsupported leveldb compression type %d", compression)
	}
}

func openLevelDBTable(path string) (*levelDBTable, error) {
	st, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	if st.Size() < ldbTableFooterSize {
		return nil, fmt.Errorf("leveldb table %s too short", filepath.Base(path))
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	footer := make([]byte, ldbTableFooterSize)
	_, err = f.ReadAt(footer, st.Size()-ldbTableFooterSize)
	_ = f.Close()
	if err != nil {
		return nil, err
	}
	if binary.LittleEndian.Uint64(footer[40:48]) != ldbTableMagic {
		return nil, fmt.Errorf("bad leveldb table magic in %s", filepath.Base(path))
	}
	pos := 0
	_, err = ldbDecodeHandle(footer[:40], &pos)
	if err != nil {
		return nil, err
	}
	indexHandle, err := ldbDecodeHandle(footer[:40], &pos)
	if err != nil {
		return nil, err
	}
	indexRaw, err := ldbReadBlock(path, indexHandle)
	if err != nil {
		return nil, err
	}
	indexBlock, err := ldbDecodeBlock(indexRaw)
	if err != nil {
		return nil, err
	}
	t := &levelDBTable{path: path, fileSize: st.Size()}
	for _, e := range indexBlock {
		user, err := ldbUserKey(e.Key)
		if err != nil {
			return nil, err
		}
		p := 0
		h, err := ldbDecodeHandle(e.Value, &p)
		if err != nil {
			return nil, err
		}
		if h.Offset > uint64(st.Size()) || uint64(st.Size())-h.Offset < 5 || h.Size > uint64(st.Size())-h.Offset-5 {
			return nil, fmt.Errorf("invalid LevelDB table handle in %s (offset=%d size=%d file=%d)", filepath.Base(path), h.Offset, h.Size, st.Size())
		}
		t.index = append(t.index, levelDBIndexEntry{LastUserKey: append([]byte(nil), user...), Handle: h})
	}
	return t, nil
}

type ldbManifestState struct {
	logNumber      uint64
	prevLogNumber  uint64
	nextFileNumber uint64
	lastSequence   uint64
	files          map[uint64]bool
}

func ldbReadLogRecords(path string) ([][]byte, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var out [][]byte
	var fragmented []byte
	assembling := false
	for off := 0; off < len(data); {
		blockOff := off % ldbBlockSize
		remain := ldbBlockSize - blockOff
		if remain < 7 {
			off += remain
			continue
		}
		if off+7 > len(data) {
			break
		}
		wantCRC := binary.LittleEndian.Uint32(data[off : off+4])
		n := int(binary.LittleEndian.Uint16(data[off+4 : off+6]))
		typ := data[off+6]
		off += 7
		if wantCRC == 0 && n == 0 && typ == 0 {
			off += ldbBlockSize - (off % ldbBlockSize)
			if off%ldbBlockSize == 0 && off > len(data) {
				off = len(data)
			}
			continue
		}
		if n < 0 || off+n > len(data) || n > remain-7 {
			return nil, fmt.Errorf("malformed leveldb log record in %s", filepath.Base(path))
		}
		payload := data[off : off+n]
		off += n
		crc := crc32.Update(0, ldbCRC32CTable, []byte{typ})
		crc = crc32.Update(crc, ldbCRC32CTable, payload)
		if ldbMaskCRC(crc) != wantCRC {
			return nil, fmt.Errorf("leveldb log checksum mismatch in %s", filepath.Base(path))
		}
		switch typ {
		case 1:
			out = append(out, append([]byte(nil), payload...))
			assembling = false
			fragmented = nil
		case 2:
			fragmented = append(fragmented[:0], payload...)
			assembling = true
		case 3:
			if !assembling {
				return nil, fmt.Errorf("orphan middle leveldb log fragment")
			}
			fragmented = append(fragmented, payload...)
		case 4:
			if !assembling {
				return nil, fmt.Errorf("orphan last leveldb log fragment")
			}
			fragmented = append(fragmented, payload...)
			out = append(out, append([]byte(nil), fragmented...))
			assembling = false
			fragmented = nil
		default:
			return nil, fmt.Errorf("unknown leveldb log record type %d", typ)
		}
	}
	if assembling {
		return nil, fmt.Errorf("truncated fragmented leveldb log record")
	}
	return out, nil
}

func ldbParseManifest(path string) (ldbManifestState, error) {
	state := ldbManifestState{files: make(map[uint64]bool)}
	records, err := ldbReadLogRecords(path)
	if err != nil {
		return state, err
	}
	for _, edit := range records {
		pos := 0
		for pos < len(edit) {
			tag, err := ldbReadUvarint(edit, &pos)
			if err != nil {
				return state, err
			}
			switch tag {
			case 1:
				n, err := ldbReadUvarint(edit, &pos)
				if err != nil || n > uint64(len(edit)-pos) {
					return state, fmt.Errorf("bad comparator in manifest")
				}
				pos += int(n)
			case 2:
				state.logNumber, err = ldbReadUvarint(edit, &pos)
				if err != nil {
					return state, err
				}
			case 3:
				state.nextFileNumber, err = ldbReadUvarint(edit, &pos)
				if err != nil {
					return state, err
				}
			case 4:
				state.lastSequence, err = ldbReadUvarint(edit, &pos)
				if err != nil {
					return state, err
				}
			case 9:
				state.prevLogNumber, err = ldbReadUvarint(edit, &pos)
				if err != nil {
					return state, err
				}
			case 5:
				if _, err = ldbReadUvarint(edit, &pos); err != nil {
					return state, err
				}
				n, e := ldbReadUvarint(edit, &pos)
				if e != nil || n > uint64(len(edit)-pos) {
					return state, fmt.Errorf("bad compact pointer")
				}
				pos += int(n)
			case 6:
				if _, err = ldbReadUvarint(edit, &pos); err != nil {
					return state, err
				}
				fileNum, e := ldbReadUvarint(edit, &pos)
				if e != nil {
					return state, e
				}
				delete(state.files, fileNum)
			case 7:
				if _, err = ldbReadUvarint(edit, &pos); err != nil {
					return state, err
				}
				fileNum, e := ldbReadUvarint(edit, &pos)
				if e != nil {
					return state, e
				}
				if _, e = ldbReadUvarint(edit, &pos); e != nil {
					return state, e
				}
				for i := 0; i < 2; i++ {
					n, e := ldbReadUvarint(edit, &pos)
					if e != nil || n > uint64(len(edit)-pos) {
						return state, fmt.Errorf("bad file key in manifest")
					}
					pos += int(n)
				}
				state.files[fileNum] = true
			default:
				return state, fmt.Errorf("unsupported leveldb manifest tag %d", tag)
			}
		}
	}
	return state, nil
}

func ldbApplyWriteBatch(dst map[string]*[]byte, batch []byte) error {
	if len(batch) < 12 {
		return fmt.Errorf("leveldb write batch too short")
	}
	count := int(binary.LittleEndian.Uint32(batch[8:12]))
	pos := 12
	for i := 0; i < count; i++ {
		if pos >= len(batch) {
			return io.ErrUnexpectedEOF
		}
		typ := batch[pos]
		pos++
		kn, err := ldbReadUvarint(batch, &pos)
		if err != nil || kn > uint64(len(batch)-pos) {
			return fmt.Errorf("bad leveldb batch key")
		}
		key := string(batch[pos : pos+int(kn)])
		pos += int(kn)
		switch typ {
		case ldbValueTypeDeletion:
			dst[key] = nil
		case ldbValueTypeValue:
			vn, err := ldbReadUvarint(batch, &pos)
			if err != nil || vn > uint64(len(batch)-pos) {
				return fmt.Errorf("bad leveldb batch value")
			}
			v := append([]byte(nil), batch[pos:pos+int(vn)]...)
			pos += int(vn)
			dst[key] = &v
		default:
			return fmt.Errorf("unknown leveldb batch value type %d", typ)
		}
	}
	if pos != len(batch) {
		return fmt.Errorf("leveldb batch has %d trailing bytes", len(batch)-pos)
	}
	return nil
}

func openLevelDBSnapshot(dir string) (*levelDBSnapshot, error) {
	return openLevelDBSnapshotOpts(dir, true)
}

func openLevelDBSnapshotFast(dir string) (*levelDBSnapshot, error) {
	return openLevelDBSnapshotOpts(dir, false)
}

func openLevelDBSnapshotOpts(dir string, verifyBlocks bool) (*levelDBSnapshot, error) {
	if err := recoverLevelDBSwap(dir); err != nil {
		return nil, err
	}
	current, err := os.ReadFile(filepath.Join(dir, "CURRENT"))
	if err != nil {
		return nil, fmt.Errorf("leveldb CURRENT: %w", err)
	}
	manifest := strings.TrimSpace(string(current))
	if manifest == "" {
		return nil, fmt.Errorf("leveldb CURRENT is empty")
	}
	manifestPath := filepath.Join(dir, manifest)
	state, err := ldbParseManifest(manifestPath)
	if err != nil {
		return nil, fmt.Errorf("leveldb manifest %s: %w", manifest, err)
	}

	var tableFiles []string
	for fileNum := range state.files {
		path := filepath.Join(dir, fmt.Sprintf("%06d.ldb", fileNum))
		if _, err := os.Stat(path); err != nil {
			return nil, fmt.Errorf("manifest table %06d.ldb: %w", fileNum, err)
		}
		tableFiles = append(tableFiles, path)
	}

	if len(tableFiles) == 0 {
		tableFiles, err = filepath.Glob(filepath.Join(dir, "*.ldb"))
		if err != nil {
			return nil, err
		}
	}
	sort.Strings(tableFiles)
	s := &levelDBSnapshot{
		dir: dir, manifestPath: manifestPath, overlay: make(map[string]*[]byte),
		lastSequence: state.lastSequence, logNumber: state.logNumber, nextFileNumber: state.nextFileNumber,
	}
	for _, path := range tableFiles {
		t, err := openLevelDBTable(path)
		if err != nil {
			return nil, err
		}
		base := strings.TrimSuffix(filepath.Base(path), ".ldb")
		if n, err := strconv.ParseUint(base, 10, 64); err == nil {
			t.fileNumber = n
		}
		if verifyBlocks {

			tableData, err := os.ReadFile(t.path)
			if err != nil {
				return nil, fmt.Errorf("validate %s: %w", filepath.Base(path), err)
			}
			baseName := filepath.Base(path)
			for _, idx := range t.index {
				raw, err := ldbDecodeBlockSlice(tableData, baseName, idx.Handle)
				if err != nil {
					return nil, fmt.Errorf("validate %s: %w", baseName, err)
				}
				if _, err := ldbDecodeBlock(raw); err != nil {
					return nil, fmt.Errorf("decode %s: %w", baseName, err)
				}
			}
		}
		s.tables = append(s.tables, t)
	}

	logs, err := filepath.Glob(filepath.Join(dir, "*.log"))
	if err != nil {
		return nil, err
	}
	sort.Strings(logs)
	for _, path := range logs {
		base := strings.TrimSuffix(filepath.Base(path), ".log")
		n, err := strconv.ParseUint(base, 10, 64)
		if err != nil {
			continue
		}
		if n != state.logNumber && n != state.prevLogNumber && (state.logNumber == 0 || n < state.logNumber) {
			continue
		}
		records, err := ldbReadLogRecords(path)
		if err != nil {
			return nil, err
		}
		for _, rec := range records {
			if len(rec) >= 12 {
				seq := binary.LittleEndian.Uint64(rec[:8])
				count := uint64(binary.LittleEndian.Uint32(rec[8:12]))
				if count > 0 && seq+count-1 > s.lastSequence {
					s.lastSequence = seq + count - 1
				}
			}
			if err := ldbApplyWriteBatch(s.overlay, rec); err != nil {
				return nil, fmt.Errorf("%s: %w", filepath.Base(path), err)
			}
		}
	}
	if len(s.tables) == 0 && len(s.overlay) == 0 {
		return nil, fmt.Errorf("leveldb has no data files")
	}
	return s, nil
}

func (t *levelDBTable) get(userKey []byte) ([]byte, uint64, ldbLookupStatus, error) {
	if len(t.index) == 0 {
		return nil, 0, ldbNotFound, nil
	}
	i := sort.Search(len(t.index), func(i int) bool {
		return bytes.Compare(t.index[i].LastUserKey, userKey) >= 0
	})
	if i == len(t.index) {
		return nil, 0, ldbNotFound, nil
	}
	raw, err := ldbReadBlock(t.path, t.index[i].Handle)
	if err != nil {
		return nil, 0, ldbNotFound, err
	}
	entries, err := ldbDecodeBlock(raw)
	if err != nil {
		return nil, 0, ldbNotFound, err
	}
	for _, e := range entries {
		user, seq, valueType, err := ldbParseInternalKey(e.Key)
		if err != nil {
			return nil, 0, ldbNotFound, err
		}
		cmp := bytes.Compare(user, userKey)
		if cmp == 0 {
			if valueType == ldbValueTypeDeletion {
				return nil, seq, ldbFoundDeleted, nil
			}
			if valueType != ldbValueTypeValue {
				return nil, 0, ldbNotFound, fmt.Errorf("unknown leveldb value type %d", valueType)
			}
			return e.Value, seq, ldbFoundValue, nil
		}
		if cmp > 0 {
			break
		}
	}
	return nil, 0, ldbNotFound, nil
}

type levelDBOp struct {
	Delete bool
	Key    []byte
	Value  []byte
}

func ldbEncodeWriteBatch(sequence uint64, ops []levelDBOp) []byte {
	out := make([]byte, 12)
	binary.LittleEndian.PutUint64(out[:8], sequence)
	binary.LittleEndian.PutUint32(out[8:12], uint32(len(ops)))
	for _, op := range ops {
		if op.Delete {
			out = append(out, ldbValueTypeDeletion)
		} else {
			out = append(out, ldbValueTypeValue)
		}
		out = ldbPutUvarint(out, uint64(len(op.Key)))
		out = append(out, op.Key...)
		if !op.Delete {
			out = ldbPutUvarint(out, uint64(len(op.Value)))
			out = append(out, op.Value...)
		}
	}
	return out
}

func (s *levelDBSnapshot) ensureActiveLog() error {
	if s.logNumber != 0 {
		return nil
	}

	n := s.nextFileNumber
	if n == 0 {
		n = 1
		entries, err := os.ReadDir(s.dir)
		if err != nil {
			return err
		}
		for _, e := range entries {
			base := strings.TrimSuffix(strings.TrimSuffix(e.Name(), ".ldb"), ".log")
			if v, err := strconv.ParseUint(base, 10, 64); err == nil && v >= n {
				n = v + 1
			}
		}
	}
	if s.manifestPath == "" {
		return fmt.Errorf("leveldb manifest path is unknown")
	}
	var edit []byte
	edit = ldbAppendVersionTag(edit, 2, n)
	edit = ldbAppendVersionTag(edit, 3, n+1)
	edit = ldbAppendVersionTag(edit, 4, s.lastSequence)
	f, err := os.OpenFile(s.manifestPath, os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return err
	}
	if _, err := f.Seek(0, io.SeekEnd); err != nil {
		_ = f.Close()
		return err
	}
	if err := ldbWriteLogRecord(f, edit); err != nil {
		_ = f.Close()
		return err
	}
	if err := f.Sync(); err != nil {
		_ = f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	s.logNumber = n
	s.nextFileNumber = n + 1
	return nil
}

func (s *levelDBSnapshot) Append(ops []levelDBOp) error {
	if len(ops) == 0 {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.ensureActiveLog(); err != nil {
		return err
	}
	sequence := s.lastSequence + 1
	batch := ldbEncodeWriteBatch(sequence, ops)
	path := filepath.Join(s.dir, fmt.Sprintf("%06d.log", s.logNumber))
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return err
	}

	if _, err := f.Seek(0, io.SeekEnd); err != nil {
		_ = f.Close()
		return err
	}
	if err := ldbWriteLogRecord(f, batch); err != nil {
		_ = f.Close()
		return err
	}
	if err := f.Sync(); err != nil {
		_ = f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	if err := ldbApplyWriteBatch(s.overlay, batch); err != nil {
		return err
	}
	s.lastSequence += uint64(len(ops))
	return nil
}

func (s *levelDBSnapshot) WALSize() int64 {
	s.mu.RLock()
	logNum := s.logNumber
	dir := s.dir
	s.mu.RUnlock()
	if logNum == 0 {
		return 0
	}
	st, err := os.Stat(filepath.Join(dir, fmt.Sprintf("%06d.log", logNum)))
	if err != nil {
		return 0
	}
	return st.Size()
}

func (s *levelDBSnapshot) PrepareCompact() (string, error) {
	var entries []levelDBKV
	if err := s.Iterate(func(k, v []byte) error {
		entries = append(entries, levelDBKV{Key: append([]byte(nil), k...), Value: append([]byte(nil), v...)})
		return nil
	}); err != nil {
		return "", err
	}
	s.mu.RLock()
	dir := s.dir
	s.mu.RUnlock()
	return stageLevelDBDirectory(dir, entries)
}

func (s *levelDBSnapshot) CommitCompact(stagedDir string) (*levelDBSnapshot, error) {
	s.mu.Lock()
	dir := s.dir
	s.mu.Unlock()
	if err := commitLevelDBDirectory(dir, stagedDir); err != nil {
		return nil, err
	}
	return openLevelDBSnapshotFast(dir)
}

func (s *levelDBSnapshot) Compact() (*levelDBSnapshot, error) {
	staged, err := s.PrepareCompact()
	if err != nil {
		return nil, err
	}
	return s.CommitCompact(staged)
}

func (s *levelDBSnapshot) Get(key []byte) ([]byte, bool, error) {
	s.mu.RLock()
	if p, ok := s.overlay[string(key)]; ok {
		s.mu.RUnlock()
		if p == nil {
			return nil, false, nil
		}
		return append([]byte(nil), (*p)...), true, nil
	}
	tables := append([]*levelDBTable(nil), s.tables...)
	s.mu.RUnlock()

	var (
		found      bool
		bestSeq    uint64
		bestIdx    int
		bestStatus ldbLookupStatus
		bestVal    []byte
	)
	for i, t := range tables {
		v, seq, status, err := t.get(key)
		if err != nil {
			return nil, false, err
		}
		if status == ldbNotFound {
			continue
		}
		if !found || seq > bestSeq || (seq == bestSeq && i >= bestIdx) {
			found = true
			bestSeq = seq
			bestIdx = i
			bestStatus = status
			bestVal = v
		}
	}
	if !found || bestStatus == ldbFoundDeleted {
		return nil, false, nil
	}
	return append([]byte(nil), bestVal...), true, nil
}

func (t *levelDBTable) iterateRaw(fn func(user []byte, seq uint64, valueType byte, v []byte) error) error {
	tableData, err := os.ReadFile(t.path)
	if err != nil {
		return err
	}
	baseName := filepath.Base(t.path)
	var lastUser []byte

	emitEntries := func(entries []levelDBKV) error {
		for _, e := range entries {
			user, seq, valueType, err := ldbParseInternalKey(e.Key)
			if err != nil {
				return err
			}

			if lastUser != nil && bytes.Equal(lastUser, user) {
				continue
			}
			lastUser = append(lastUser[:0], user...)
			if valueType != ldbValueTypeDeletion && valueType != ldbValueTypeValue {
				return fmt.Errorf("unknown leveldb value type %d", valueType)
			}
			if err := fn(user, seq, valueType, e.Value); err != nil {
				return err
			}
		}
		return nil
	}

	workers := runtime.NumCPU()
	if workers > 8 {
		workers = 8
	}
	if workers <= 1 || len(t.index) < 16 {
		var zr io.ReadCloser
		defer func() {
			if zr != nil {
				_ = zr.Close()
			}
		}()
		var outBuf bytes.Buffer
		outBuf.Grow(ldbBlockSize)
		for _, idx := range t.index {
			raw, err := ldbDecodeBlockSliceReuse(tableData, baseName, idx.Handle, &zr, &outBuf)
			if err != nil {
				return err
			}
			entries, err := ldbDecodeBlock(raw)
			if err != nil {
				return err
			}
			if err := emitEntries(entries); err != nil {
				return err
			}
		}
		return nil
	}

	type blockResult struct {
		entries []levelDBKV
		err     error
	}
	batchSize := workers * 8
	results := make([]blockResult, batchSize)
	for base := 0; base < len(t.index); base += batchSize {
		end := base + batchSize
		if end > len(t.index) {
			end = len(t.index)
		}
		count := end - base
		var wg sync.WaitGroup
		wg.Add(workers)
		for w := 0; w < workers; w++ {
			go func(wid int) {
				defer wg.Done()
				var zr io.ReadCloser
				defer func() {
					if zr != nil {
						_ = zr.Close()
					}
				}()
				var outBuf bytes.Buffer
				outBuf.Grow(ldbBlockSize)
				for i := wid; i < count; i += workers {
					raw, derr := ldbDecodeBlockSliceReuse(tableData, baseName, t.index[base+i].Handle, &zr, &outBuf)
					if derr != nil {
						results[i] = blockResult{err: derr}
						continue
					}
					entries, berr := ldbDecodeBlock(raw)
					results[i] = blockResult{entries: entries, err: berr}
				}
			}(w)
		}
		wg.Wait()
		for i := 0; i < count; i++ {
			if results[i].err != nil {
				return results[i].err
			}
			if err := emitEntries(results[i].entries); err != nil {
				return err
			}
			results[i] = blockResult{}
		}
	}
	return nil
}

func (s *levelDBSnapshot) Iterate(fn func(k, v []byte) error) error {
	s.mu.RLock()
	tables := append([]*levelDBTable(nil), s.tables...)
	overlay := make(map[string]*[]byte, len(s.overlay))
	for k, p := range s.overlay {
		if p == nil {
			overlay[k] = nil
		} else {
			cp := append([]byte(nil), (*p)...)
			overlay[k] = &cp
		}
	}
	s.mu.RUnlock()

	if len(tables) == 1 {
		if len(overlay) == 0 {
			return tables[0].iterateRaw(func(user []byte, _ uint64, valueType byte, v []byte) error {
				if valueType == ldbValueTypeDeletion {
					return nil
				}
				return fn(user, v)
			})
		}
		ovKeys := make([]string, 0, len(overlay))
		for k := range overlay {
			ovKeys = append(ovKeys, k)
		}
		sort.Strings(ovKeys)
		oi := 0
		if err := tables[0].iterateRaw(func(user []byte, _ uint64, valueType byte, v []byte) error {
			uk := string(user)
			for oi < len(ovKeys) && ovKeys[oi] < uk {
				if p := overlay[ovKeys[oi]]; p != nil {
					if err := fn([]byte(ovKeys[oi]), *p); err != nil {
						return err
					}
				}
				oi++
			}
			if oi < len(ovKeys) && ovKeys[oi] == uk {
				if p := overlay[ovKeys[oi]]; p != nil {
					if err := fn([]byte(ovKeys[oi]), *p); err != nil {
						return err
					}
				}
				oi++
				return nil
			}
			if valueType == ldbValueTypeDeletion {
				return nil
			}
			return fn(user, v)
		}); err != nil {
			return err
		}
		for ; oi < len(ovKeys); oi++ {
			if p := overlay[ovKeys[oi]]; p != nil {
				if err := fn([]byte(ovKeys[oi]), *p); err != nil {
					return err
				}
			}
		}
		return nil
	}

	type resolvedEntry struct {
		seq      uint64
		tableIdx int
		deleted  bool
		val      []byte
	}
	m := make(map[string]resolvedEntry)
	for tableIdx, t := range tables {
		if err := t.iterateRaw(func(user []byte, seq uint64, valueType byte, v []byte) error {
			key := string(user)
			prev, exists := m[key]
			if !exists || seq > prev.seq || (seq == prev.seq && tableIdx >= prev.tableIdx) {
				if valueType == ldbValueTypeDeletion {
					m[key] = resolvedEntry{seq: seq, tableIdx: tableIdx, deleted: true}
				} else {
					m[key] = resolvedEntry{seq: seq, tableIdx: tableIdx, deleted: false, val: append([]byte(nil), v...)}
				}
			}
			return nil
		}); err != nil {
			return err
		}
	}
	for k, p := range overlay {
		if p == nil {
			delete(m, k)
		} else {
			m[k] = resolvedEntry{deleted: false, val: *p}
		}
	}
	keys := make([]string, 0, len(m))
	for k, entry := range m {
		if !entry.deleted {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)
	for _, k := range keys {
		if err := fn([]byte(k), m[k].val); err != nil {
			return err
		}
	}
	return nil
}
