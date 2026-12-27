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
)

func WriteVarInt(b *bytes.Buffer, v uint32) {
	for v >= 0x80 {
		b.WriteByte(byte(v&0x7f) | 0x80)
		v >>= 7
	}

	b.WriteByte(byte(v))
}

func WriteSignedVarInt(b *bytes.Buffer, v int32) {
	WriteVarInt(b, uint32((v<<1)^(v>>31)))
}

func WriteVarLong(b *bytes.Buffer, v uint64) {
	for v >= 0x80 {
		b.WriteByte(byte(v&0x7f) | 0x80)
		v >>= 7
	}

	b.WriteByte(byte(v))
}

func WriteSignedVarLong(b *bytes.Buffer, v int64) {
	WriteVarLong(b, uint64((v<<1)^(v>>63)))
}

func WriteLFloat(b *bytes.Buffer, v float32) {
	_ = binary.Write(b, binary.LittleEndian, v)
}

func WriteLShort(b *bytes.Buffer, v uint16) {
	b.WriteByte(byte(v))
	b.WriteByte(byte(v >> 8))
}

func WriteLInt(b *bytes.Buffer, v int32) {
	b.WriteByte(byte(v))
	b.WriteByte(byte(v >> 8))
	b.WriteByte(byte(v >> 16))
	b.WriteByte(byte(v >> 24))
}

func WriteString(b *bytes.Buffer, v string) {
	WriteVarInt(b, uint32(len(v)))
	b.WriteString(v)
}

func WriteByteArray(b *bytes.Buffer, v []byte) {
	WriteVarInt(b, uint32(len(v)))
	b.Write(v)
}

func WriteTriad(b *bytes.Buffer, v uint32) {
	b.WriteByte(byte(v))
	b.WriteByte(byte(v >> 8))
	b.WriteByte(byte(v >> 16))
}

func ReadTriad(d []byte) uint32 {
	if len(d) < 3 {
		return 0
	}

	return uint32(d[0]) | uint32(d[1])<<8 | uint32(d[2])<<16
}

func ReadVarInt(buf *bytes.Buffer) uint32 {
	var v uint32

	for i := uint(0); i < 35; i += 7 {
		b, err := buf.ReadByte()
		if err != nil {
			break
		}

		v |= uint32(b&0x7f) << i

		if b&0x80 == 0 {
			break
		}
	}

	return v
}

func ReadSignedVarInt(buf *bytes.Buffer) int32 {
	u := ReadVarInt(buf)

	return int32(u>>1) ^ -int32(u&1)
}

func ReadVarLong(buf *bytes.Buffer) uint64 {
	var v uint64

	for i := uint(0); i < 70; i += 7 {
		b, err := buf.ReadByte()
		if err != nil {
			break
		}

		v |= uint64(b&0x7f) << i

		if b&0x80 == 0 {
			break
		}
	}

	return v
}

func ReadString(buf *bytes.Buffer) string {
	length := ReadVarInt(buf)

	if length > uint32(buf.Len()) {
		return ""
	}

	return string(buf.Next(int(length)))
}

func ReadLFloat(buf *bytes.Buffer) float32 {
	if buf.Len() < 4 {
		return 0
	}

	var v float32
	_ = binary.Read(buf, binary.LittleEndian, &v)

	return v
}

func ReadLShort(buf *bytes.Buffer) uint16 {
	if buf.Len() < 2 {
		return 0
	}

	var v uint16
	_ = binary.Read(buf, binary.LittleEndian, &v)

	return v
}

func WriteByteRotation(b *bytes.Buffer, degrees float32) {
	b.WriteByte(byte(int32(degrees / (360.0 / 256.0))))
}
