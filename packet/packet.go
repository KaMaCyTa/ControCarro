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
	"compress/zlib"
	"encoding/binary"
	"io"
	"sync"
	"sync/atomic"

	"ControCarro/item"
	"ControCarro/protocol"
)

const MaxHealth = 20.0

const EyeHeight = 1.62

const (
	EntityEventHurt         = 2
	EntityEventDeath        = 3
	EntityEventEatGrass     = 10
	EntityEventAmbient      = 16
	EntityEventArmSwing     = 4
	EntityEventCreeperPrime = 32

	EntityEventEating       = 57
	EntityEventConsumeTotem = 65
)

const (
	DataFlags               = 0
	DataNametag             = 4
	DataAir                 = 7
	DataPotionColor         = 8
	DataPotionAmbient       = 9
	DataPotionAuxValue      = 37
	DataLeadHolderEID       = 38
	DataScale               = 39
	DataMaxAir              = 43
	DataBoundingBoxWidth    = 54
	DataBoundingBoxHeight   = 55
	DataFuseLength          = 56
	DataRiderSeatPosition   = 57
	DataRiderRotationLocked = 58
	DataRiderMaxRotation    = 59
	DataRiderMinRotation    = 60

	DataTypeByte   = 0
	DataTypeShort  = 1
	DataTypeInt    = 2
	DataTypeFloat  = 3
	DataTypeString = 4
	DataTypeLong   = 7
	DataTypeVec3f  = 8
)

const (
	DataFlagOnFire            = 0
	DataFlagSneaking          = 1
	DataFlagRiding            = 2
	DataFlagSprinting         = 3
	DataFlagInvisible         = 5
	DataFlagIgnited           = 10
	DataFlagCanShowNametag    = 14
	DataFlagAlwaysShowNametag = 15
	DataFlagCanClimb          = 19
	DataFlagGliding           = 30
	DataFlagBreathing         = 33
)

const (
	LevelEventSoundClick          = 1000
	LevelEventParticleHeart       = 0x4000 | 17
	LevelEventParticlePortal      = 0x4000 | 20
	LevelEventParticleEvaporation = 0x4000 | 6
	LevelEventSoundDoor           = 1003
	LevelEventSoundTotem          = 1052
	LevelEventSoundOrb            = 1051
	LevelEventSoundPop            = 1030
	LevelEventRedstoneTrigger     = 3500
	LevelEventParticleDestroy     = 2001
	LevelEventBoneMealUse         = 2005
	LevelEventParticlePunchBlock  = 2014
	LevelEventBlockStartBreak     = 3600
	LevelEventBlockStopBreak      = 3601
)

const PacketUpdateBlock = 0x16

func UpdateAttributes(entityID int64, health, food, saturation, exhaustion float32) []byte {
	return PlayerAttributes(entityID, health, food, saturation, exhaustion, 0, 0)
}

func PlayerAttributes(entityID int64, health, food, saturation, exhaustion float32, level int32, progress float32) []byte {
	b := new(bytes.Buffer)
	b.WriteByte(0x1e)
	protocol.WriteSignedVarInt(b, int32(entityID))
	protocol.WriteVarInt(b, 7)
	writeAttribute(b, 0, MaxHealth, health, MaxHealth, "minecraft:health")
	writeAttribute(b, 0, 20, food, 20, "minecraft:player.hunger")
	writeAttribute(b, 0, 20, saturation, 20, "minecraft:player.saturation")
	writeAttribute(b, 0, 5, exhaustion, 0, "minecraft:player.exhaustion")
	writeAttribute(b, 0, 24791, float32(level), 0, "minecraft:player.level")
	writeAttribute(b, 0, 1, progress, 0, "minecraft:player.experience")
	writeAttribute(b, 0, 10, 0.1, 0.1, "minecraft:movement")
	return b.Bytes()
}

func UpdateExperience(entityID int64, level int32, progress float32) []byte {
	b := new(bytes.Buffer)
	b.WriteByte(0x1e)
	protocol.WriteSignedVarInt(b, int32(entityID))
	protocol.WriteVarInt(b, 2)
	writeAttribute(b, 0, 24791, float32(level), 0, "minecraft:player.level")
	writeAttribute(b, 0, 1, progress, 0, "minecraft:player.experience")
	return b.Bytes()
}

func MovementSpeedAttribute(entityID int64, speed float32) []byte {
	b := new(bytes.Buffer)
	b.WriteByte(0x1e)
	protocol.WriteSignedVarInt(b, int32(entityID))
	protocol.WriteVarInt(b, 1)
	writeAttribute(b, 0, 10, speed, 0.1, "minecraft:movement")
	return b.Bytes()
}

func PlayerFullFlags(burning, sneaking, riding, sprinting, invisible, immobile, gliding, breathing bool) int64 {
	var flags int64 = int64(1) << DataFlagCanClimb
	if !invisible {
		flags |= int64(1)<<DataFlagCanShowNametag | int64(1)<<DataFlagAlwaysShowNametag
	} else {
		flags |= int64(1) << DataFlagInvisible
	}
	if burning {
		flags |= int64(1) << DataFlagOnFire
	}
	if sneaking {
		flags |= int64(1) << DataFlagSneaking
	}
	if riding {
		flags |= int64(1) << DataFlagRiding
	}
	if sprinting {
		flags |= int64(1) << DataFlagSprinting
	}
	if immobile {
		flags |= int64(1) << DataFlagImmobile
	}
	if gliding {
		flags |= int64(1) << DataFlagGliding
	}
	if breathing {
		flags |= int64(1) << DataFlagBreathing
	}
	return flags
}

