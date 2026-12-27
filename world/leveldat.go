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
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const levelDatFileVersion uint32 = 5

const (
	diskTagEnd       = 0
	diskTagByte      = 1
	diskTagShort     = 2
	diskTagInt       = 3
	diskTagLong      = 4
	diskTagFloat     = 5
	diskTagDouble    = 6
	diskTagByteArray = 7
	diskTagString    = 8
	diskTagList      = 9
	diskTagCompound  = 10
	diskTagIntArray  = 11
	diskTagLongArray = 12
)

type levelDatMetadata struct {
	GeneratorName  string
	GeneratorID    int32
	Seed           int64
	LevelName      string
	GameType       int32
	Difficulty     int32
	SpawnX         int32
	SpawnY         int32
	SpawnZ         int32
	Time           int64
	LastPlayed     int64
	NetworkVersion int32
	StorageVersion int32
	LastOpened     []int32
}

func diskNBTName(b *bytes.Buffer, name string) error {
	if len(name) > 0xffff {
		return fmt.Errorf("NBT name too long: %d", len(name))
	}
	if err := binary.Write(b, binary.LittleEndian, uint16(len(name))); err != nil {
		return err
	}
	_, err := b.WriteString(name)
	return err
}

func diskNBTNamedByte(b *bytes.Buffer, name string, v byte) error {
	b.WriteByte(diskTagByte)
	if err := diskNBTName(b, name); err != nil {
		return err
	}
	return b.WriteByte(v)
}

func diskNBTNamedInt(b *bytes.Buffer, name string, v int32) error {
	b.WriteByte(diskTagInt)
	if err := diskNBTName(b, name); err != nil {
		return err
	}
	return binary.Write(b, binary.LittleEndian, v)
}

func diskNBTNamedLong(b *bytes.Buffer, name string, v int64) error {
	b.WriteByte(diskTagLong)
	if err := diskNBTName(b, name); err != nil {
		return err
	}
	return binary.Write(b, binary.LittleEndian, v)
}

func diskNBTNamedFloat(b *bytes.Buffer, name string, v float32) error {
	b.WriteByte(diskTagFloat)
	if err := diskNBTName(b, name); err != nil {
		return err
	}
	return binary.Write(b, binary.LittleEndian, v)
}

func diskNBTNamedString(b *bytes.Buffer, name, v string) error {
	b.WriteByte(diskTagString)
	if err := diskNBTName(b, name); err != nil {
		return err
	}
	if len(v) > 0xffff {
		return fmt.Errorf("NBT string too long: %d", len(v))
	}
	if err := binary.Write(b, binary.LittleEndian, uint16(len(v))); err != nil {
		return err
	}
	_, err := b.WriteString(v)
	return err
}

func diskNBTNamedIntList(b *bytes.Buffer, name string, values []int32) error {
	b.WriteByte(diskTagList)
	if err := diskNBTName(b, name); err != nil {
		return err
	}
	b.WriteByte(diskTagInt)
	if err := binary.Write(b, binary.LittleEndian, int32(len(values))); err != nil {
		return err
	}
	for _, v := range values {
		if err := binary.Write(b, binary.LittleEndian, v); err != nil {
			return err
		}
	}
	return nil
}

func generatorID(name string) int32 {
	if name == "flat" {
		return 2
	}
	return 1
}

