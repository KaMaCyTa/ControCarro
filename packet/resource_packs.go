//   _____            _             _____
//  / ____|          | |           / ____|
// | |     ___  _ __ | |_ _ __ ___| |     __ _ _ __ _ __ ___
// | |    / _ \| '_ \| __| '__/ _ \ |    / _` | '__| '__/ _ \
// | |___| (_) | | | | |_| | | (_) | |___| (_| | |  | | | (_) |
//  \_____\___/|_| |_|\__|_|  \___/ \_____\__,_|_|  |_|  \___/
// author: vk.com/kamacyta

package packet

import (
	"bytes"
	"encoding/binary"

	"ControCarro/protocol"
)

const (
	IDResourcePacksInfo        = byte(0x06)
	IDResourcePackStack        = byte(0x07)
	IDResourcePackResponse     = byte(0x08)
	IDResourcePackDataInfo     = byte(0x53)
	IDResourcePackChunkData    = byte(0x54)
	IDResourcePackChunkRequest = byte(0x55)
)

const (
	RPResponseRefused      byte = 1
	RPResponseSendPacks    byte = 2
	RPResponseHaveAllPacks byte = 3
	RPResponseCompleted    byte = 4
)

type ResourcePackMeta struct {
	UUID    string
	Version string
	Size    uint64
}

func ResourcePacksInfo(mustAccept bool, packs []ResourcePackMeta) []byte {
	b := new(bytes.Buffer)
	b.WriteByte(IDResourcePacksInfo)
	if mustAccept {
		b.WriteByte(1)
	} else {
		b.WriteByte(0)
	}

	protocol.WriteLShort(b, 0)

	protocol.WriteLShort(b, uint16(len(packs)))
	for _, p := range packs {
		protocol.WriteString(b, p.UUID)
		protocol.WriteString(b, p.Version)
		_ = binary.Write(b, binary.LittleEndian, p.Size)
		protocol.WriteString(b, "")
	}
	return b.Bytes()
}

func ResourcePackStack(mustAccept bool, packs []ResourcePackMeta) []byte {
	b := new(bytes.Buffer)
	b.WriteByte(IDResourcePackStack)
	if mustAccept {
		b.WriteByte(1)
	} else {
		b.WriteByte(0)
	}

	protocol.WriteVarInt(b, 0)

	protocol.WriteVarInt(b, uint32(len(packs)))
	for _, p := range packs {
		protocol.WriteString(b, p.UUID)
		protocol.WriteString(b, p.Version)
	}
	return b.Bytes()
}

func ResourcePackDataInfo(packID string, maxChunkSize, chunkCount uint32, compressedSize uint64, sha256Raw []byte) []byte {
	b := new(bytes.Buffer)
	b.WriteByte(IDResourcePackDataInfo)
	protocol.WriteString(b, packID)
	_ = binary.Write(b, binary.LittleEndian, maxChunkSize)
	_ = binary.Write(b, binary.LittleEndian, chunkCount)
	_ = binary.Write(b, binary.LittleEndian, compressedSize)
	protocol.WriteByteArray(b, sha256Raw)
	return b.Bytes()
}

func ResourcePackChunkData(packID string, chunkIndex uint32, progress uint64, payload []byte) []byte {
	b := new(bytes.Buffer)
	b.WriteByte(IDResourcePackChunkData)
	protocol.WriteString(b, packID)
	_ = binary.Write(b, binary.LittleEndian, chunkIndex)
	_ = binary.Write(b, binary.LittleEndian, progress)
	_ = binary.Write(b, binary.LittleEndian, uint32(len(payload)))
	b.Write(payload)
	return b.Bytes()
}