func SetEntityFlags(entityID int64, flags int64) []byte {
	b := new(bytes.Buffer)
	b.WriteByte(0x27)
	protocol.WriteSignedVarInt(b, int32(entityID))
	protocol.WriteVarInt(b, 1)
	protocol.WriteVarInt(b, DataFlags)
	protocol.WriteVarInt(b, DataTypeLong)
	protocol.WriteSignedVarLong(b, flags)
	return b.Bytes()
}

func PlayerFlagsData(entityID int64, burning, invisible bool) []byte {
	return SetEntityFlags(entityID, PlayerFullFlags(burning, false, false, false, invisible, false, false, true))
}

func PlayerMetadata(entityID int64, burning, invisible bool, potionColor int32, potionAmbient bool) []byte {
	return PlayerMetadataWithFlags(entityID, PlayerFullFlags(burning, false, false, false, invisible, false, false, true), potionColor, potionAmbient)
}

func PlayerMetadataWithFlags(entityID int64, flags int64, potionColor int32, potionAmbient bool) []byte {
	b := new(bytes.Buffer)
	b.WriteByte(0x27)
	protocol.WriteSignedVarInt(b, int32(entityID))
	protocol.WriteVarInt(b, 3)

	protocol.WriteVarInt(b, DataFlags)
	protocol.WriteVarInt(b, DataTypeLong)
	protocol.WriteSignedVarLong(b, flags)

	protocol.WriteVarInt(b, DataPotionColor)
	protocol.WriteVarInt(b, DataTypeInt)
	protocol.WriteSignedVarInt(b, potionColor)

	protocol.WriteVarInt(b, DataPotionAmbient)
	protocol.WriteVarInt(b, DataTypeByte)
	if potionAmbient {
		b.WriteByte(1)
	} else {
		b.WriteByte(0)
	}
	return b.Bytes()
}

func PopupText(text string) []byte {
	b := new(bytes.Buffer)
	b.WriteByte(0x09)
	b.WriteByte(3)
	protocol.WriteString(b, text)
	protocol.WriteString(b, "")
	return b.Bytes()
}

func TipText(text string) []byte {
	b := new(bytes.Buffer)
	b.WriteByte(0x09)
	b.WriteByte(4)
	protocol.WriteString(b, text)
	return b.Bytes()
}

func GameRulesChanged(rules map[string]bool) []byte {
	b := new(bytes.Buffer)
	b.WriteByte(0x48)
	protocol.WriteVarInt(b, uint32(len(rules)))
	for name, val := range rules {
		protocol.WriteString(b, name)
		protocol.WriteVarInt(b, 1)
		if val {
			b.WriteByte(1)
		} else {
			b.WriteByte(0)
		}
	}
	return b.Bytes()
}

func MobEffect(entityID int64, event byte, effectID, amplifier, duration int32, particles bool) []byte {
	b := new(bytes.Buffer)
	b.WriteByte(0x1d)
	protocol.WriteSignedVarInt(b, int32(entityID))
	b.WriteByte(event)
	protocol.WriteSignedVarInt(b, effectID)
	protocol.WriteSignedVarInt(b, amplifier)
	if particles {
		b.WriteByte(1)
	} else {
		b.WriteByte(0)
	}
	protocol.WriteSignedVarInt(b, duration)
	return b.Bytes()
}

func writeAttribute(b *bytes.Buffer, min, max, value, def float32, name string) {
	protocol.WriteLFloat(b, min)
	protocol.WriteLFloat(b, max)
	protocol.WriteLFloat(b, value)
	protocol.WriteLFloat(b, def)
	protocol.WriteString(b, name)
}

func HealthUpdate(entityID int64, health float32) []byte {
	b := new(bytes.Buffer)

	b.WriteByte(0x1e)
	protocol.WriteSignedVarInt(b, int32(entityID))

	protocol.WriteVarInt(b, 1)

	writeAttribute(b, 0, MaxHealth, health, MaxHealth, "minecraft:health")

	return b.Bytes()
}

func EntityEvent(entityID int64, event byte, data int32) []byte {
	b := new(bytes.Buffer)

	b.WriteByte(0x1c)
	protocol.WriteSignedVarInt(b, int32(entityID))

	b.WriteByte(event)
	protocol.WriteSignedVarInt(b, data)

	return b.Bytes()
}

func Respawn(x, y, z float32) []byte {
	b := new(bytes.Buffer)

	b.WriteByte(0x2d)

	protocol.WriteLFloat(b, x)
	protocol.WriteLFloat(b, y+EyeHeight)
	protocol.WriteLFloat(b, z)

	return b.Bytes()
}

func writeEntityMetadata(b *bytes.Buffer, breathing, canClimb bool, nametag string) {
	writeEntityMetadataWithFlags(b, breathing, canClimb, nametag, 0)
}