func marshalLevelDat(m levelDatMetadata) ([]byte, error) {
	if m.LastPlayed == 0 {
		m.LastPlayed = time.Now().Unix()
	}
	payload := new(bytes.Buffer)
	payload.WriteByte(diskTagCompound)
	if err := diskNBTName(payload, ""); err != nil {
		return nil, err
	}

	writers := []func() error{
		func() error { return diskNBTNamedInt(payload, "Difficulty", m.Difficulty) },
		func() error { return diskNBTNamedByte(payload, "ForceGameType", 0) },
		func() error { return diskNBTNamedInt(payload, "GameType", m.GameType) },
		func() error { return diskNBTNamedInt(payload, "Generator", generatorID(m.GeneratorName)) },
		func() error { return diskNBTNamedByte(payload, "LANBroadcast", 1) },
		func() error { return diskNBTNamedLong(payload, "LastPlayed", m.LastPlayed) },
		func() error { return diskNBTNamedString(payload, "LevelName", m.LevelName) },
		func() error { return diskNBTNamedInt(payload, "LimitedWorldOriginX", m.SpawnX) },
		func() error { return diskNBTNamedInt(payload, "LimitedWorldOriginY", 32767) },
		func() error { return diskNBTNamedInt(payload, "LimitedWorldOriginZ", m.SpawnZ) },
		func() error { return diskNBTNamedByte(payload, "MultiplayerGame", 1) },
		func() error { return diskNBTNamedInt(payload, "NetworkVersion", 113) },
		func() error { return diskNBTNamedInt(payload, "Platform", 2) },
		func() error { return diskNBTNamedLong(payload, "RandomSeed", m.Seed) },
		func() error { return diskNBTNamedInt(payload, "SpawnX", m.SpawnX) },
		func() error { return diskNBTNamedInt(payload, "SpawnY", m.SpawnY) },
		func() error { return diskNBTNamedInt(payload, "SpawnZ", m.SpawnZ) },
		func() error { return diskNBTNamedInt(payload, "StorageVersion", 5) },
		func() error { return diskNBTNamedLong(payload, "Time", m.Time) },
		func() error { return diskNBTNamedByte(payload, "XBLBroadcast", 1) },
		func() error { return diskNBTNamedByte(payload, "commandblockoutput", 1) },
		func() error { return diskNBTNamedByte(payload, "commandsEnabled", 1) },
		func() error { return diskNBTNamedLong(payload, "currentTick", m.Time) },
		func() error { return diskNBTNamedByte(payload, "dodaylightcycle", 1) },
		func() error { return diskNBTNamedByte(payload, "doentitydrops", 1) },
		func() error { return diskNBTNamedByte(payload, "dofiretick", 1) },
		func() error { return diskNBTNamedByte(payload, "domobloot", 1) },
		func() error { return diskNBTNamedByte(payload, "domobspawning", 1) },
		func() error { return diskNBTNamedByte(payload, "dotiledrops", 1) },
		func() error { return diskNBTNamedByte(payload, "doweathercycle", 1) },
		func() error { return diskNBTNamedByte(payload, "drowningdamage", 1) },
		func() error { return diskNBTNamedByte(payload, "falldamage", 1) },
		func() error { return diskNBTNamedByte(payload, "firedamage", 1) },
		func() error { return diskNBTNamedByte(payload, "immutableWorld", 0) },
		func() error { return diskNBTNamedByte(payload, "keepinventory", 0) },
		func() error { return diskNBTNamedIntList(payload, "lastOpenedWithVersion", []int32{1, 1, 5, 1}) },
		func() error { return diskNBTNamedFloat(payload, "lightningLevel", 0) },
		func() error { return diskNBTNamedInt(payload, "lightningTime", 0) },
		func() error { return diskNBTNamedByte(payload, "mobgriefing", 1) },
		func() error { return diskNBTNamedByte(payload, "pvp", 1) },
		func() error { return diskNBTNamedFloat(payload, "rainLevel", 0) },
		func() error { return diskNBTNamedInt(payload, "rainTime", 0) },
		func() error { return diskNBTNamedByte(payload, "sendcommandfeedback", 1) },
		func() error { return diskNBTNamedByte(payload, "spawnMobs", 1) },
		func() error { return diskNBTNamedByte(payload, "texturePacksRequired", 0) },
	}
	for _, write := range writers {
		if err := write(); err != nil {
			return nil, err
		}
	}
	payload.WriteByte(diskTagEnd)

	out := new(bytes.Buffer)
	if err := binary.Write(out, binary.LittleEndian, levelDatFileVersion); err != nil {
		return nil, err
	}
	if err := binary.Write(out, binary.LittleEndian, uint32(payload.Len())); err != nil {
		return nil, err
	}
	out.Write(payload.Bytes())
	return out.Bytes(), nil
}

func readDiskNBTString(r *bytes.Reader) (string, error) {
	var n uint16
	if err := binary.Read(r, binary.LittleEndian, &n); err != nil {
		return "", err
	}
	b := make([]byte, int(n))
	if _, err := io.ReadFull(r, b); err != nil {
		return "", err
	}
	return string(b), nil
}

