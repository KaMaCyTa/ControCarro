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
	IDSetDifficulty = byte(0x3c)
	IDChangeDim     = byte(0x3d)
	IDSetEntityLink = byte(0x29)
	IDBossEvent     = byte(0x4c)
	IDTransfer      = byte(0x56)
	IDSetTitle      = byte(0x59)
)

const (
	TitleTypeClear     int32 = 0
	TitleTypeReset     int32 = 1
	TitleTypeTitle     int32 = 2
	TitleTypeSubtitle  int32 = 3
	TitleTypeActionBar int32 = 4
	TitleTypeTimes     int32 = 5
)

const (
	BossEventTypeShow       uint32 = 0
	BossEventTypeRegister   uint32 = 1
	BossEventTypeHide       uint32 = 2
	BossEventTypeUnregister uint32 = 3
	BossEventTypeHealth     uint32 = 4
	BossEventTypeTitle      uint32 = 5
	BossEventTypeProperties uint32 = 6
	BossEventTypeTexture    uint32 = 7
)

const (
	EntityLinkRemove    byte = 0
	EntityLinkRider     byte = 1
	EntityLinkPassenger byte = 2

	DataFlagImmobile = 16
)

func SetTitle(titleType int32, text string, fadeIn, stay, fadeOut int32) []byte {
	b := new(bytes.Buffer)
	b.WriteByte(IDSetTitle)
	protocol.WriteSignedVarInt(b, titleType)
	protocol.WriteString(b, text)
	protocol.WriteSignedVarInt(b, fadeIn)
	protocol.WriteSignedVarInt(b, stay)
	protocol.WriteSignedVarInt(b, fadeOut)
	return b.Bytes()
}

func BossEventShow(bossEID int64, title string, healthPercent float32, darken uint16, color, overlay uint32) []byte {
	if healthPercent < 0 {
		healthPercent = 0
	}
	if healthPercent > 1 {
		healthPercent = 1
	}
	b := new(bytes.Buffer)
	b.WriteByte(IDBossEvent)
	protocol.WriteSignedVarLong(b, bossEID)
	protocol.WriteVarInt(b, BossEventTypeShow)
	protocol.WriteString(b, title)
	protocol.WriteLFloat(b, healthPercent)
	protocol.WriteLShort(b, darken)
	protocol.WriteVarInt(b, color)
	protocol.WriteVarInt(b, overlay)
	return b.Bytes()
}

func BossEventHide(bossEID int64) []byte {
	b := new(bytes.Buffer)
	b.WriteByte(IDBossEvent)
	protocol.WriteSignedVarLong(b, bossEID)
	protocol.WriteVarInt(b, BossEventTypeHide)
	return b.Bytes()
}

func BossEventHealth(bossEID int64, healthPercent float32) []byte {
	if healthPercent < 0 {
		healthPercent = 0
	}
	if healthPercent > 1 {
		healthPercent = 1
	}
	b := new(bytes.Buffer)
	b.WriteByte(IDBossEvent)
	protocol.WriteSignedVarLong(b, bossEID)
	protocol.WriteVarInt(b, BossEventTypeHealth)
	protocol.WriteLFloat(b, healthPercent)
	return b.Bytes()
}

func BossEventTitle(bossEID int64, title string) []byte {
	b := new(bytes.Buffer)
	b.WriteByte(IDBossEvent)
	protocol.WriteSignedVarLong(b, bossEID)
	protocol.WriteVarInt(b, BossEventTypeTitle)
	protocol.WriteString(b, title)
	return b.Bytes()
}

func Transfer(address string, port uint16) []byte {
	b := new(bytes.Buffer)
	b.WriteByte(IDTransfer)
	protocol.WriteString(b, address)
	protocol.WriteLShort(b, port)
	return b.Bytes()
}

func SetDifficulty(difficulty uint32) []byte {
	b := new(bytes.Buffer)
	b.WriteByte(IDSetDifficulty)
	protocol.WriteVarInt(b, difficulty)
	return b.Bytes()
}