func writeEntityMetadataWithFlags(b *bytes.Buffer, breathing, canClimb bool, nametag string, extraFlags int64) {
	flags := extraFlags
	if canClimb {
		flags |= int64(1) << DataFlagCanClimb
	}
	if breathing {
		flags |= int64(1) << DataFlagBreathing
	}

	protocol.WriteVarInt(b, 6)

	protocol.WriteVarInt(b, DataFlags)
	protocol.WriteVarInt(b, DataTypeLong)
	protocol.WriteSignedVarLong(b, flags)

	protocol.WriteVarInt(b, DataNametag)
	protocol.WriteVarInt(b, DataTypeString)
	protocol.WriteString(b, nametag)

	protocol.WriteVarInt(b, DataAir)
	protocol.WriteVarInt(b, DataTypeShort)
	protocol.WriteLShort(b, 400)

	protocol.WriteVarInt(b, DataLeadHolderEID)
	protocol.WriteVarInt(b, DataTypeLong)
	protocol.WriteSignedVarLong(b, -1)

	protocol.WriteVarInt(b, DataScale)
	protocol.WriteVarInt(b, DataTypeFloat)
	protocol.WriteLFloat(b, 1.0)

	protocol.WriteVarInt(b, DataMaxAir)
	protocol.WriteVarInt(b, DataTypeShort)
	protocol.WriteLShort(b, 400)
}

func SetEntityData(entityID int64) []byte {
	return SetEntityDataWithName(entityID, "")
}

func SetEntityDataWithName(entityID int64, name string) []byte {
	b := new(bytes.Buffer)

	b.WriteByte(0x27)
	protocol.WriteSignedVarInt(b, int32(entityID))

	flags := int64(0)
	if name != "" {
		flags = int64(1)<<DataFlagCanShowNametag | int64(1)<<DataFlagAlwaysShowNametag
	}
	writeEntityMetadataWithFlags(b, true, true, name, flags)

	return b.Bytes()
}

func ItemEntityData(entityID int32) []byte {
	b := new(bytes.Buffer)

	b.WriteByte(0x27)
	protocol.WriteSignedVarInt(b, int32(entityID))

	writeEntityMetadata(b, false, false, "")

	return b.Bytes()
}

func AdventureSettings(gm int32, operator bool) []byte {
	return AdventureSettingsCustom(gm, operator, gm == 1 || gm == 3, gm == 3)
}

func AdventureSettingsCustom(gm int32, operator, allowFlight, flying bool) []byte {
	b := new(bytes.Buffer)

	b.WriteByte(0x37)

	var flags uint32 = 1 << 5

	switch gm {
	case 1:
		flags |= 1 << 6
		flags |= 1 << 8
	case 2:

	case 3:
		flags |= 1 << 0
		flags |= 1 << 1
		flags |= 1 << 6
		flags |= 1 << 7
		flags |= 1 << 9
	default:
		flags |= 1 << 8
	}
	if allowFlight {
		flags |= 1 << 6
	}
	if flying {
		flags |= 1 << 6
		flags |= 1 << 9
	}

	protocol.WriteVarInt(b, flags)

	var permission uint32
	if operator {
		permission = 1
	}
	protocol.WriteVarInt(b, permission)

	return b.Bytes()
}

func PlayStatus(status int32) []byte {
	b := new(bytes.Buffer)
	b.WriteByte(0x02)
	_ = binary.Write(b, binary.BigEndian, status)
	return b.Bytes()
}

func Disconnect(message string) []byte {
	b := new(bytes.Buffer)

	b.WriteByte(0x05)
	b.WriteByte(0)

	protocol.WriteString(b, message)

	return b.Bytes()
}

func SetPlayerGameType(gm int32) []byte {
	b := new(bytes.Buffer)

	b.WriteByte(0x3e)
	protocol.WriteSignedVarInt(b, gm)

	return b.Bytes()
}

func RawText(message string) []byte {
	b := new(bytes.Buffer)

	b.WriteByte(0x09)
	b.WriteByte(5)

	protocol.WriteString(b, message)
	protocol.WriteString(b, "")

	return b.Bytes()
}

func ChatText(source, message string) []byte {
	b := new(bytes.Buffer)

	b.WriteByte(0x09)
	b.WriteByte(1)

	protocol.WriteString(b, source)
	protocol.WriteString(b, message)
	protocol.WriteString(b, "")

	return b.Bytes()
}

func AddItemEntity(entityID int32, stack item.Stack, x, y, z float32) []byte {
	return AddItemEntityMotion(entityID, stack, x, y, z, 0, 0.15, 0)
}

func AddItemEntityMotion(entityID int32, stack item.Stack, x, y, z, vx, vy, vz float32) []byte {
	b := new(bytes.Buffer)
	b.WriteByte(0x0f)
	protocol.WriteSignedVarInt(b, entityID)
	protocol.WriteSignedVarInt(b, entityID)
	item.WriteSlot(b, stack)
	protocol.WriteLFloat(b, x)
	protocol.WriteLFloat(b, y)
	protocol.WriteLFloat(b, z)
	protocol.WriteLFloat(b, vx)
	protocol.WriteLFloat(b, vy)
	protocol.WriteLFloat(b, vz)
	return b.Bytes()
}

func TakeItemEntity(target int64, eid int32) []byte {
	b := new(bytes.Buffer)

	b.WriteByte(0x11)

	protocol.WriteSignedVarInt(b, int32(target))
	protocol.WriteSignedVarInt(b, eid)

	return b.Bytes()
}

func RemoveEntity(eid int32) []byte {
	b := new(bytes.Buffer)

	b.WriteByte(0x0e)

	protocol.WriteSignedVarInt(b, eid)

	return b.Bytes()
}

func MoveEntity(entityID int32, x, y, z float32) []byte {
	return MoveEntityRotation(entityID, x, y, z, 0, 0, true)
}