func readDiskNBTPayload(r *bytes.Reader, typ byte) (interface{}, error) {
	switch typ {
	case diskTagByte:
		b, err := r.ReadByte()
		return int8(b), err
	case diskTagShort:
		var v int16
		err := binary.Read(r, binary.LittleEndian, &v)
		return v, err
	case diskTagInt:
		var v int32
		err := binary.Read(r, binary.LittleEndian, &v)
		return v, err
	case diskTagLong:
		var v int64
		err := binary.Read(r, binary.LittleEndian, &v)
		return v, err
	case diskTagFloat:
		var v float32
		err := binary.Read(r, binary.LittleEndian, &v)
		return v, err
	case diskTagDouble:
		var v float64
		err := binary.Read(r, binary.LittleEndian, &v)
		return v, err
	case diskTagString:
		return readDiskNBTString(r)
	case diskTagByteArray:
		var n int32
		if err := binary.Read(r, binary.LittleEndian, &n); err != nil || n < 0 {
			if err == nil {
				err = fmt.Errorf("negative byte-array length %d", n)
			}
			return nil, err
		}
		b := make([]byte, n)
		_, err := io.ReadFull(r, b)
		return b, err
	case diskTagIntArray:
		var n int32
		if err := binary.Read(r, binary.LittleEndian, &n); err != nil || n < 0 {
			if err == nil {
				err = fmt.Errorf("negative int-array length %d", n)
			}
			return nil, err
		}
		v := make([]int32, n)
		for i := range v {
			if err := binary.Read(r, binary.LittleEndian, &v[i]); err != nil {
				return nil, err
			}
		}
		return v, nil
	case diskTagLongArray:
		var n int32
		if err := binary.Read(r, binary.LittleEndian, &n); err != nil || n < 0 {
			if err == nil {
				err = fmt.Errorf("negative long-array length %d", n)
			}
			return nil, err
		}
		v := make([]int64, n)
		for i := range v {
			if err := binary.Read(r, binary.LittleEndian, &v[i]); err != nil {
				return nil, err
			}
		}
		return v, nil
	case diskTagList:
		elem, err := r.ReadByte()
		if err != nil {
			return nil, err
		}
		var n int32
		if err := binary.Read(r, binary.LittleEndian, &n); err != nil || n < 0 {
			if err == nil {
				err = fmt.Errorf("negative list length %d", n)
			}
			return nil, err
		}
		v := make([]interface{}, n)
		for i := range v {
			v[i], err = readDiskNBTPayload(r, elem)
			if err != nil {
				return nil, err
			}
		}
		return v, nil
	case diskTagCompound:
		return readDiskNBTCompound(r)
	default:
		return nil, fmt.Errorf("unsupported NBT tag %d", typ)
	}
}

func readDiskNBTCompound(r *bytes.Reader) (map[string]interface{}, error) {
	out := make(map[string]interface{})
	for {
		typ, err := r.ReadByte()
		if err != nil {
			return nil, err
		}
		if typ == diskTagEnd {
			return out, nil
		}
		name, err := readDiskNBTString(r)
		if err != nil {
			return nil, err
		}
		v, err := readDiskNBTPayload(r, typ)
		if err != nil {
			return nil, fmt.Errorf("NBT %s: %w", name, err)
		}
		out[name] = v
	}
}

func int32Tag(tags map[string]interface{}, name string) (int32, bool) {
	v, ok := tags[name].(int32)
	return v, ok
}
func int64Tag(tags map[string]interface{}, name string) (int64, bool) {
	v, ok := tags[name].(int64)
	return v, ok
}
func stringTag(tags map[string]interface{}, name string) (string, bool) {
	v, ok := tags[name].(string)
	return v, ok
}

func int32ListTag(tags map[string]interface{}, name string) ([]int32, bool) {
	raw, ok := tags[name].([]interface{})
	if !ok {
		return nil, false
	}
	out := make([]int32, len(raw))
	for i, v := range raw {
		n, ok := v.(int32)
		if !ok {
			return nil, false
		}
		out[i] = n
	}
	return out, true
}

