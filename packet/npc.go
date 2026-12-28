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
	"strings"

	"ControCarro/protocol"
)

func npcBaseSize(species uint32) (w, h float32) {
	switch species {
	case 10:
		return 0.4, 0.7
	case 11:
		return 0.9, 1.4
	case 12:
		return 0.9, 0.9
	case 13:
		return 0.9, 1.3
	case 35:
		return 1.4, 0.9
	default:
		return 0.6, 1.95
	}
}

func AddNPC(eid int64, species uint32, x, y, z, yaw, pitch, scale float32, variant int32, nameTag string, immobile bool) []byte {
	if scale <= 0 {
		scale = 1.0
	}
	bw, bh := npcBaseSize(species)
	b := new(bytes.Buffer)
	b.WriteByte(0x0d)
	protocol.WriteSignedVarInt(b, int32(eid))
	protocol.WriteSignedVarInt(b, int32(eid))
	protocol.WriteVarInt(b, species)
	for _, v := range []float32{x, y, z, 0, 0, 0, pitch, yaw} {
		protocol.WriteLFloat(b, v)
	}
	protocol.WriteVarInt(b, 1)
	protocol.WriteString(b, "minecraft:health")
	protocol.WriteLFloat(b, 0)
	protocol.WriteLFloat(b, 20)
	protocol.WriteLFloat(b, 20)

	flags := int64(1)<<DataFlagCanShowNametag | int64(1)<<DataFlagAlwaysShowNametag
	if immobile {
		flags |= int64(1) << DataFlagImmobile
	}

	protocol.WriteVarInt(b, 6)
	protocol.WriteVarInt(b, DataFlags)
	protocol.WriteVarInt(b, DataTypeLong)
	protocol.WriteSignedVarLong(b, flags)

	protocol.WriteVarInt(b, DataVariant)
	protocol.WriteVarInt(b, DataTypeInt)
	protocol.WriteSignedVarInt(b, variant)

	protocol.WriteVarInt(b, DataNametag)
	protocol.WriteVarInt(b, DataTypeString)
	protocol.WriteString(b, nameTag)

	protocol.WriteVarInt(b, DataScale)
	protocol.WriteVarInt(b, DataTypeFloat)
	protocol.WriteLFloat(b, scale)

	protocol.WriteVarInt(b, DataBoundingBoxWidth)
	protocol.WriteVarInt(b, DataTypeFloat)
	protocol.WriteLFloat(b, bw*scale)

	protocol.WriteVarInt(b, DataBoundingBoxHeight)
	protocol.WriteVarInt(b, DataTypeFloat)
	protocol.WriteLFloat(b, bh*scale)

	protocol.WriteVarInt(b, 0)
	return b.Bytes()
}

func NPCMetadata(eid int64, species uint32, scale float32, variant int32, nameTag string, immobile bool) []byte {
	if scale <= 0 {
		scale = 1.0
	}
	bw, bh := npcBaseSize(species)
	b := new(bytes.Buffer)
	b.WriteByte(0x27)
	protocol.WriteSignedVarInt(b, int32(eid))

	flags := int64(1)<<DataFlagCanShowNametag | int64(1)<<DataFlagAlwaysShowNametag
	if immobile {
		flags |= int64(1) << DataFlagImmobile
	}

	protocol.WriteVarInt(b, 6)
	protocol.WriteVarInt(b, DataFlags)
	protocol.WriteVarInt(b, DataTypeLong)
	protocol.WriteSignedVarLong(b, flags)

	protocol.WriteVarInt(b, DataVariant)
	protocol.WriteVarInt(b, DataTypeInt)
	protocol.WriteSignedVarInt(b, variant)

	protocol.WriteVarInt(b, DataNametag)
	protocol.WriteVarInt(b, DataTypeString)
	protocol.WriteString(b, nameTag)

	protocol.WriteVarInt(b, DataScale)
	protocol.WriteVarInt(b, DataTypeFloat)
	protocol.WriteLFloat(b, scale)

	protocol.WriteVarInt(b, DataBoundingBoxWidth)
	protocol.WriteVarInt(b, DataTypeFloat)
	protocol.WriteLFloat(b, bw*scale)

	protocol.WriteVarInt(b, DataBoundingBoxHeight)
	protocol.WriteVarInt(b, DataTypeFloat)
	protocol.WriteLFloat(b, bh*scale)

	return b.Bytes()
}