func MoveEntityState(entityID int32, x, y, z float32, onGround bool) []byte {
	return MoveEntityRotation(entityID, x, y, z, 0, 0, onGround)
}

func MoveEntityRotation(entityID int32, x, y, z, yaw, pitch float32, onGround bool) []byte {
	b := new(bytes.Buffer)
	b.WriteByte(0x12)
	protocol.WriteSignedVarInt(b, entityID)
	protocol.WriteLFloat(b, x)
	protocol.WriteLFloat(b, y)
	protocol.WriteLFloat(b, z)
	protocol.WriteByteRotation(b, pitch)
	protocol.WriteByteRotation(b, yaw)
	protocol.WriteByteRotation(b, yaw)
	if onGround {
		b.WriteByte(1)
	} else {
		b.WriteByte(0)
	}
	b.WriteByte(0)
	return b.Bytes()
}

func ContainerSetSlot(slot int32, stack item.Stack) []byte {
	b := new(bytes.Buffer)

	b.WriteByte(0x32)

	b.WriteByte(0)

	protocol.WriteSignedVarInt(b, slot)
	protocol.WriteSignedVarInt(b, 0)

	item.WriteSlot(b, stack)

	b.WriteByte(0)

	return b.Bytes()
}

func ContainerSetContent(entityID int64, inv [36]item.Stack, mappings ...[9]int32) []byte {
	b := new(bytes.Buffer)

	b.WriteByte(0x34)

	protocol.WriteVarInt(b, 0)
	protocol.WriteSignedVarInt(b, int32(entityID))

	totalSlots := 45
	protocol.WriteVarInt(b, uint32(totalSlots))

	for i := 0; i < 36; i++ {
		item.WriteSlot(b, inv[i])
	}

	for i := 0; i < 9; i++ {
		item.WriteSlot(b, item.Stack{})
	}

	protocol.WriteVarInt(b, 9)

	var hotbar [9]int32
	if len(mappings) > 0 {
		hotbar = mappings[0]
	} else {
		for i := int32(0); i < 9; i++ {
			hotbar[i] = i
		}
	}
	for i := int32(0); i < 9; i++ {

		mapped := hotbar[i]
		if mapped < 0 || mapped >= 36 {
			protocol.WriteSignedVarInt(b, -1)
		} else {
			protocol.WriteSignedVarInt(b, mapped+9)
		}
	}

	return b.Bytes()
}

func ContainerSetContentWindow(entityID int64, windowID uint32, slots []item.Stack) []byte {
	b := new(bytes.Buffer)
	b.WriteByte(0x34)
	protocol.WriteVarInt(b, windowID)
	protocol.WriteSignedVarInt(b, int32(entityID))
	protocol.WriteVarInt(b, uint32(len(slots)))
	for _, stack := range slots {
		item.WriteSlot(b, stack)
	}
	protocol.WriteVarInt(b, 0)
	return b.Bytes()
}

func LevelSoundEvent(soundID byte, x, y, z float32, extraData int32, pitch int32) []byte {
	b := new(bytes.Buffer)

	b.WriteByte(0x19)
	b.WriteByte(soundID)

	protocol.WriteLFloat(b, x)
	protocol.WriteLFloat(b, y)
	protocol.WriteLFloat(b, z)

	protocol.WriteSignedVarInt(b, extraData)
	protocol.WriteSignedVarInt(b, pitch)

	b.WriteByte(0)
	b.WriteByte(0)

	return b.Bytes()
}

func UpdateBlock(x, y, z int32, blockID int32, meta int32) []byte {
	b := new(bytes.Buffer)

	b.WriteByte(PacketUpdateBlock)

	protocol.WriteSignedVarInt(b, x)
	protocol.WriteVarInt(b, uint32(y))
	protocol.WriteSignedVarInt(b, z)

	protocol.WriteVarInt(b, uint32(blockID))
	protocol.WriteVarInt(b, uint32((0x0b<<4)|(meta&0x0f)))

	return b.Bytes()
}

func LevelEvent(eventID int32, x, y, z float32, data int32) []byte {
	b := new(bytes.Buffer)

	b.WriteByte(0x1a)

	protocol.WriteSignedVarInt(b, eventID)

	protocol.WriteLFloat(b, x)
	protocol.WriteLFloat(b, y)
	protocol.WriteLFloat(b, z)

	protocol.WriteSignedVarInt(b, data)

	return b.Bytes()
}

func SetTime(t int32) []byte {
	b := new(bytes.Buffer)

	b.WriteByte(0x0a)
	protocol.WriteSignedVarInt(b, t)

	return b.Bytes()
}

func playerUUID(entityID int64) []byte {
	uuid := make([]byte, 16)

	binary.BigEndian.PutUint64(uuid[0:8], 0x436f6e74726f4361)
	binary.BigEndian.PutUint64(uuid[8:16], uint64(entityID))

	return uuid
}

func defaultSkin() []byte {
	skin := make([]byte, 64*32*4)

	for i := 0; i < len(skin); i += 4 {
		skin[i+0] = 0x8d
		skin[i+1] = 0x6e
		skin[i+2] = 0x4f
		skin[i+3] = 0xff
	}

	return skin
}

type StartGameInfo struct {
	EntityID   int64
	GameMode   int32
	X, Y, Z    float32
	Yaw, Pitch float32

	WorldGameMode int32
	Difficulty    int32
	Seed          int32
	Dimension     int32
	Generator     int32
	LevelName     string
}