func unmarshalLevelDat(data []byte) (levelDatMetadata, error) {
	var m levelDatMetadata
	if len(data) < 8 {
		return m, fmt.Errorf("level.dat is truncated")
	}
	version := binary.LittleEndian.Uint32(data[:4])
	if version != levelDatFileVersion {
		return m, fmt.Errorf("unsupported level.dat header version %d", version)
	}
	n := int(binary.LittleEndian.Uint32(data[4:8]))
	if n < 3 || 8+n > len(data) {
		return m, fmt.Errorf("invalid level.dat NBT length %d", n)
	}
	r := bytes.NewReader(data[8 : 8+n])
	rootType, err := r.ReadByte()
	if err != nil {
		return m, err
	}
	if rootType != diskTagCompound {
		return m, fmt.Errorf("level.dat root tag=%d, want compound", rootType)
	}
	if _, err := readDiskNBTString(r); err != nil {
		return m, err
	}
	tags, err := readDiskNBTCompound(r)
	if err != nil {
		return m, err
	}

	m.GeneratorID, _ = int32Tag(tags, "Generator")
	if m.GeneratorName == "" {

		if n, ok := stringTag(tags, "generatorName"); ok {
			if strings.Contains(strings.ToLower(n), "flat") {
				m.GeneratorName = "flat"
			} else {
				m.GeneratorName = "normal"
			}
		}
	}
	if m.GeneratorName == "" {
		switch m.GeneratorID {
		case 2:
			m.GeneratorName = "flat"
		case 1:
			m.GeneratorName = "normal"
		case 0:
			m.GeneratorName = "limited"
		default:
			m.GeneratorName = "unknown"
		}
	}
	m.Seed, _ = int64Tag(tags, "RandomSeed")
	m.LevelName, _ = stringTag(tags, "LevelName")
	m.GameType, _ = int32Tag(tags, "GameType")
	m.Difficulty, _ = int32Tag(tags, "Difficulty")
	m.SpawnX, _ = int32Tag(tags, "SpawnX")
	m.SpawnY, _ = int32Tag(tags, "SpawnY")
	m.SpawnZ, _ = int32Tag(tags, "SpawnZ")
	m.Time, _ = int64Tag(tags, "Time")
	m.LastPlayed, _ = int64Tag(tags, "LastPlayed")
	m.NetworkVersion, _ = int32Tag(tags, "NetworkVersion")
	m.StorageVersion, _ = int32Tag(tags, "StorageVersion")
	m.LastOpened, _ = int32ListTag(tags, "lastOpenedWithVersion")
	return m, nil
}

func readLevelDat(path string) (levelDatMetadata, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return levelDatMetadata{}, err
	}
	return unmarshalLevelDat(b)
}

func namedTagBytes(write func(*bytes.Buffer) error) ([]byte, error) {
	var b bytes.Buffer
	if err := write(&b); err != nil {
		return nil, err
	}
	return b.Bytes(), nil
}

