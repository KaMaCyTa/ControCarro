//   _____            _             _____
//  / ____|          | |           / ____|
// | |     ___  _ __ | |_ _ __ ___| |     __ _ _ __ _ __ ___
// | |    / _ \| '_ \| __| '__/ _ \ |    / _` | '__| '__/ _ \
// | |___| (_) | | | | |_| | | (_) | |___| (_| | |  | | | (_) |
//  \_____\___/|_| |_|\__|_|  \___/ \_____\__,_|_|  |_|  \___/
// author: vk.com/kamacyta

package packet

import (
	"ControCarro/protocol"
	"bytes"
)

func AddMob(id int32, kind uint32, x, y, z, yaw, pitch, health, maxHealth float32, baby, sheared, burning bool, colour byte) []byte {
	b := new(bytes.Buffer)
	b.WriteByte(0x0d)
	protocol.WriteSignedVarInt(b, id)
	protocol.WriteSignedVarInt(b, id)
	protocol.WriteVarInt(b, kind)
	for _, v := range []float32{x, y, z, 0, 0, 0, pitch, yaw} {
		protocol.WriteLFloat(b, v)
	}
	protocol.WriteVarInt(b, 1)
	protocol.WriteString(b, "minecraft:health")
	protocol.WriteLFloat(b, 0)
	protocol.WriteLFloat(b, health)
	protocol.WriteLFloat(b, maxHealth)
	fields := uint32(2)
	if kind == 13 {
		fields++
	}
	if kind == 33 {
		fields += 4
	}
	protocol.WriteVarInt(b, fields)
	protocol.WriteVarInt(b, 0)
	protocol.WriteVarInt(b, 7)
	var flags int64
	if baby {
		flags |= 1 << 11
	}
	if burning {
		flags |= 1
	}
	if sheared {
		flags |= 1 << 29
	}
	protocol.WriteSignedVarLong(b, flags)
	if kind == 13 {
		protocol.WriteVarInt(b, 3)
		protocol.WriteVarInt(b, 0)
		b.WriteByte(colour)
	}
	protocol.WriteVarInt(b, 39)
	protocol.WriteVarInt(b, 3)
	if baby {
		protocol.WriteLFloat(b, 0.5)
	} else {
		protocol.WriteLFloat(b, 1)
	}
	if kind == 33 {

		writeCreeperByte(b, 19, 0)
		writeCreeperByte(b, 20, 0)
		writeCreeperByte(b, 21, -1)
		protocol.WriteVarInt(b, 56)
		protocol.WriteVarInt(b, 2)
		protocol.WriteSignedVarInt(b, 30)
	}
	protocol.WriteVarInt(b, 0)
	return b.Bytes()
}

func MobMetadata(id int32, baby, sheared, burning bool, colour byte, sheep bool) []byte {
	b := new(bytes.Buffer)
	b.WriteByte(0x27)
	protocol.WriteSignedVarInt(b, id)
	n := uint32(2)
	if sheep {
		n++
	}
	protocol.WriteVarInt(b, n)
	protocol.WriteVarInt(b, 0)
	protocol.WriteVarInt(b, 7)
	var flags int64
	if baby {
		flags |= 1 << 11
	}
	if burning {
		flags |= 1
	}
	if sheared {
		flags |= 1 << 29
	}
	if burning {
		flags |= 1
	}
	protocol.WriteSignedVarLong(b, flags)
	if sheep {
		protocol.WriteVarInt(b, 3)
		protocol.WriteVarInt(b, 0)
		b.WriteByte(colour)
	}
	writeMobScale(b, baby)
	return b.Bytes()
}

func writeMobScale(b *bytes.Buffer, baby bool) {
	protocol.WriteVarInt(b, 39)
	protocol.WriteVarInt(b, 3)
	if baby {
		protocol.WriteLFloat(b, .5)
	} else {
		protocol.WriteLFloat(b, 1)
	}
}

func MobHealth(id int32, health, max float32) []byte {
	b := new(bytes.Buffer)
	b.WriteByte(0x1e)
	protocol.WriteSignedVarInt(b, id)
	protocol.WriteVarInt(b, 1)
	writeAttribute(b, 0, max, health, max, "minecraft:health")
	return b.Bytes()
}

func writeCreeperByte(b *bytes.Buffer, property uint32, value int32) {
	protocol.WriteVarInt(b, property)
	protocol.WriteVarInt(b, 0)
	b.WriteByte(byte(value))
}