func StartGame(info StartGameInfo) []byte {
	b := new(bytes.Buffer)

	b.WriteByte(0x0b)

	protocol.WriteSignedVarInt(b, int32(info.EntityID))
	protocol.WriteSignedVarInt(b, int32(info.EntityID))

	protocol.WriteSignedVarInt(b, info.GameMode)

	protocol.WriteLFloat(b, info.X)
	protocol.WriteLFloat(b, info.Y+EyeHeight)
	protocol.WriteLFloat(b, info.Z)

	protocol.WriteLFloat(b, info.Pitch)
	protocol.WriteLFloat(b, info.Yaw)

	protocol.WriteSignedVarInt(b, info.Seed)
	protocol.WriteSignedVarInt(b, info.Dimension)
	protocol.WriteSignedVarInt(b, info.Generator)

	protocol.WriteSignedVarInt(b, info.WorldGameMode)
	protocol.WriteSignedVarInt(b, info.Difficulty)

	protocol.WriteSignedVarInt(b, int32(info.X))
	protocol.WriteVarInt(b, uint32(info.Y))
	protocol.WriteSignedVarInt(b, int32(info.Z))

	b.WriteByte(1)

	protocol.WriteSignedVarInt(b, -1)

	b.WriteByte(0)

	protocol.WriteLFloat(b, 0)
	protocol.WriteLFloat(b, 0)

	b.WriteByte(1)
	b.WriteByte(0)

	protocol.WriteVarInt(b, 0)

	protocol.WriteString(b, "")
	protocol.WriteString(b, info.LevelName)
	protocol.WriteString(b, "")

	return b.Bytes()
}

func normalizedPlayerUUID(entityID int64, uuid []byte) []byte {
	var canonical []byte
	if len(uuid) == 16 {
		canonical = uuid
	} else {
		canonical = playerUUID(entityID)
	}

	wire := make([]byte, 16)
	binary.LittleEndian.PutUint64(wire[0:8], binary.BigEndian.Uint64(canonical[0:8]))
	binary.LittleEndian.PutUint64(wire[8:16], binary.BigEndian.Uint64(canonical[8:16]))
	return wire
}

type PlayerListEntry struct {
	EntityID int64
	UUID     []byte
	Name     string
	SkinID   string
	Skin     []byte
}

func PlayerListAdd(entityID int64, uuid []byte, name, skinID string, skin []byte) []byte {
	return PlayerListAddBatch([]PlayerListEntry{{
		EntityID: entityID,
		UUID:     uuid,
		Name:     name,
		SkinID:   skinID,
		Skin:     skin,
	}})
}

func PlayerListAddBatch(entries []PlayerListEntry) []byte {
	b := new(bytes.Buffer)

	b.WriteByte(0x3f)
	b.WriteByte(0)

	protocol.WriteVarInt(b, uint32(len(entries)))

	for _, e := range entries {
		b.Write(normalizedPlayerUUID(e.EntityID, e.UUID))
		protocol.WriteSignedVarInt(b, int32(e.EntityID))
		protocol.WriteString(b, e.Name)

		skinID := e.SkinID
		if skinID == "" {
			skinID = "Standard_Custom"
		}
		skin := e.Skin
		if len(skin) != 64*32*4 && len(skin) != 64*64*4 {
			skin = defaultSkin()
		}
		protocol.WriteString(b, skinID)
		protocol.WriteByteArray(b, skin)
	}

	return b.Bytes()
}

func PlayerListRemove(entityID int64, uuid []byte) []byte {
	b := new(bytes.Buffer)

	b.WriteByte(0x3f)
	b.WriteByte(1)

	protocol.WriteVarInt(b, 1)

	b.Write(normalizedPlayerUUID(entityID, uuid))

	return b.Bytes()
}

func AddPlayer(entityID int64, uuid []byte, name string, x, y, z, yaw, pitch float32) []byte {
	b := new(bytes.Buffer)

	b.WriteByte(0x0c)

	b.Write(normalizedPlayerUUID(entityID, uuid))

	protocol.WriteString(b, name)

	protocol.WriteSignedVarInt(b, int32(entityID))
	protocol.WriteSignedVarInt(b, int32(entityID))

	protocol.WriteLFloat(b, x)
	protocol.WriteLFloat(b, y)
	protocol.WriteLFloat(b, z)

	protocol.WriteLFloat(b, 0)
	protocol.WriteLFloat(b, 0)
	protocol.WriteLFloat(b, 0)

	protocol.WriteLFloat(b, pitch)
	protocol.WriteLFloat(b, yaw)
	protocol.WriteLFloat(b, yaw)

	item.WriteSlot(b, item.Stack{})

	writePlayerSpawnMetadata(b, name)

	return b.Bytes()
}

const (
	MovePlayerModeNormal   byte = 0
	MovePlayerModeReset    byte = 1
	MovePlayerModeTeleport byte = 2
	MovePlayerModePitch    byte = 3
)

func MovePlayer(entityID int64, x, y, z, yaw, pitch float32) []byte {
	return MovePlayerWithState(entityID, x, y, z, yaw, pitch, MovePlayerModeNormal, true)
}