func ChangeDimension(dimension int32, x, y, z float32, respawn bool) []byte {
	b := new(bytes.Buffer)
	b.WriteByte(IDChangeDim)
	protocol.WriteSignedVarInt(b, dimension)
	protocol.WriteLFloat(b, x)
	protocol.WriteLFloat(b, y)
	protocol.WriteLFloat(b, z)
	if respawn {
		b.WriteByte(1)
	} else {
		b.WriteByte(0)
	}
	return b.Bytes()
}

func SetEntityLink(fromEID, toEID int64, linkType byte) []byte {
	b := new(bytes.Buffer)
	b.WriteByte(IDSetEntityLink)
	protocol.WriteSignedVarLong(b, fromEID)
	protocol.WriteSignedVarLong(b, toEID)
	b.WriteByte(linkType)
	return b.Bytes()
}

func AddFloatingText(entityID int64, x, y, z float32, text string) []byte {
	b := new(bytes.Buffer)
	b.WriteByte(0x0c)

	var uuid [16]byte
	binary.LittleEndian.PutUint64(uuid[0:8], uint64(entityID)^0x484f4c4f4752414d)
	binary.LittleEndian.PutUint64(uuid[8:16], uint64(entityID)*0x9e3779b97f4a7c15)
	b.Write(uuid[:])

	protocol.WriteString(b, "")
	protocol.WriteSignedVarInt(b, int32(entityID))
	protocol.WriteSignedVarInt(b, int32(entityID))

	protocol.WriteLFloat(b, x)
	protocol.WriteLFloat(b, y)
	protocol.WriteLFloat(b, z)

	for i := 0; i < 6; i++ {
		protocol.WriteLFloat(b, 0)
	}

	protocol.WriteSignedVarInt(b, 0)

	var flags int64 = (1 << DataFlagImmobile) |
		(1 << DataFlagCanShowNametag) |
		(1 << DataFlagAlwaysShowNametag)

	protocol.WriteVarInt(b, 5)

	protocol.WriteVarInt(b, DataFlags)
	protocol.WriteVarInt(b, DataTypeLong)
	protocol.WriteSignedVarLong(b, flags)

	protocol.WriteVarInt(b, DataNametag)
	protocol.WriteVarInt(b, DataTypeString)
	protocol.WriteString(b, text)

	protocol.WriteVarInt(b, DataScale)
	protocol.WriteVarInt(b, DataTypeFloat)
	protocol.WriteLFloat(b, 0.001)

	protocol.WriteVarInt(b, DataBoundingBoxWidth)
	protocol.WriteVarInt(b, DataTypeFloat)
	protocol.WriteLFloat(b, 0.0)

	protocol.WriteVarInt(b, DataBoundingBoxHeight)
	protocol.WriteVarInt(b, DataTypeFloat)
	protocol.WriteLFloat(b, 0.0)

	return b.Bytes()
}

func AddBoat(entityID int32, woodMeta int32, x, y, z, yaw float32) []byte {
	b := new(bytes.Buffer)
	b.WriteByte(0x0d)

	protocol.WriteSignedVarInt(b, entityID)
	protocol.WriteSignedVarInt(b, entityID)
	protocol.WriteVarInt(b, 90)

	protocol.WriteLFloat(b, x)
	protocol.WriteLFloat(b, y)
	protocol.WriteLFloat(b, z)

	protocol.WriteLFloat(b, 0)
	protocol.WriteLFloat(b, 0)
	protocol.WriteLFloat(b, 0)
	protocol.WriteLFloat(b, 0)
	protocol.WriteLFloat(b, yaw)

	protocol.WriteVarInt(b, 0)

	protocol.WriteVarInt(b, 2)

	protocol.WriteVarInt(b, DataFlags)
	protocol.WriteVarInt(b, DataTypeLong)
	protocol.WriteSignedVarLong(b, 0)

	protocol.WriteVarInt(b, DataVariant)
	protocol.WriteVarInt(b, DataTypeInt)
	protocol.WriteSignedVarInt(b, woodMeta)

	protocol.WriteVarInt(b, 0)

	return b.Bytes()
}