func CreeperFuse(id int32, active bool) []byte {
	b := new(bytes.Buffer)
	b.WriteByte(0x27)
	protocol.WriteSignedVarInt(b, id)
	protocol.WriteVarInt(b, 5)
	protocol.WriteVarInt(b, 0)
	protocol.WriteVarInt(b, 7)
	var flags int64
	if active {
		flags |= 1 << 10
	}
	protocol.WriteSignedVarLong(b, flags)
	writeCreeperByte(b, 19, 0)
	writeCreeperByte(b, 20, 0)
	if active {
		writeCreeperByte(b, 21, 1)
	} else {
		writeCreeperByte(b, 21, -1)
	}
	protocol.WriteVarInt(b, 56)
	protocol.WriteVarInt(b, 2)
	protocol.WriteSignedVarInt(b, 30)
	return b.Bytes()
}

func MobMetadataState(id int32, baby, sheared, burning bool, colour byte, sheep, inLove, ignited, moving bool, attacking ...bool) []byte {
	b := new(bytes.Buffer)
	b.WriteByte(0x27)
	protocol.WriteSignedVarInt(b, id)
	n := uint32(2)
	if sheep {
		n++
	}
	protocol.WriteVarInt(b, n)
	protocol.WriteVarInt(b, 0)
	protocol.WriteVarInt(b, 7)
	var flags int64
	if baby {
		flags |= 1 << 11
	}
	if sheared {
		flags |= 1 << 29
	}
	if burning {
		flags |= 1
	}
	if inLove {
		flags |= 1 << 7
	}
	if ignited {
		flags |= 1 << 10
	}
	if moving {
		flags |= 1 << 32
	}
	if len(attacking) != 0 && attacking[0] {
		flags |= 1 << 41
		flags |= 1 << 4
	}
	protocol.WriteSignedVarLong(b, flags)
	if sheep {
		protocol.WriteVarInt(b, 3)
		protocol.WriteVarInt(b, 0)
		b.WriteByte(colour)
	}
	writeMobScale(b, baby)
	return b.Bytes()
}

func PlayerFireData(id int64, burning bool) []byte {
	b := new(bytes.Buffer)
	b.WriteByte(0x27)
	protocol.WriteSignedVarInt(b, int32(id))
	protocol.WriteVarInt(b, 1)
	protocol.WriteVarInt(b, 0)
	protocol.WriteVarInt(b, 7)
	flags := int64(1)<<DataFlagCanShowNametag | int64(1)<<DataFlagAlwaysShowNametag | int64(1)<<DataFlagCanClimb | int64(1)<<DataFlagBreathing
	if burning {
		flags |= 1
	}
	protocol.WriteSignedVarLong(b, flags)
	return b.Bytes()
}

func MobTarget(id int32, target int64) []byte {
	b := new(bytes.Buffer)
	b.WriteByte(0x27)
	protocol.WriteSignedVarInt(b, id)
	protocol.WriteVarInt(b, 1)
	protocol.WriteVarInt(b, 6)
	protocol.WriteVarInt(b, 7)
	protocol.WriteSignedVarLong(b, target)
	return b.Bytes()
}

func CreeperSwell(id int32, progress, total int32) []byte {
	if total < 1 {
		total = 30
	}
	if progress < 0 {
		progress = 0
	}
	if progress > total {
		progress = total
	}
	direction := int32(1)
	if progress == 0 {
		direction = -1
	}
	b := new(bytes.Buffer)
	b.WriteByte(0x27)
	protocol.WriteSignedVarInt(b, id)
	protocol.WriteVarInt(b, 4)
	writeCreeperByte(b, 19, progress)
	old := progress - 1
	if old < 0 {
		old = 0
	}
	writeCreeperByte(b, 20, old)
	writeCreeperByte(b, 21, direction)
	protocol.WriteVarInt(b, 56)
	protocol.WriteVarInt(b, 2)
	protocol.WriteSignedVarInt(b, total)
	return b.Bytes()
}

func MoveMobOrientation(id int32, x, y, z, yaw, pitch, headYaw float32, onGround bool) []byte {
	b := new(bytes.Buffer)
	b.WriteByte(0x12)
	protocol.WriteSignedVarInt(b, id)
	protocol.WriteLFloat(b, x)
	protocol.WriteLFloat(b, y)
	protocol.WriteLFloat(b, z)
	protocol.WriteByteRotation(b, pitch)
	protocol.WriteByteRotation(b, yaw)
	protocol.WriteByteRotation(b, headYaw)
	if onGround {
		b.WriteByte(1)
	} else {
		b.WriteByte(0)
	}
	b.WriteByte(0)
	return b.Bytes()
}