func MovePlayerWithState(entityID int64, x, y, z, yaw, pitch float32, mode byte, onGround bool) []byte {
	b := new(bytes.Buffer)

	b.WriteByte(0x13)
	protocol.WriteSignedVarInt(b, int32(entityID))
	protocol.WriteLFloat(b, x)
	protocol.WriteLFloat(b, y+EyeHeight)
	protocol.WriteLFloat(b, z)
	protocol.WriteLFloat(b, pitch)
	protocol.WriteLFloat(b, yaw)
	protocol.WriteLFloat(b, yaw)
	b.WriteByte(mode)
	if onGround {
		b.WriteByte(1)
	} else {
		b.WriteByte(0)
	}
	protocol.WriteSignedVarInt(b, 0)
	if mode == MovePlayerModeTeleport {
		_ = binary.Write(b, binary.LittleEndian, int32(0))
		_ = binary.Write(b, binary.LittleEndian, int32(0))
	}
	return b.Bytes()
}

var (
	batchCompressionLevel int32 = zlib.DefaultCompression
	batchThreshold        int32 = 256
	batchZlibPools        [10]sync.Pool
)

func init() {
	for lvl := 0; lvl <= 9; lvl++ {
		level := lvl
		batchZlibPools[level] = sync.Pool{
			New: func() interface{} {
				w, _ := zlib.NewWriterLevel(io.Discard, level)
				return w
			},
		}
	}
}

func SetCompressionLevel(level int) {
	if level < 1 {
		level = 1
	}
	if level > 9 {
		level = 9
	}
	atomic.StoreInt32(&batchCompressionLevel, int32(level))
}

func SetBatchThreshold(bytes int) {
	if bytes < 0 {
		bytes = 0
	}
	atomic.StoreInt32(&batchThreshold, int32(bytes))
}

func Batch(packets [][]byte) []byte {
	b := new(bytes.Buffer)

	for _, pk := range packets {
		if len(pk) == 0 {
			continue
		}

		protocol.WriteVarInt(b, uint32(len(pk)))
		b.Write(pk)
	}

	var zBuf bytes.Buffer

	lvl := int(atomic.LoadInt32(&batchCompressionLevel))
	if lvl < 1 || lvl > 9 {
		lvl = 6
	}
	if thresh := int(atomic.LoadInt32(&batchThreshold)); thresh > 0 && b.Len() < thresh {
		lvl = 0
	}
	z := batchZlibPools[lvl].Get().(*zlib.Writer)
	z.Reset(&zBuf)
	_, _ = z.Write(b.Bytes())
	_ = z.Close()
	batchZlibPools[lvl].Put(z)

	out := make([]byte, 0, zBuf.Len()+1)
	out = append(out, 0xfe)
	out = append(out, zBuf.Bytes()...)

	return out
}

func MobEquipment(entityID int64, stack item.Stack, slot, selected byte) []byte {
	return MobEquipmentWindow(entityID, stack, slot, selected, 0)
}

func MobEquipmentWindow(entityID int64, stack item.Stack, slot, selected, windowID byte) []byte {
	b := new(bytes.Buffer)
	b.WriteByte(0x1f)
	protocol.WriteSignedVarInt(b, int32(entityID))
	item.WriteSlot(b, stack)
	b.WriteByte(slot)
	b.WriteByte(selected)
	b.WriteByte(windowID)
	return b.Bytes()
}

const (
	entryShapeless = 0
	entryShaped    = 1
)

func recipeUUID(b *bytes.Buffer, index int32) {
	_ = binary.Write(b, binary.LittleEndian, index)
	_ = binary.Write(b, binary.LittleEndian, int32(0))
	_ = binary.Write(b, binary.LittleEndian, int32(0))
	_ = binary.Write(b, binary.LittleEndian, int32(0))
}

func ReadRecipeIndex(buf *bytes.Buffer) int32 {
	if buf.Len() < 16 {
		return -1
	}

	var index int32
	_ = binary.Read(buf, binary.LittleEndian, &index)

	buf.Next(12)

	return index
}

func CraftingData(recipes []item.Recipe) []byte {
	b := new(bytes.Buffer)

	b.WriteByte(0x35)

	protocol.WriteVarInt(b, uint32(len(recipes)))

	for i, r := range recipes {
		entry := new(bytes.Buffer)

		if r.Shaped() {
			protocol.WriteSignedVarInt(entry, r.Width)
			protocol.WriteSignedVarInt(entry, r.Height)

			for _, ing := range r.Ingredients {
				item.WriteSlot(entry, ing)
			}

			protocol.WriteVarInt(entry, 1)
			item.WriteSlot(entry, r.Result)

			recipeUUID(entry, int32(i))

			protocol.WriteSignedVarInt(b, entryShaped)
		} else {
			protocol.WriteVarInt(entry, uint32(len(r.Ingredients)))

			for _, ing := range r.Ingredients {
				item.WriteSlot(entry, ing)
			}

			protocol.WriteVarInt(entry, 1)
			item.WriteSlot(entry, r.Result)

			recipeUUID(entry, int32(i))

			protocol.WriteSignedVarInt(b, entryShapeless)
		}

		b.Write(entry.Bytes())
	}

	b.WriteByte(1)

	return b.Bytes()
}

const (
	ContainerTypeChest        = 0
	ContainerTypeWorkbench    = 1
	ContainerTypeFurnace      = 2
	ContainerTypeEnchantment  = 3
	ContainerTypeBrewingStand = 4
	ContainerTypeAnvil        = 5
	ContainerTypeDispenser    = 6
	ContainerTypeDropper      = 7
	ContainerTypeHopper       = 8
	ContainerTypeCauldron     = 9
)