func patchLevelDat(base []byte, m levelDatMetadata) ([]byte, error) {
	if len(base) < 8 {
		return nil, fmt.Errorf("level.dat is truncated")
	}
	version := binary.LittleEndian.Uint32(base[:4])
	if version > levelDatFileVersion {
		return nil, fmt.Errorf("unsupported level.dat header version %d", version)
	}
	n := int(binary.LittleEndian.Uint32(base[4:8]))
	if n < 3 || 8+n > len(base) {
		return nil, fmt.Errorf("invalid level.dat NBT length %d", n)
	}
	payload := base[8 : 8+n]
	r := bytes.NewReader(payload)
	rootType, err := r.ReadByte()
	if err != nil || rootType != diskTagCompound {
		return nil, fmt.Errorf("level.dat root is not a compound")
	}
	if _, err := readDiskNBTString(r); err != nil {
		return nil, err
	}
	rootHeaderLen := len(payload) - r.Len()
	rootHeader := append([]byte(nil), payload[:rootHeaderLen]...)

	repl := map[string][]byte{}
	add := func(name string, fn func(*bytes.Buffer) error) error {
		v, err := namedTagBytes(fn)
		if err == nil {
			repl[name] = v
		}
		return err
	}
	if m.LastPlayed == 0 {
		m.LastPlayed = time.Now().Unix()
	}
	owned := []struct {
		name string
		fn   func(*bytes.Buffer) error
	}{
		{"Difficulty", func(b *bytes.Buffer) error { return diskNBTNamedInt(b, "Difficulty", m.Difficulty) }},
		{"GameType", func(b *bytes.Buffer) error { return diskNBTNamedInt(b, "GameType", m.GameType) }},
		{"Generator", func(b *bytes.Buffer) error { return diskNBTNamedInt(b, "Generator", generatorID(m.GeneratorName)) }},
		{"LastPlayed", func(b *bytes.Buffer) error { return diskNBTNamedLong(b, "LastPlayed", m.LastPlayed) }},
		{"LevelName", func(b *bytes.Buffer) error { return diskNBTNamedString(b, "LevelName", m.LevelName) }},
		{"NetworkVersion", func(b *bytes.Buffer) error { return diskNBTNamedInt(b, "NetworkVersion", 113) }},
		{"RandomSeed", func(b *bytes.Buffer) error { return diskNBTNamedLong(b, "RandomSeed", m.Seed) }},
		{"SpawnX", func(b *bytes.Buffer) error { return diskNBTNamedInt(b, "SpawnX", m.SpawnX) }},
		{"SpawnY", func(b *bytes.Buffer) error { return diskNBTNamedInt(b, "SpawnY", m.SpawnY) }},
		{"SpawnZ", func(b *bytes.Buffer) error { return diskNBTNamedInt(b, "SpawnZ", m.SpawnZ) }},
		{"StorageVersion", func(b *bytes.Buffer) error { return diskNBTNamedInt(b, "StorageVersion", 5) }},
		{"Time", func(b *bytes.Buffer) error { return diskNBTNamedLong(b, "Time", m.Time) }},
		{"currentTick", func(b *bytes.Buffer) error { return diskNBTNamedLong(b, "currentTick", m.Time) }},
		{"lastOpenedWithVersion", func(b *bytes.Buffer) error {
			return diskNBTNamedIntList(b, "lastOpenedWithVersion", []int32{1, 1, 5, 1})
		}},
	}
	for _, x := range owned {
		if err := add(x.name, x.fn); err != nil {
			return nil, err
		}
	}

	remove := map[string]bool{}
	var outPayload bytes.Buffer
	outPayload.Write(rootHeader)
	seen := map[string]bool{}
	for r.Len() > 0 {
		start := len(payload) - r.Len()
		typ, err := r.ReadByte()
		if err != nil {
			return nil, err
		}
		if typ == diskTagEnd {
			break
		}
		name, err := readDiskNBTString(r)
		if err != nil {
			return nil, err
		}
		if _, err := readDiskNBTPayload(r, typ); err != nil {
			return nil, fmt.Errorf("NBT %s: %w", name, err)
		}
		end := len(payload) - r.Len()
		if remove[name] {
			continue
		}
		if v, ok := repl[name]; ok {
			outPayload.Write(v)
			seen[name] = true
			continue
		}
		outPayload.Write(payload[start:end])
	}

	for _, x := range owned {
		if !seen[x.name] {
			outPayload.Write(repl[x.name])
		}
	}
	outPayload.WriteByte(diskTagEnd)

	var out bytes.Buffer
	if err := binary.Write(&out, binary.LittleEndian, version); err != nil {
		return nil, err
	}
	if err := binary.Write(&out, binary.LittleEndian, uint32(outPayload.Len())); err != nil {
		return nil, err
	}
	out.Write(outPayload.Bytes())
	return out.Bytes(), nil
}

func writeLevelDat(dir string, m levelDatMetadata, base []byte) ([]byte, error) {
	var b []byte
	var err error
	if len(base) != 0 {
		b, err = patchLevelDat(base, m)
	} else {
		b, err = marshalLevelDat(m)
	}
	if err != nil {
		return nil, err
	}
	if err := writeAtomic(filepath.Join(dir, "level.dat"), b, 0644); err != nil {
		return nil, err
	}
	return b, nil
}