func RiderSeatMetadata(riderEID int64, riding bool, seatX, seatY, seatZ float32) []byte {
	b := new(bytes.Buffer)
	b.WriteByte(0x27)
	protocol.WriteSignedVarInt(b, int32(riderEID))

	flags := int64(1)<<DataFlagCanShowNametag | int64(1)<<DataFlagAlwaysShowNametag | int64(1)<<DataFlagCanClimb | int64(1)<<DataFlagBreathing
	if riding {
		flags |= int64(1) << DataFlagRiding
	}

	protocol.WriteVarInt(b, 5)

	protocol.WriteVarInt(b, DataFlags)
	protocol.WriteVarInt(b, DataTypeLong)
	protocol.WriteSignedVarLong(b, flags)

	protocol.WriteVarInt(b, DataRiderSeatPosition)
	protocol.WriteVarInt(b, DataTypeVec3f)
	protocol.WriteLFloat(b, seatX)
	protocol.WriteLFloat(b, seatY)
	protocol.WriteLFloat(b, seatZ)

	protocol.WriteVarInt(b, DataRiderRotationLocked)
	protocol.WriteVarInt(b, DataTypeByte)
	b.WriteByte(0)

	protocol.WriteVarInt(b, DataRiderMaxRotation)
	protocol.WriteVarInt(b, DataTypeFloat)
	protocol.WriteLFloat(b, 180.0)

	protocol.WriteVarInt(b, DataRiderMinRotation)
	protocol.WriteVarInt(b, DataTypeFloat)
	protocol.WriteLFloat(b, -180.0)

	return b.Bytes()
}

func AddBossDummyEntity(entityID int64, x, y, z float32, title string, healthPercent float32) []byte {
	if healthPercent < 0 {
		healthPercent = 0
	}
	if healthPercent > 1 {
		healthPercent = 1
	}
	b := new(bytes.Buffer)
	b.WriteByte(0x0d)

	protocol.WriteSignedVarInt(b, int32(entityID))
	protocol.WriteSignedVarInt(b, int32(entityID))
	protocol.WriteVarInt(b, 37)

	protocol.WriteLFloat(b, x)
	protocol.WriteLFloat(b, y)
	protocol.WriteLFloat(b, z)

	protocol.WriteLFloat(b, 0)
	protocol.WriteLFloat(b, 0)
	protocol.WriteLFloat(b, 0)
	protocol.WriteLFloat(b, 0)
	protocol.WriteLFloat(b, 0)

	protocol.WriteVarInt(b, 1)
	protocol.WriteString(b, "minecraft:health")
	protocol.WriteLFloat(b, 0)
	protocol.WriteLFloat(b, 100)
	protocol.WriteLFloat(b, healthPercent*100)

	var flags int64 = (1 << DataFlagInvisible) | (1 << DataFlagImmobile)
	protocol.WriteVarInt(b, 3)

	protocol.WriteVarInt(b, DataFlags)
	protocol.WriteVarInt(b, DataTypeLong)
	protocol.WriteSignedVarLong(b, flags)

	protocol.WriteVarInt(b, DataNametag)
	protocol.WriteVarInt(b, DataTypeString)
	protocol.WriteString(b, title)

	protocol.WriteVarInt(b, DataScale)
	protocol.WriteVarInt(b, DataTypeFloat)
	protocol.WriteLFloat(b, 0.0)

	protocol.WriteVarInt(b, 0)

	return b.Bytes()
}

func BossDummyHealth(entityID int64, healthPercent float32) []byte {
	if healthPercent < 0 {
		healthPercent = 0
	}
	if healthPercent > 1 {
		healthPercent = 1
	}
	b := new(bytes.Buffer)
	b.WriteByte(0x1e)
	protocol.WriteSignedVarInt(b, int32(entityID))
	protocol.WriteVarInt(b, 1)
	writeAttribute(b, 0, 100, healthPercent*100, 100, "minecraft:health")
	return b.Bytes()
}

func BossDummyTitle(entityID int64, title string) []byte {
	b := new(bytes.Buffer)
	b.WriteByte(0x27)
	protocol.WriteSignedVarInt(b, int32(entityID))
	protocol.WriteVarInt(b, 1)
	protocol.WriteVarInt(b, DataNametag)
	protocol.WriteVarInt(b, DataTypeString)
	protocol.WriteString(b, title)
	return b.Bytes()
}