func ContainerOpen(windowID byte, containerType byte, x, y, z int32) []byte {
	b := new(bytes.Buffer)

	b.WriteByte(0x30)

	b.WriteByte(windowID)
	b.WriteByte(containerType)

	protocol.WriteSignedVarInt(b, x)
	protocol.WriteVarInt(b, uint32(y))
	protocol.WriteSignedVarInt(b, z)

	protocol.WriteSignedVarInt(b, -1)

	return b.Bytes()
}

func ContainerClose(windowID byte) []byte {
	b := new(bytes.Buffer)

	b.WriteByte(0x31)
	b.WriteByte(windowID)

	return b.Bytes()
}

func ContainerContent(windowID byte, entityID int64, slots []item.Stack) []byte {
	b := new(bytes.Buffer)

	b.WriteByte(0x34)

	protocol.WriteVarInt(b, uint32(windowID))
	protocol.WriteSignedVarInt(b, int32(entityID))

	protocol.WriteVarInt(b, uint32(len(slots)))

	for _, s := range slots {
		item.WriteSlot(b, s)
	}

	protocol.WriteVarInt(b, 0)

	return b.Bytes()
}

const (
	SoundChestOpen   = 60
	SoundChestClosed = 61
)

func BlockEvent(x, y, z int32, case1, case2 int32) []byte {
	b := new(bytes.Buffer)

	b.WriteByte(0x1b)

	protocol.WriteSignedVarInt(b, x)
	protocol.WriteVarInt(b, uint32(y))
	protocol.WriteSignedVarInt(b, z)

	protocol.WriteSignedVarInt(b, case1)
	protocol.WriteSignedVarInt(b, case2)

	return b.Bytes()
}

const EntityFallingBlock = 66

const DataVariant = 2

func AddEntity(entityID int32, entityType uint32, x, y, z, vx, vy, vz, yaw, pitch float32) []byte {
	b := new(bytes.Buffer)
	b.WriteByte(0x0d)
	protocol.WriteSignedVarInt(b, entityID)
	protocol.WriteSignedVarInt(b, entityID)
	protocol.WriteVarInt(b, entityType)
	protocol.WriteLFloat(b, x)
	protocol.WriteLFloat(b, y)
	protocol.WriteLFloat(b, z)
	protocol.WriteLFloat(b, vx)
	protocol.WriteLFloat(b, vy)
	protocol.WriteLFloat(b, vz)
	protocol.WriteLFloat(b, pitch)
	protocol.WriteLFloat(b, yaw)
	protocol.WriteVarInt(b, 0)
	protocol.WriteVarInt(b, 0)
	protocol.WriteVarInt(b, 0)
	return b.Bytes()
}

func AddPrimedTNT(entityID int32, x, y, z, vx, vy, vz float32, fuse int32) []byte {
	b := new(bytes.Buffer)
	b.WriteByte(0x0d)
	protocol.WriteSignedVarInt(b, entityID)
	protocol.WriteSignedVarInt(b, entityID)
	protocol.WriteVarInt(b, 65)
	protocol.WriteLFloat(b, x)
	protocol.WriteLFloat(b, y)
	protocol.WriteLFloat(b, z)
	protocol.WriteLFloat(b, vx)
	protocol.WriteLFloat(b, vy)
	protocol.WriteLFloat(b, vz)
	protocol.WriteLFloat(b, 0)
	protocol.WriteLFloat(b, 0)
	protocol.WriteVarInt(b, 0)
	protocol.WriteVarInt(b, 2)
	protocol.WriteVarInt(b, DataFlags)
	protocol.WriteVarInt(b, DataTypeLong)
	protocol.WriteSignedVarLong(b, int64(1)<<DataFlagIgnited)
	protocol.WriteVarInt(b, DataFuseLength)
	protocol.WriteVarInt(b, DataTypeInt)
	protocol.WriteSignedVarInt(b, fuse)
	protocol.WriteVarInt(b, 0)
	return b.Bytes()
}

func SetTNTFuse(entityID int32, fuse int32) []byte {
	b := new(bytes.Buffer)
	b.WriteByte(0x27)
	protocol.WriteSignedVarInt(b, entityID)
	protocol.WriteVarInt(b, 2)
	protocol.WriteVarInt(b, DataFlags)
	protocol.WriteVarInt(b, DataTypeLong)
	protocol.WriteSignedVarLong(b, int64(1)<<DataFlagIgnited)
	protocol.WriteVarInt(b, DataFuseLength)
	protocol.WriteVarInt(b, DataTypeInt)
	protocol.WriteSignedVarInt(b, fuse)
	return b.Bytes()
}

func AddSplashPotion(entityID int32, x, y, z, vx, vy, vz, yaw, pitch float32, potionMeta int32) []byte {
	b := new(bytes.Buffer)
	b.WriteByte(0x0d)
	protocol.WriteSignedVarInt(b, entityID)
	protocol.WriteSignedVarInt(b, entityID)
	protocol.WriteVarInt(b, 86)
	protocol.WriteLFloat(b, x)
	protocol.WriteLFloat(b, y)
	protocol.WriteLFloat(b, z)
	protocol.WriteLFloat(b, vx)
	protocol.WriteLFloat(b, vy)
	protocol.WriteLFloat(b, vz)
	protocol.WriteLFloat(b, pitch)
	protocol.WriteLFloat(b, yaw)
	protocol.WriteVarInt(b, 0)
	protocol.WriteVarInt(b, 1)
	protocol.WriteVarInt(b, DataPotionAuxValue)
	protocol.WriteVarInt(b, DataTypeShort)
	protocol.WriteLShort(b, uint16(potionMeta))
	protocol.WriteVarInt(b, 0)
	return b.Bytes()
}

