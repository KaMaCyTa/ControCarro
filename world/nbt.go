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
	"os"
	"strings"
)

const (
	tagEnd      = 0
	tagByte     = 1
	tagShort    = 2
	tagInt      = 3
	tagLong     = 4
	tagString   = 8
	tagList     = 9
	tagCompound = 10
)

func nbtVarInt(b *bytes.Buffer, v uint32) {
	for v >= 0x80 {
		b.WriteByte(byte(v&0x7f) | 0x80)
		v >>= 7
	}

	b.WriteByte(byte(v))
}

func nbtSignedVarInt(b *bytes.Buffer, v int32) {
	nbtVarInt(b, uint32((v<<1)^(v>>31)))
}

func nbtName(b *bytes.Buffer, name string) {
	nbtVarInt(b, uint32(len(name)))
	b.WriteString(name)
}

func nbtString(b *bytes.Buffer, name, value string) {
	b.WriteByte(tagString)
	nbtName(b, name)

	nbtVarInt(b, uint32(len(value)))
	b.WriteString(value)
}

func nbtByte(b *bytes.Buffer, name string, value byte) {
	b.WriteByte(tagByte)
	nbtName(b, name)

	b.WriteByte(value)
}

func nbtEmptyList(b *bytes.Buffer, name string, elemType byte) {
	b.WriteByte(tagList)
	nbtName(b, name)

	b.WriteByte(elemType)
	nbtSignedVarInt(b, 0)
}

func nbtShort(b *bytes.Buffer, name string, value int16) {
	b.WriteByte(tagShort)
	nbtName(b, name)

	_ = binary.Write(b, binary.LittleEndian, value)
}

func nbtInt(b *bytes.Buffer, name string, value int32) {
	b.WriteByte(tagInt)
	nbtName(b, name)

	nbtSignedVarInt(b, value)
}

func nbtEmptyItemList(b *bytes.Buffer) {
	b.WriteByte(tagList)
	nbtName(b, "Items")

	b.WriteByte(tagCompound)
	nbtSignedVarInt(b, 0)
}

var chestNBTVariant = chestNBTMode()

func chestNBTMode() string {
	if strings.EqualFold(os.Getenv("CC_CHEST_NBT"), "minimal") {
		return "minimal"
	}
	return "full"
}

func chestTileNBT(x, y, z, pairX, pairZ int32, paired, lead bool) []byte {
	b := new(bytes.Buffer)
	b.WriteByte(tagCompound)
	nbtName(b, "")
	if chestNBTVariant == "full" {
		nbtByte(b, "Findable", 0)
		nbtByte(b, "isMovable", 1)
	}
	nbtString(b, "id", "Chest")
	nbtInt(b, "x", x)
	nbtInt(b, "y", y)
	nbtInt(b, "z", z)
	if chestNBTVariant == "full" {
		nbtEmptyItemList(b)
	}
	if paired {
		if chestNBTVariant == "full" {
			if lead {
				nbtByte(b, "pairlead", 1)
			} else {
				nbtByte(b, "pairlead", 0)
			}
		}
		nbtInt(b, "pairx", pairX)
		nbtInt(b, "pairz", pairZ)
	}
	b.WriteByte(tagEnd)
	return b.Bytes()
}

func (w *World) ChestTileNBT(x, y, z int32) []byte {
	px, _, pz, paired := w.ChestPair(x, y, z)
	mx, my, mz := w.ChestPrimary(x, y, z)
	return chestTileNBT(x, y, z, px, pz, paired, mx == x && my == y && mz == z)
}

func ChestTileNBT(x, y, z int32) []byte {
	return Default.ChestTileNBT(x, y, z)
}

func ChestNBTVariant() string { return chestNBTVariant }

func furnaceTileNBT(x, y, z int32, burnTime, cookTime int32) []byte {
	b := new(bytes.Buffer)

	b.WriteByte(tagCompound)
	nbtName(b, "")

	nbtByte(b, "isMovable", 1)

	nbtString(b, "id", "Furnace")

	nbtInt(b, "x", x)
	nbtInt(b, "y", y)
	nbtInt(b, "z", z)

	nbtShort(b, "BurnTime", int16(burnTime))
	nbtShort(b, "CookTime", int16(cookTime))

	nbtEmptyList(b, "Items", tagCompound)

	b.WriteByte(tagEnd)

	return b.Bytes()
}

