//   _____            _             _____
//  / ____|          | |           / ____|
// | |     ___  _ __ | |_ _ __ ___| |     __ _ _ __ _ __ ___
// | |    / _ \| '_ \| __| '__/ _ \ |    / _` | '__| '__/ _ \
// | |___| (_) | | | | |_| | | (_) | |___| (_| | |  | | | (_) |
//  \_____\___/|_| |_|\__|_|  \___/ \_____\__,_|_|  |_|  \___/
// author: vk.com/kamacyta

package protocol

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"math"
)

var (
	ErrVarIntTooLong  = errors.New("varint is too long")
	ErrVarIntOverflow = errors.New("varint overflows target type")
)

const MaxStringLength = 1 << 20

type Reader struct {
	buf *bytes.Buffer
	err error
}

func NewReader(data []byte) *Reader {
	return &Reader{buf: bytes.NewBuffer(data)}
}

func NewBufferReader(buf *bytes.Buffer) *Reader {
	if buf == nil {
		return &Reader{buf: bytes.NewBuffer(nil), err: io.ErrUnexpectedEOF}
	}
	return &Reader{buf: buf}
}

func (r *Reader) Err() error { return r.err }

func (r *Reader) Reject(err error) {
	if err == nil {
		err = errors.New("invalid protocol data")
	}
	r.fail(err)
}

func (r *Reader) Remaining() int {
	if r == nil || r.buf == nil {
		return 0
	}
	return r.buf.Len()
}

func (r *Reader) RemainingBytes() []byte {
	if r == nil || r.buf == nil {
		return nil
	}
	return r.buf.Bytes()
}

func (r *Reader) fail(err error) {
	if r.err == nil {
		r.err = err
	}
}

func (r *Reader) Byte() byte {
	if r.err != nil {
		return 0
	}
	b, err := r.buf.ReadByte()
	if err != nil {
		r.fail(io.ErrUnexpectedEOF)
		return 0
	}
	return b
}

func (r *Reader) Bytes(n int) []byte {
	if r.err != nil {
		return nil
	}
	if n < 0 || r.buf.Len() < n {
		r.fail(io.ErrUnexpectedEOF)
		return nil
	}
	return r.buf.Next(n)
}

func (r *Reader) Skip(n int) {
	_ = r.Bytes(n)
}

func (r *Reader) VarInt() uint32 {
	if r.err != nil {
		return 0
	}
	var v uint32
	for i := 0; i < 5; i++ {
		b := r.Byte()
		if r.err != nil {
			return 0
		}
		if i == 4 && b&0x70 != 0 {
			r.fail(ErrVarIntOverflow)
			return 0
		}
		v |= uint32(b&0x7f) << (7 * i)
		if b&0x80 == 0 {
			return v
		}
	}
	r.fail(ErrVarIntTooLong)
	return 0
}

func (r *Reader) SignedVarInt() int32 {
	u := r.VarInt()
	if r.err != nil {
		return 0
	}
	return int32(u>>1) ^ -int32(u&1)
}

func (r *Reader) VarLong() uint64 {
	if r.err != nil {
		return 0
	}
	var v uint64
	for i := 0; i < 10; i++ {
		b := r.Byte()
		if r.err != nil {
			return 0
		}
		if i == 9 && b&0x7e != 0 {
			r.fail(ErrVarIntOverflow)
			return 0
		}
		v |= uint64(b&0x7f) << (7 * i)
		if b&0x80 == 0 {
			return v
		}
	}
	r.fail(ErrVarIntTooLong)
	return 0
}

func (r *Reader) SignedVarLong() int64 {
	u := r.VarLong()
	if r.err != nil {
		return 0
	}
	return int64(u>>1) ^ -int64(u&1)
}

func (r *Reader) String() string {
	return r.StringLimit(MaxStringLength)
}

func (r *Reader) StringLimit(max int) string {
	if r.err != nil {
		return ""
	}
	n := r.VarInt()
	if r.err != nil {
		return ""
	}
	if max < 0 || uint64(n) > uint64(max) {
		r.fail(fmt.Errorf("string length %d exceeds limit %d", n, max))
		return ""
	}
	b := r.Bytes(int(n))
	if r.err != nil {
		return ""
	}
	return string(b)
}

func (r *Reader) LFloat() float32 {
	b := r.Bytes(4)
	if r.err != nil {
		return 0
	}
	return math.Float32frombits(binary.LittleEndian.Uint32(b))
}

func (r *Reader) LShort() uint16 {
	b := r.Bytes(2)
	if r.err != nil {
		return 0
	}
	return binary.LittleEndian.Uint16(b)
}

func (r *Reader) LInt() int32 {
	b := r.Bytes(4)
	if r.err != nil {
		return 0
	}
	return int32(binary.LittleEndian.Uint32(b))
}

func (r *Reader) BInt() int32 {
	b := r.Bytes(4)
	if r.err != nil {
		return 0
	}
	return int32(binary.BigEndian.Uint32(b))
}