func SetEntityMotion(entityID int64, x, y, z float32) []byte {
	b := new(bytes.Buffer)
	b.WriteByte(0x28)
	protocol.WriteSignedVarInt(b, int32(entityID))
	protocol.WriteLFloat(b, x)
	protocol.WriteLFloat(b, y)
	protocol.WriteLFloat(b, z)
	return b.Bytes()
}

func Animate(entityID int64, action uint32) []byte {
	b := new(bytes.Buffer)
	b.WriteByte(0x2c)

	protocol.WriteSignedVarInt(b, int32(action))
	protocol.WriteSignedVarInt(b, int32(entityID))
	return b.Bytes()
}

func MobArmorEquipment(entityID int64, armor [4]item.Stack) []byte {
	b := new(bytes.Buffer)
	b.WriteByte(0x20)
	protocol.WriteSignedVarInt(b, int32(entityID))
	for _, stack := range armor {
		item.WriteSlot(b, stack)
	}
	return b.Bytes()
}

func ContainerArmorContent(entityID int64, armor [4]item.Stack) []byte {
	b := new(bytes.Buffer)
	b.WriteByte(0x34)
	protocol.WriteVarInt(b, 0x78)
	protocol.WriteSignedVarInt(b, int32(entityID))
	protocol.WriteVarInt(b, 4)
	for _, stack := range armor {
		item.WriteSlot(b, stack)
	}
	protocol.WriteVarInt(b, 0)
	return b.Bytes()
}

func ContainerArmorSlot(slot int32, stack item.Stack) []byte {
	b := new(bytes.Buffer)
	b.WriteByte(0x32)
	b.WriteByte(0x78)
	protocol.WriteSignedVarInt(b, slot)
	protocol.WriteSignedVarInt(b, 0)
	item.WriteSlot(b, stack)
	b.WriteByte(0)
	return b.Bytes()
}

func AddFallingBlock(entityID int32, blockID, meta int32, x, y, z, velY float32) []byte {
	b := new(bytes.Buffer)

	b.WriteByte(0x0d)

	protocol.WriteSignedVarInt(b, entityID)
	protocol.WriteSignedVarInt(b, entityID)

	protocol.WriteVarInt(b, EntityFallingBlock)

	protocol.WriteLFloat(b, x)
	protocol.WriteLFloat(b, y)
	protocol.WriteLFloat(b, z)

	protocol.WriteLFloat(b, 0)
	protocol.WriteLFloat(b, velY)
	protocol.WriteLFloat(b, 0)

	protocol.WriteLFloat(b, 0)
	protocol.WriteLFloat(b, 0)

	protocol.WriteVarInt(b, 0)

	protocol.WriteVarInt(b, 1)

	protocol.WriteVarInt(b, DataVariant)
	protocol.WriteVarInt(b, DataTypeInt)
	protocol.WriteSignedVarInt(b, blockID|(meta<<8))

	protocol.WriteVarInt(b, 0)

	return b.Bytes()
}

func SetEntityAir(entityID int64, air int32, breathing bool) []byte {
	flags := PlayerFullFlags(false, false, false, false, false, false, false, breathing)
	return SetEntityAirWithFlags(entityID, air, flags)
}

func SetEntityAirWithFlags(entityID int64, air int32, flags int64) []byte {
	b := new(bytes.Buffer)

	b.WriteByte(0x27)
	protocol.WriteSignedVarInt(b, int32(entityID))

	protocol.WriteVarInt(b, 2)

	protocol.WriteVarInt(b, DataFlags)
	protocol.WriteVarInt(b, DataTypeLong)
	protocol.WriteSignedVarLong(b, flags)

	protocol.WriteVarInt(b, DataAir)
	protocol.WriteVarInt(b, DataTypeShort)
	protocol.WriteLShort(b, uint16(air))

	return b.Bytes()
}

func BlockEntityData(x, y, z int32, nbt []byte) []byte {
	b := new(bytes.Buffer)

	b.WriteByte(0x38)

	protocol.WriteSignedVarInt(b, x)
	protocol.WriteVarInt(b, uint32(y))
	protocol.WriteSignedVarInt(b, z)

	b.Write(nbt)

	return b.Bytes()
}

const (
	FurnacePropertyCook    = 0
	FurnacePropertyBurn    = 1
	FurnacePropertyMaxBurn = 2
)

func ContainerSetData(windowID byte, property, value int32) []byte {
	b := new(bytes.Buffer)

	b.WriteByte(0x33)

	b.WriteByte(windowID)

	protocol.WriteSignedVarInt(b, property)
	protocol.WriteSignedVarInt(b, value)

	return b.Bytes()
}

func UpdateHunger(entityID int64, food, saturation float32) []byte {
	b := new(bytes.Buffer)

	b.WriteByte(0x1e)
	protocol.WriteSignedVarInt(b, int32(entityID))

	protocol.WriteVarInt(b, 2)

	writeAttribute(b, 0, 20, food, 20, "minecraft:player.hunger")
	writeAttribute(b, 0, 20, saturation, 20, "minecraft:player.saturation")

	return b.Bytes()
}