func (w *World) FurnaceTileNBT(x, y, z int32) []byte {
	s := w.FurnaceStateAt(x, y, z)

	return furnaceTileNBT(x, y, z, s.BurnTime, s.CookTime)
}

func FurnaceTileNBT(x, y, z int32) []byte {
	return Default.FurnaceTileNBT(x, y, z)
}

func bedTileNBT(x, y, z int32, colour int32) []byte {
	b := new(bytes.Buffer)

	b.WriteByte(tagCompound)
	nbtName(b, "")

	nbtByte(b, "isMovable", 1)

	nbtString(b, "id", "Bed")

	nbtInt(b, "x", x)
	nbtInt(b, "y", y)
	nbtInt(b, "z", z)

	nbtByte(b, "color", byte(colour&0x0f))

	b.WriteByte(tagEnd)

	return b.Bytes()
}

func BedTileNBT(x, y, z int32, colour int32) []byte {
	return bedTileNBT(x, y, z, colour)
}

func signTileNBT(x, y, z int32, lines SignText) []byte {
	b := new(bytes.Buffer)
	b.WriteByte(tagCompound)
	nbtName(b, "")
	nbtString(b, "id", "Sign")
	for i, line := range lines {
		nbtString(b, "Text"+string(rune('1'+i)), line)
	}
	nbtInt(b, "x", x)
	nbtInt(b, "y", y)
	nbtInt(b, "z", z)
	b.WriteByte(tagEnd)
	return b.Bytes()
}

func (w *World) SignTileNBT(x, y, z int32) []byte {
	return signTileNBT(x, y, z, w.SignTextAt(x, y, z))
}

func SignTileNBT(x, y, z int32) []byte {
	return Default.SignTileNBT(x, y, z)
}

func cauldronTileNBT(x, y, z int32, st CauldronState) []byte {
	b := new(bytes.Buffer)
	b.WriteByte(tagCompound)
	nbtName(b, "")
	nbtString(b, "id", "Cauldron")
	nbtInt(b, "x", x)
	nbtInt(b, "y", y)
	nbtInt(b, "z", z)
	nbtByte(b, "isMovable", 1)
	nbtEmptyItemList(b)
	nbtShort(b, "PotionId", st.PotionID)
	nbtShort(b, "PotionType", st.PotionType)
	if st.HasColor {
		nbtInt(b, "CustomColor", st.CustomColor)
	}
	b.WriteByte(tagEnd)
	return b.Bytes()
}

func (w *World) CauldronTileNBT(x, y, z int32) []byte {
	return cauldronTileNBT(x, y, z, w.CauldronStateAt(x, y, z))
}

func CauldronTileNBT(x, y, z int32) []byte {
	return Default.CauldronTileNBT(x, y, z)
}

func spawnerTileNBT(x, y, z int32, st SpawnerState) []byte {
	b := new(bytes.Buffer)
	b.WriteByte(tagCompound)
	nbtName(b, "")
	nbtString(b, "id", "MobSpawner")
	nbtInt(b, "x", x)
	nbtInt(b, "y", y)
	nbtInt(b, "z", z)
	nbtByte(b, "isMovable", 1)
	nbtInt(b, "EntityId", st.EntityID)
	if st.EntityID <= 0 {
		nbtShort(b, "Delay", 0)
		nbtShort(b, "SpawnCount", 0)
		nbtShort(b, "RequiredPlayerRange", 0)
	} else {
		nbtShort(b, "Delay", st.Delay)
		nbtShort(b, "MinSpawnDelay", st.MinSpawnDelay)
		nbtShort(b, "MaxSpawnDelay", st.MaxSpawnDelay)
		nbtShort(b, "SpawnCount", st.SpawnCount)
		nbtShort(b, "MaxNearbyEntities", st.MaxNearbyEntities)
		nbtShort(b, "RequiredPlayerRange", st.RequiredPlayerRange)
		nbtShort(b, "SpawnRange", st.SpawnRange)
	}
	b.WriteByte(tagEnd)
	return b.Bytes()
}

func (w *World) SpawnerTileNBT(x, y, z int32) []byte {
	return spawnerTileNBT(x, y, z, w.SpawnerStateAt(x, y, z))
}

func SpawnerTileNBT(x, y, z int32) []byte {
	return Default.SpawnerTileNBT(x, y, z)
}