func PlayerVisualMetadata(eid int64, nameTag string, scale float32, invisible, immobile, sneaking, sprinting, burning bool) []byte {
	if scale <= 0 {
		scale = 1.0
	}
	var flags int64 = (1 << DataFlagCanClimb) | (1 << DataFlagBreathing)
	if !invisible {
		flags |= (1 << DataFlagCanShowNametag) | (1 << DataFlagAlwaysShowNametag)
	} else {
		flags |= 1 << DataFlagInvisible
	}
	if immobile {
		flags |= 1 << DataFlagImmobile
	}
	if sneaking {
		flags |= 1 << 1
	}
	if sprinting {
		flags |= 1 << 3
	}
	if burning {
		flags |= 1
	}

	b := new(bytes.Buffer)
	b.WriteByte(0x27)
	protocol.WriteSignedVarInt(b, int32(eid))
	protocol.WriteVarInt(b, 3)

	protocol.WriteVarInt(b, DataFlags)
	protocol.WriteVarInt(b, DataTypeLong)
	protocol.WriteSignedVarLong(b, flags)

	protocol.WriteVarInt(b, DataNametag)
	protocol.WriteVarInt(b, DataTypeString)
	protocol.WriteString(b, nameTag)

	protocol.WriteVarInt(b, DataScale)
	protocol.WriteVarInt(b, DataTypeFloat)
	protocol.WriteLFloat(b, scale)

	return b.Bytes()
}

func AddLightningBolt(eid int64, x, y, z float32) []byte {
	b := new(bytes.Buffer)
	b.WriteByte(0x0d)
	protocol.WriteSignedVarInt(b, int32(eid))
	protocol.WriteSignedVarInt(b, int32(eid))
	protocol.WriteVarInt(b, 93)
	for _, v := range []float32{x, y, z, 0, 0, 0, 0, 0} {
		protocol.WriteLFloat(b, v)
	}
	protocol.WriteVarInt(b, 0)
	protocol.WriteVarInt(b, 0)
	protocol.WriteVarInt(b, 0)
	return b.Bytes()
}

const LevelEventParticleTotem int32 = 0x4000 | 43

func ParticleEventID(name string) (int32, bool) {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "bubble":
		return 0x4000 | 1, true
	case "crit":
		return 0x4000 | 2, true
	case "smoke":
		return 0x4000 | 4, true
	case "explode":
		return 0x4000 | 5, true
	case "evaporation", "poof":
		return 0x4000 | 6, true
	case "flame":
		return 0x4000 | 7, true
	case "lava":
		return 0x4000 | 8, true
	case "large_smoke":
		return 0x4000 | 9, true
	case "redstone":
		return 0x4000 | 10, true
	case "snowball":
		return 0x4000 | 13, true
	case "huge_explode":
		return 0x4000 | 14, true
	case "mob_flame":
		return 0x4000 | 16, true
	case "heart":
		return 0x4000 | 17, true
	case "portal":
		return 0x4000 | 20, true
	case "splash", "water":
		return 0x4000 | 21, true
	case "mob_spell", "spell":
		return 0x4000 | 26, true
	case "ink":
		return 0x4000 | 29, true
	case "slime":
		return 0x4000 | 30, true
	case "villager_angry", "angry":
		return 0x4000 | 32, true
	case "villager_happy", "happy":
		return 0x4000 | 33, true
	case "enchant":
		return 0x4000 | 34, true
	case "witch", "magic":
		return 0x4000 | 37, true
	case "totem":
		return LevelEventParticleTotem, true
	default:
		return 0, false
	}
}
