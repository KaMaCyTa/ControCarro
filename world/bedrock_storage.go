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
	"sort"

	"ControCarro/item"
)

const (
	bedrockTagData2D         = byte(0x2d)
	bedrockTagData2DLegacy   = byte(0x2e)
	bedrockTagSubChunk       = byte(0x2f)
	bedrockTagLegacyTerrain  = byte(0x30)
	bedrockTagBlockEntity    = byte(0x31)
	bedrockTagEntity         = byte(0x32)
	bedrockTagPendingTick    = byte(0x33)
	bedrockTagBlockExtraData = byte(0x34)
	bedrockTagBiomeState     = byte(0x35)
	bedrockTagFinalizedState = byte(0x36)
	bedrockTagVersion        = byte('v')

	bedrockChunkVersion = byte(4)
)

type chunkDiskSnapshot struct {
	X, Z      int32
	Blocks    []byte
	Meta      []byte
	Biomes    [256]byte
	Lifecycle ChunkLifecycle
	Revision  uint64
}

func bedrockChunkPrefix(cx, cz int32) []byte {
	b := make([]byte, 8)
	binary.LittleEndian.PutUint32(b[0:4], uint32(cx))
	binary.LittleEndian.PutUint32(b[4:8], uint32(cz))
	return b
}

func bedrockChunkKey(cx, cz int32, tag byte, suffix ...byte) []byte {
	b := bedrockChunkPrefix(cx, cz)
	b = append(b, tag)
	b = append(b, suffix...)
	return b
}

func decodeBedrockChunkKey(k []byte) (cx, cz int32, tag byte, suffix []byte, ok bool) {
	if len(k) < 9 {
		return 0, 0, 0, nil, false
	}
	tag = k[8]
	switch tag {
	case bedrockTagData2D, bedrockTagData2DLegacy, bedrockTagSubChunk,
		bedrockTagLegacyTerrain, bedrockTagBlockEntity, bedrockTagEntity,
		bedrockTagPendingTick, bedrockTagBlockExtraData, bedrockTagBiomeState,
		bedrockTagFinalizedState, bedrockTagVersion:
	default:
		return 0, 0, 0, nil, false
	}
	cx = int32(binary.LittleEndian.Uint32(k[0:4]))
	cz = int32(binary.LittleEndian.Uint32(k[4:8]))
	return cx, cz, tag, k[9:], true
}

func snapshotChunk(c *Chunk, state ChunkLifecycle) chunkDiskSnapshot {
	c.mu.Lock()
	defer c.mu.Unlock()
	s := chunkDiskSnapshot{
		X: c.X, Z: c.Z,
		Blocks:    append([]byte(nil), c.blocks...),
		Meta:      append([]byte(nil), c.meta...),
		Biomes:    c.biomes,
		Lifecycle: state,
		Revision:  c.revision,
	}
	if c.generated {
		s.Lifecycle.Generated = true
	}
	if c.populated {
		s.Lifecycle.Populated = true
	}
	if c.dirtyChunk {
		s.Lifecycle.Dirty = true
	}
	return s
}

func (s chunkDiskSnapshot) highestSubChunk() int {
	for sub := SubChunkCount - 1; sub >= 0; sub-- {
		start := sub * 4096
		for _, id := range s.Blocks[start : start+4096] {
			if id != BlockAir {
				return sub
			}
		}
	}
	return 0
}

func snapshotHeightMap(s chunkDiskSnapshot) [256]uint16 {
	var heights [256]uint16
	for z := 0; z < 16; z++ {
		for x := 0; x < 16; x++ {
			h := 0
			for y := Height - 1; y >= 0; y-- {
				idx := (y>>4)*4096 + ((x << 8) | (z << 4) | (y & 15))
				if s.Blocks[idx] != BlockAir {
					h = y + 1
					break
				}
			}
			heights[(z<<4)|x] = uint16(h)
		}
	}
	return heights
}

func encodeData2D(s chunkDiskSnapshot) []byte {
	heights := snapshotHeightMap(s)
	out := make([]byte, 512+256)
	for i, h := range heights {
		binary.LittleEndian.PutUint16(out[i*2:i*2+2], h)
	}
	copy(out[512:], s.Biomes[:])
	return out
}

func encodeSubChunk(s chunkDiskSnapshot, sub int) []byte {
	out := make([]byte, 1+4096+2048)
	out[0] = 0
	copy(out[1:1+4096], s.Blocks[sub*4096:(sub+1)*4096])
	copy(out[1+4096:], s.Meta[sub*2048:(sub+1)*2048])
	return out
}

func diskNBTNamedShort(b *bytes.Buffer, name string, v int16) error {
	b.WriteByte(diskTagShort)
	if err := diskNBTName(b, name); err != nil {
		return err
	}
	return binary.Write(b, binary.LittleEndian, v)
}

func diskNBTNamedListHeader(b *bytes.Buffer, name string, elemType byte, count int) error {
	b.WriteByte(diskTagList)
	if err := diskNBTName(b, name); err != nil {
		return err
	}
	b.WriteByte(elemType)
	return binary.Write(b, binary.LittleEndian, int32(count))
}

func writeDiskItemCompoundPayload(b *bytes.Buffer, slot int, s item.Stack) error {
	if err := diskNBTNamedByte(b, "Count", byte(s.Count)); err != nil {
		return err
	}
	if err := diskNBTNamedShort(b, "Damage", int16(s.Damage)); err != nil {
		return err
	}
	if err := diskNBTNamedByte(b, "Slot", byte(slot)); err != nil {
		return err
	}
	if err := diskNBTNamedShort(b, "id", int16(s.ID)); err != nil {
		return err
	}
	if len(s.Tag) > 0 {
		if err := diskNBTNamedByteArray(b, "CCNetTag", []byte(s.Tag)); err != nil {
			return err
		}
	}
	return b.WriteByte(diskTagEnd)
}

func diskNBTNamedByteArray(b *bytes.Buffer, name string, data []byte) error {
	b.WriteByte(diskTagByteArray)
	if err := diskNBTName(b, name); err != nil {
		return err
	}
	if err := binary.Write(b, binary.LittleEndian, int32(len(data))); err != nil {
		return err
	}
	_, err := b.Write(data)
	return err
}

func writeDiskItems(b *bytes.Buffer, stacks []item.Stack) error {
	count := 0
	for _, s := range stacks {
		if !s.Empty() {
			count++
		}
	}
	if err := diskNBTNamedListHeader(b, "Items", diskTagCompound, count); err != nil {
		return err
	}
	for slot, s := range stacks {
		if s.Empty() {
			continue
		}
		if err := writeDiskItemCompoundPayload(b, slot, s); err != nil {
			return err
		}
	}
	return nil
}

func beginDiskRootCompound(b *bytes.Buffer) error {
	b.WriteByte(diskTagCompound)
	return diskNBTName(b, "")
}

func (w *World) writeChestDiskNBT(b *bytes.Buffer, x, y, z int32, stacks []item.Stack) error {
	if err := beginDiskRootCompound(b); err != nil {
		return err
	}
	if err := writeDiskItems(b, stacks); err != nil {
		return err
	}
	if err := diskNBTNamedString(b, "id", "Chest"); err != nil {
		return err
	}
	if err := diskNBTNamedByte(b, "isMovable", 1); err != nil {
		return err
	}
	if err := diskNBTNamedInt(b, "x", x); err != nil {
		return err
	}
	if err := diskNBTNamedInt(b, "y", y); err != nil {
		return err
	}
	if err := diskNBTNamedInt(b, "z", z); err != nil {
		return err
	}
	px, _, pz, paired := w.ChestPair(x, y, z)
	if paired {
		mx, my, mz := w.ChestPrimary(x, y, z)
		lead := mx == x && my == y && mz == z
		if lead {
			_ = diskNBTNamedByte(b, "pairlead", 1)
		} else {
			_ = diskNBTNamedByte(b, "pairlead", 0)
		}
		if err := diskNBTNamedInt(b, "pairx", px); err != nil {
			return err
		}
		if err := diskNBTNamedInt(b, "pairz", pz); err != nil {
			return err
		}
	}
	return b.WriteByte(diskTagEnd)
}

func writeFurnaceDiskNBT(b *bytes.Buffer, x, y, z int32, stacks []item.Stack, st FurnaceState) error {
	if err := beginDiskRootCompound(b); err != nil {
		return err
	}
	if err := diskNBTNamedShort(b, "BurnTime", int16(st.BurnTime)); err != nil {
		return err
	}
	if err := diskNBTNamedShort(b, "CookTime", int16(st.CookTime)); err != nil {
		return err
	}
	if err := diskNBTNamedShort(b, "MaxTime", int16(st.MaxBurn)); err != nil {
		return err
	}
	if err := writeDiskItems(b, stacks); err != nil {
		return err
	}
	if err := diskNBTNamedString(b, "id", "Furnace"); err != nil {
		return err
	}
	if err := diskNBTNamedByte(b, "isMovable", 1); err != nil {
		return err
	}
	if err := diskNBTNamedInt(b, "x", x); err != nil {
		return err
	}
	if err := diskNBTNamedInt(b, "y", y); err != nil {
		return err
	}
	if err := diskNBTNamedInt(b, "z", z); err != nil {
		return err
	}
	return b.WriteByte(diskTagEnd)
}

func writeContainerDiskNBT(b *bytes.Buffer, x, y, z int32, state ContainerState) error {
	if err := beginDiskRootCompound(b); err != nil {
		return err
	}
	if err := writeDiskItems(b, state.Items); err != nil {
		return err
	}
	if err := diskNBTNamedString(b, "id", ContainerTileName(state.BlockID)); err != nil {
		return err
	}
	if err := diskNBTNamedByte(b, "isMovable", 1); err != nil {
		return err
	}
	if state.BlockID == BlockBrewingStand {
		if err := diskNBTNamedShort(b, "CookTime", int16(state.BrewTime)); err != nil {
			return err
		}
	}
	if state.BlockID == BlockHopper {
		if err := diskNBTNamedInt(b, "TransferCooldown", state.Cooldown); err != nil {
			return err
		}
	}
	for k, v := range map[string]int32{"x": x, "y": y, "z": z} {
		if err := diskNBTNamedInt(b, k, v); err != nil {
			return err
		}
	}
	return b.WriteByte(diskTagEnd)
}

func writeEnderChestDiskNBT(b *bytes.Buffer, x, y, z int32) error {
	if err := beginDiskRootCompound(b); err != nil {
		return err
	}
	if err := diskNBTNamedString(b, "id", "EnderChest"); err != nil {
		return err
	}
	for k, v := range map[string]int32{"x": x, "y": y, "z": z} {
		if err := diskNBTNamedInt(b, k, v); err != nil {
			return err
		}
	}
	return b.WriteByte(diskTagEnd)
}

func writeBedDiskNBT(b *bytes.Buffer, x, y, z, colour int32) error {
	if err := beginDiskRootCompound(b); err != nil {
		return err
	}
	if err := diskNBTNamedByte(b, "color", byte(colour&15)); err != nil {
		return err
	}
	if err := diskNBTNamedString(b, "id", "Bed"); err != nil {
		return err
	}
	if err := diskNBTNamedByte(b, "isMovable", 1); err != nil {
		return err
	}
	if err := diskNBTNamedInt(b, "x", x); err != nil {
		return err
	}
	if err := diskNBTNamedInt(b, "y", y); err != nil {
		return err
	}
	if err := diskNBTNamedInt(b, "z", z); err != nil {
		return err
	}
	return b.WriteByte(diskTagEnd)
}

func writeSignDiskNBT(b *bytes.Buffer, x, y, z int32, lines SignText) error {
	if err := beginDiskRootCompound(b); err != nil {
		return err
	}
	if err := diskNBTNamedString(b, "id", "Sign"); err != nil {
		return err
	}
	for i, line := range lines {
		if err := diskNBTNamedString(b, fmt.Sprintf("Text%d", i+1), line); err != nil {
			return err
		}
	}
	if err := diskNBTNamedInt(b, "x", x); err != nil {
		return err
	}
	if err := diskNBTNamedInt(b, "y", y); err != nil {
		return err
	}
	if err := diskNBTNamedInt(b, "z", z); err != nil {
		return err
	}
	return b.WriteByte(diskTagEnd)
}

func writeSpawnerDiskNBT(b *bytes.Buffer, x, y, z int32, st SpawnerState) error {
	if err := beginDiskRootCompound(b); err != nil {
		return err
	}
	if err := diskNBTNamedString(b, "id", "MobSpawner"); err != nil {
		return err
	}
	if err := diskNBTNamedByte(b, "isMovable", 1); err != nil {
		return err
	}
	if err := diskNBTNamedInt(b, "x", x); err != nil {
		return err
	}
	if err := diskNBTNamedInt(b, "y", y); err != nil {
		return err
	}
	if err := diskNBTNamedInt(b, "z", z); err != nil {
		return err
	}
	if err := diskNBTNamedInt(b, "EntityId", st.EntityID); err != nil {
		return err
	}
	if err := diskNBTNamedShort(b, "Delay", st.Delay); err != nil {
		return err
	}
	if err := diskNBTNamedShort(b, "MinSpawnDelay", st.MinSpawnDelay); err != nil {
		return err
	}
	if err := diskNBTNamedShort(b, "MaxSpawnDelay", st.MaxSpawnDelay); err != nil {
		return err
	}
	if err := diskNBTNamedShort(b, "SpawnCount", st.SpawnCount); err != nil {
		return err
	}
	if err := diskNBTNamedShort(b, "MaxNearbyEntities", st.MaxNearbyEntities); err != nil {
		return err
	}
	if err := diskNBTNamedShort(b, "RequiredPlayerRange", st.RequiredPlayerRange); err != nil {
		return err
	}
	if err := diskNBTNamedShort(b, "SpawnRange", st.SpawnRange); err != nil {
		return err
	}
	return b.WriteByte(diskTagEnd)
}

func (w *World) encodeBlockEntities(s chunkDiskSnapshot) ([]byte, error) {
	var b bytes.Buffer
	for y := 0; y < Height; y++ {
		for z := 0; z < 16; z++ {
			for x := 0; x < 16; x++ {
				idx := (y>>4)*4096 + ((x << 8) | (z << 4) | (y & 15))
				id := s.Blocks[idx]
				wx, wy, wz := s.X*16+int32(x), int32(y), s.Z*16+int32(z)
				switch id {
				case BlockChest, BlockTrappedChest:
					items := w.ChestContents(wx, wy, wz)
					if err := w.writeChestDiskNBT(&b, wx, wy, wz, items[:]); err != nil {
						return nil, err
					}
				case BlockHopper, BlockDispenser, BlockDropper, BlockBrewingStand:
					state, _ := w.ContainerSnapshot(wx, wy, wz)
					if state.BlockID != int32(id) {
						state = ContainerState{BlockID: int32(id), Items: make([]item.Stack, ContainerSlots(int32(id)))}
					}
					if err := writeContainerDiskNBT(&b, wx, wy, wz, state); err != nil {
						return nil, err
					}
				case BlockEnderChest:
					if err := writeEnderChestDiskNBT(&b, wx, wy, wz); err != nil {
						return nil, err
					}
				case BlockFurnace, BlockFurnaceLit:
					items := w.FurnaceContents(wx, wy, wz)
					if err := writeFurnaceDiskNBT(&b, wx, wy, wz, items[:], w.FurnaceStateAt(wx, wy, wz)); err != nil {
						return nil, err
					}
				case BlockBed:
					if err := writeBedDiskNBT(&b, wx, wy, wz, w.BedColour(wx, wy, wz)); err != nil {
						return nil, err
					}
				case 63, 68:
					if err := writeSignDiskNBT(&b, wx, wy, wz, w.SignTextAt(wx, wy, wz)); err != nil {
						return nil, err
					}
				case BlockMobSpawner:
					if err := writeSpawnerDiskNBT(&b, wx, wy, wz, w.SpawnerStateAt(wx, wy, wz)); err != nil {
						return nil, err
					}
				}
			}
		}
	}
	return b.Bytes(), nil
}

func (w *World) chunkSnapshotEntries(s chunkDiskSnapshot) ([]levelDBKV, error) {
	var finalized [4]byte
	if s.Lifecycle.Populated {
		binary.LittleEndian.PutUint32(finalized[:], 2)
	}
	entries := []levelDBKV{
		{Key: bedrockChunkKey(s.X, s.Z, bedrockTagVersion), Value: []byte{bedrockChunkVersion}},
		{Key: bedrockChunkKey(s.X, s.Z, bedrockTagData2D), Value: encodeData2D(s)},
		{Key: bedrockChunkKey(s.X, s.Z, bedrockTagFinalizedState), Value: finalized[:]},
	}
	for sub, high := 0, s.highestSubChunk(); sub <= high; sub++ {
		entries = append(entries, levelDBKV{Key: bedrockChunkKey(s.X, s.Z, bedrockTagSubChunk, byte(sub)), Value: encodeSubChunk(s, sub)})
	}
	tiles, err := w.encodeBlockEntities(s)
	if err != nil {
		return nil, err
	}
	if len(tiles) != 0 {
		entries = append(entries, levelDBKV{Key: bedrockChunkKey(s.X, s.Z, bedrockTagBlockEntity), Value: tiles})
	}
	return entries, nil
}

func decodeData2D(c *Chunk, v []byte) error {
	if len(v) < 512+256 {
		return fmt.Errorf("Data2D length=%d want>=768", len(v))
	}
	copy(c.biomes[:], v[512:768])
	return nil
}

func decodeData2DLegacy(c *Chunk, v []byte) error {
	if len(v) < 256+1024 {
		return fmt.Errorf("legacy Data2D length=%d want>=1280", len(v))
	}
	colors := v[256 : 256+1024]
	for i := 0; i < 256; i++ {

		c.biomes[i] = colors[i*4]
	}
	return nil
}

func decodeLegacyTerrain(c *Chunk, v []byte) error {
	const want = 32768 + 16384 + 16384 + 16384 + 256 + 1024
	if len(v) < want {
		return fmt.Errorf("legacy terrain length=%d want>=%d", len(v), want)
	}
	off := 0
	fullIDs := v[off : off+32768]
	off += 32768
	fullMeta := v[off : off+16384]
	off += 16384

	off += 16384 + 16384
	off += 256
	colors := v[off : off+1024]

	for sub := 0; sub < 8; sub++ {
		dstID := sub * 4096
		src := sub << 4
		for i := 0; i < 256; i++ {
			copy(c.blocks[dstID+i*16:dstID+(i+1)*16], fullIDs[src:src+16])
			src += 128
		}
		dstMeta := sub * 2048
		src = sub << 3
		for i := 0; i < 256; i++ {
			copy(c.meta[dstMeta+i*8:dstMeta+(i+1)*8], fullMeta[src:src+8])
			src += 64
		}
	}
	for i := 0; i < 256; i++ {
		c.biomes[i] = colors[i*4]
	}
	return nil
}

func loadChunkFromLevelDB(db *levelDBSnapshot, cx, cz int32, state ChunkLifecycle) (*Chunk, error) {
	version, ok, err := db.Get(bedrockChunkKey(cx, cz, bedrockTagVersion))
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, nil
	}
	if len(version) != 1 || (version[0] != bedrockChunkVersion && version[0] != 5) {
		return nil, fmt.Errorf("chunk %d:%d version %v unsupported", cx, cz, version)
	}
	c := &Chunk{X: cx, Z: cz, blocks: make([]byte, SubChunkCount*4096), meta: make([]byte, SubChunkCount*2048)}
	for i := range c.biomes {
		c.biomes[i] = BiomePlains
	}
	foundSubchunk := false
	for sub := 0; sub < SubChunkCount; sub++ {
		v, found, err := db.Get(bedrockChunkKey(cx, cz, bedrockTagSubChunk, byte(sub)))
		if err != nil {
			return nil, err
		}
		if !found {
			continue
		}
		foundSubchunk = true
		if len(v) < 1+4096+2048 || v[0] != 0 {
			return nil, fmt.Errorf("chunk %d:%d subchunk %d malformed: len=%d version=%d", cx, cz, sub, len(v), func() byte {
				if len(v) > 0 {
					return v[0]
				}
				return 255
			}())
		}
		copy(c.blocks[sub*4096:(sub+1)*4096], v[1:1+4096])
		copy(c.meta[sub*2048:(sub+1)*2048], v[1+4096:1+4096+2048])
	}
	if !foundSubchunk {
		if v, found, err := db.Get(bedrockChunkKey(cx, cz, bedrockTagLegacyTerrain)); err != nil {
			return nil, err
		} else if found {
			if err := decodeLegacyTerrain(c, v); err != nil {
				return nil, fmt.Errorf("chunk %d:%d: %w", cx, cz, err)
			}
		}
	}
	if v, found, err := db.Get(bedrockChunkKey(cx, cz, bedrockTagData2D)); err != nil {
		return nil, err
	} else if found {
		if err := decodeData2D(c, v); err != nil {
			return nil, err
		}
	} else if v, found, err := db.Get(bedrockChunkKey(cx, cz, bedrockTagData2DLegacy)); err != nil {
		return nil, err
	} else if found {
		if err := decodeData2DLegacy(c, v); err != nil {
			return nil, err
		}
	}
	c.generated = state.Generated || true
	c.populated = state.Populated
	c.dirtyChunk = state.Dirty
	c.recountLightSources()
	return c, nil
}

func tagInt32Any(v interface{}) (int32, bool) {
	switch n := v.(type) {
	case int8:
		return int32(n), true
	case int16:
		return int32(n), true
	case int32:
		return n, true
	case int64:
		return int32(n), true
	default:
		return 0, false
	}
}

func parseDiskNBTStream(data []byte) ([]map[string]interface{}, error) {
	r := bytes.NewReader(data)
	var out []map[string]interface{}
	for r.Len() > 0 {
		typ, err := r.ReadByte()
		if err != nil {
			return nil, err
		}
		if typ == diskTagEnd {
			continue
		}
		if typ != diskTagCompound {
			return nil, fmt.Errorf("block entity root tag=%d", typ)
		}
		if _, err := readDiskNBTString(r); err != nil {
			return nil, err
		}
		v, err := readDiskNBTPayload(r, diskTagCompound)
		if err != nil {
			return nil, err
		}
		m, ok := v.(map[string]interface{})
		if !ok {
			return nil, fmt.Errorf("block entity is not compound")
		}
		out = append(out, m)
	}
	return out, nil
}

type rawBlockEntityRecord struct {
	Raw     []byte
	ID      string
	X, Y, Z int32
	HasPos  bool
}

func parseRawBlockEntityRecords(data []byte) ([]rawBlockEntityRecord, error) {
	r := bytes.NewReader(data)
	var out []rawBlockEntityRecord
	for r.Len() > 0 {
		start := len(data) - r.Len()
		typ, err := r.ReadByte()
		if err != nil {
			return nil, err
		}
		if typ == diskTagEnd {
			continue
		}
		if typ != diskTagCompound {
			return nil, fmt.Errorf("block entity root tag=%d", typ)
		}
		if _, err := readDiskNBTString(r); err != nil {
			return nil, err
		}
		v, err := readDiskNBTPayload(r, diskTagCompound)
		if err != nil {
			return nil, err
		}
		end := len(data) - r.Len()
		m, ok := v.(map[string]interface{})
		if !ok {
			return nil, fmt.Errorf("block entity is not compound")
		}
		rec := rawBlockEntityRecord{Raw: append([]byte(nil), data[start:end]...)}
		rec.ID, _ = m["id"].(string)
		x, okx := tagInt32Any(m["x"])
		y, oky := tagInt32Any(m["y"])
		z, okz := tagInt32Any(m["z"])
		if okx && oky && okz {
			rec.X, rec.Y, rec.Z, rec.HasPos = x, y, z, true
		}
		out = append(out, rec)
	}
	return out, nil
}

func supportedBlockEntityID(id string) bool {
	switch id {
	case "Chest", "Furnace", "Bed", "Sign", "Hopper", "Dispenser", "Dropper", "BrewingStand", "EnderChest", "MobSpawner":
		return true
	default:
		return false
	}
}

type rawNamedNBTTag struct {
	Name string
	Raw  []byte
}

func splitRootCompoundRaw(data []byte) ([]byte, []rawNamedNBTTag, error) {
	r := bytes.NewReader(data)
	typ, err := r.ReadByte()
	if err != nil || typ != diskTagCompound {
		return nil, nil, fmt.Errorf("root tag=%d err=%v", typ, err)
	}
	if _, err := readDiskNBTString(r); err != nil {
		return nil, nil, err
	}
	headerEnd := len(data) - r.Len()
	header := append([]byte(nil), data[:headerEnd]...)
	var tags []rawNamedNBTTag
	for r.Len() > 0 {
		start := len(data) - r.Len()
		t, err := r.ReadByte()
		if err != nil {
			return nil, nil, err
		}
		if t == diskTagEnd {
			break
		}
		name, err := readDiskNBTString(r)
		if err != nil {
			return nil, nil, err
		}
		if _, err := readDiskNBTPayload(r, t); err != nil {
			return nil, nil, err
		}
		stop := len(data) - r.Len()
		tags = append(tags, rawNamedNBTTag{Name: name, Raw: append([]byte(nil), data[start:stop]...)})
	}
	return header, tags, nil
}

func patchRootCompoundRaw(base, replacement []byte, owned, remove map[string]bool) ([]byte, error) {
	header, baseTags, err := splitRootCompoundRaw(base)
	if err != nil {
		return nil, err
	}
	_, replTags, err := splitRootCompoundRaw(replacement)
	if err != nil {
		return nil, err
	}
	repl := make(map[string][]byte, len(replTags))
	for _, t := range replTags {
		repl[t.Name] = t.Raw
	}
	seen := map[string]bool{}
	var out bytes.Buffer
	out.Write(header)
	for _, t := range baseTags {
		if remove[t.Name] {
			continue
		}
		if owned[t.Name] {
			if r, ok := repl[t.Name]; ok {
				out.Write(r)
				seen[t.Name] = true
			}
			continue
		}
		out.Write(t.Raw)
	}
	for _, t := range replTags {
		if owned[t.Name] && !seen[t.Name] {
			out.Write(t.Raw)
		}
	}
	out.WriteByte(diskTagEnd)
	return out.Bytes(), nil
}

func blockEntityOwnedFields(id string) (map[string]bool, map[string]bool) {
	owned := map[string]bool{"id": true, "x": true, "y": true, "z": true}
	remove := map[string]bool{}
	switch id {
	case "Chest":
		for _, n := range []string{"Items", "isMovable", "pairlead", "pairx", "pairz"} {
			owned[n] = true
		}
	case "Furnace":
		for _, n := range []string{"Items", "isMovable", "BurnTime", "CookTime", "MaxTime"} {
			owned[n] = true
		}
	case "Hopper", "Dispenser", "Dropper", "BrewingStand":
		for _, n := range []string{"Items", "CookTime", "TransferCooldown", "isMovable"} {
			owned[n] = true
		}
	case "EnderChest":
		owned["isMovable"] = true
	case "Bed":
		owned["color"] = true
		owned["isMovable"] = true
	case "Sign":
		for i := 1; i <= 4; i++ {
			owned[fmt.Sprintf("Text%d", i)] = true
		}
	case "MobSpawner":
		for _, n := range []string{"EntityId", "Delay", "MinSpawnDelay", "MaxSpawnDelay", "SpawnCount", "MaxNearbyEntities", "RequiredPlayerRange", "SpawnRange", "isMovable"} {
			owned[n] = true
		}
	}
	return owned, remove
}

func blockEntityIdentity(rec rawBlockEntityRecord) string {
	if !rec.HasPos {
		return rec.ID
	}
	return fmt.Sprintf("%s:%d:%d:%d", rec.ID, rec.X, rec.Y, rec.Z)
}

func mergeImportedBlockEntities(db *levelDBSnapshot, s chunkDiskSnapshot, current []byte) ([]byte, error) {
	if db == nil {
		return current, nil
	}
	old, ok, err := db.Get(bedrockChunkKey(s.X, s.Z, bedrockTagBlockEntity))
	if err != nil || !ok || len(old) == 0 {
		return current, err
	}
	oldRecords, err := parseRawBlockEntityRecords(old)
	if err != nil {
		return nil, err
	}
	newRecords, err := parseRawBlockEntityRecords(current)
	if err != nil && len(current) != 0 {
		return nil, err
	}
	oldByID := map[string]rawBlockEntityRecord{}
	for _, rec := range oldRecords {
		if supportedBlockEntityID(rec.ID) {
			oldByID[blockEntityIdentity(rec)] = rec
		}
	}
	var out bytes.Buffer
	for _, rec := range newRecords {
		if oldRec, ok := oldByID[blockEntityIdentity(rec)]; ok && supportedBlockEntityID(rec.ID) {
			owned, remove := blockEntityOwnedFields(rec.ID)
			patched, err := patchRootCompoundRaw(oldRec.Raw, rec.Raw, owned, remove)
			if err != nil {
				return nil, err
			}
			out.Write(patched)
		} else {
			out.Write(rec.Raw)
		}
	}
	for _, rec := range oldRecords {
		if !supportedBlockEntityID(rec.ID) {
			out.Write(rec.Raw)
		}
	}
	return out.Bytes(), nil
}

func parseDiskItems(raw interface{}, size int) []item.Stack {
	out := make([]item.Stack, size)
	list, _ := raw.([]interface{})
	for _, e := range list {
		m, ok := e.(map[string]interface{})
		if !ok {
			continue
		}
		slot, ok1 := tagInt32Any(m["Slot"])
		id, ok2 := tagInt32Any(m["id"])
		count, ok3 := tagInt32Any(m["Count"])
		damage, _ := tagInt32Any(m["Damage"])
		if !ok1 || !ok2 || !ok3 || slot < 0 || int(slot) >= size {
			continue
		}
		st := item.Stack{ID: id, Damage: damage, Count: count}
		if b, ok := m["CCNetTag"].([]byte); ok && len(b) <= 8192 {
			st.Tag = string(b)
		}
		out[slot] = st
	}
	return out
}

func parseBlockEntityRecords(data []byte, chestsOut *[]chestRecord, furnacesOut *[]furnaceRecord, bedsOut *[]bedColourRecord, signsOut *[]signRecord, containersOut *[]containerRecord, spawnersOut *[]spawnerRecord) error {
	compounds, err := parseDiskNBTStream(data)
	if err != nil {
		return err
	}
	for _, m := range compounds {
		id, _ := m["id"].(string)
		x, okx := tagInt32Any(m["x"])
		y, oky := tagInt32Any(m["y"])
		z, okz := tagInt32Any(m["z"])
		if !okx || !oky || !okz {
			continue
		}
		switch id {
		case "Chest":
			r := chestRecord{X: x, Y: y, Z: z, Items: parseDiskItems(m["Items"], ChestSize)}
			if px, ok := tagInt32Any(m["pairx"]); ok {
				if pz, ok := tagInt32Any(m["pairz"]); ok {
					r.PairX, r.PairZ, r.HasPair = px, pz, true
				}
			}
			*chestsOut = append(*chestsOut, r)
		case "Hopper", "Dispenser", "Dropper", "BrewingStand":
			bid := ContainerBlockID(id)
			size := ContainerSlots(bid)
			state := ContainerState{BlockID: bid, Items: parseDiskItems(m["Items"], size)}
			state.BrewTime, _ = tagInt32Any(m["CookTime"])
			state.Cooldown, _ = tagInt32Any(m["TransferCooldown"])
			*containersOut = append(*containersOut, containerRecord{X: x, Y: y, Z: z, State: state})
		case "Furnace":
			burn, _ := tagInt32Any(m["BurnTime"])
			cook, _ := tagInt32Any(m["CookTime"])
			max, _ := tagInt32Any(m["MaxTime"])
			if max == 0 {
				max = burn
			}
			*furnacesOut = append(*furnacesOut, furnaceRecord{X: x, Y: y, Z: z, Items: parseDiskItems(m["Items"], FurnaceSize), BurnTime: burn, MaxBurn: max, CookTime: cook})
		case "Bed":
			colour, _ := tagInt32Any(m["color"])
			*bedsOut = append(*bedsOut, bedColourRecord{X: x, Y: y, Z: z, Colour: colour})
		case "Sign":
			var lines [4]string
			for i := 0; i < 4; i++ {
				lines[i], _ = m[fmt.Sprintf("Text%d", i+1)].(string)
			}
			*signsOut = append(*signsOut, signRecord{X: x, Y: y, Z: z, Lines: lines})
		case "MobSpawner":
			eid, _ := tagInt32Any(m["EntityId"])
			st := DefaultSpawnerState(eid)
			if v, ok := tagInt32Any(m["Delay"]); ok {
				st.Delay = int16(v)
			}
			if v, ok := tagInt32Any(m["MinSpawnDelay"]); ok && v > 0 {
				st.MinSpawnDelay = int16(v)
			}
			if v, ok := tagInt32Any(m["MaxSpawnDelay"]); ok && v >= int32(st.MinSpawnDelay) {
				st.MaxSpawnDelay = int16(v)
			}
			if v, ok := tagInt32Any(m["SpawnCount"]); ok && v > 0 {
				st.SpawnCount = int16(v)
			}
			if v, ok := tagInt32Any(m["MaxNearbyEntities"]); ok && v > 0 {
				st.MaxNearbyEntities = int16(v)
			}
			if v, ok := tagInt32Any(m["RequiredPlayerRange"]); ok && v > 0 {
				st.RequiredPlayerRange = int16(v)
			}
			if v, ok := tagInt32Any(m["SpawnRange"]); ok && v > 0 {
				st.SpawnRange = int16(v)
			}
			*spawnersOut = append(*spawnersOut, spawnerRecord{X: x, Y: y, Z: z, State: st})
		}
	}
	return nil
}

func (w *World) chunkSnapshotOps(db *levelDBSnapshot, s chunkDiskSnapshot) ([]levelDBOp, error) {
	entries, err := w.chunkSnapshotEntries(s)
	if err != nil {
		return nil, err
	}

	tileKeyString := string(bedrockChunkKey(s.X, s.Z, bedrockTagBlockEntity))
	foundTile := false
	for i := range entries {
		if string(entries[i].Key) == tileKeyString {
			merged, err := mergeImportedBlockEntities(db, s, entries[i].Value)
			if err != nil {
				return nil, err
			}
			entries[i].Value = merged
			foundTile = true
			break
		}
	}
	if !foundTile {
		merged, err := mergeImportedBlockEntities(db, s, nil)
		if err != nil {
			return nil, err
		}
		if len(merged) != 0 {
			entries = append(entries, levelDBKV{Key: bedrockChunkKey(s.X, s.Z, bedrockTagBlockEntity), Value: merged})
		}
	}
	ops := make([]levelDBOp, 0, len(entries)+20)
	present := make(map[string]bool, len(entries))
	for _, e := range entries {
		present[string(e.Key)] = true
		ops = append(ops, levelDBOp{Key: e.Key, Value: e.Value})
	}

	for _, k := range [][]byte{
		bedrockChunkKey(s.X, s.Z, bedrockTagData2DLegacy),
		bedrockChunkKey(s.X, s.Z, bedrockTagLegacyTerrain),
	} {
		ops = append(ops, levelDBOp{Delete: true, Key: k})
	}
	for sub := 0; sub < SubChunkCount; sub++ {
		k := bedrockChunkKey(s.X, s.Z, bedrockTagSubChunk, byte(sub))
		if !present[string(k)] {
			ops = append(ops, levelDBOp{Delete: true, Key: k})
		}
	}
	tileKey := bedrockChunkKey(s.X, s.Z, bedrockTagBlockEntity)
	if !present[string(tileKey)] {
		ops = append(ops, levelDBOp{Delete: true, Key: tileKey})
	}
	return ops, nil
}

func (w *World) blockEntityChunkKeys() map[[2]int32]bool {
	out := make(map[[2]int32]bool)
	for _, r := range w.containerRecords() {
		out[[2]int32{r.X >> 4, r.Z >> 4}] = true
	}
	for _, r := range w.chestRecords() {
		out[[2]int32{r.X >> 4, r.Z >> 4}] = true
	}
	for _, r := range w.furnaceRecords() {
		out[[2]int32{r.X >> 4, r.Z >> 4}] = true
	}
	for _, r := range w.bedColourRecords() {
		out[[2]int32{r.X >> 4, r.Z >> 4}] = true
	}
	for _, r := range w.signRecords() {
		out[[2]int32{r.X >> 4, r.Z >> 4}] = true
	}
	for _, r := range w.spawnerRecords() {
		out[[2]int32{r.X >> 4, r.Z >> 4}] = true
	}
	return out
}

func snapshotPackedBlock(s chunkDiskSnapshot, x, y, z int32) (int32, bool) {
	if x>>4 != s.X || z>>4 != s.Z || y < 0 || y >= Height {
		return 0, false
	}
	lx, lz := int(x&15), int(z&15)
	yy := int(y)
	idx := (yy>>4)*4096 + ((lx << 8) | (lz << 4) | (yy & 15))
	midx := (yy>>4)*2048 + (((lx << 8) | (lz << 4) | (yy & 15)) >> 1)
	meta := s.Meta[midx] & 0x0f
	if ((lx<<8)|(lz<<4)|(yy&15))&1 != 0 {
		meta = s.Meta[midx] >> 4
	}
	return int32(s.Blocks[idx]) | (int32(meta&0x0f) << 8), true
}

func levelDBAllEntries(db *levelDBSnapshot) ([]levelDBKV, error) {
	var out []levelDBKV
	if db == nil {
		return out, nil
	}
	err := db.Iterate(func(k, v []byte) error {
		out = append(out, levelDBKV{Key: append([]byte(nil), k...), Value: append([]byte(nil), v...)})
		return nil
	})
	return out, err
}

func (w *World) mergeWorldLevelDB(old *levelDBSnapshot, snapshots map[[2]int32]chunkDiskSnapshot) ([]levelDBKV, error) {
	entries, err := levelDBAllEntries(old)
	if err != nil {
		return nil, err
	}
	out := make([]levelDBKV, 0, len(entries)+len(snapshots)*10)
	for _, e := range entries {
		if cx, cz, tag, _, ok := decodeBedrockChunkKey(e.Key); ok {
			if _, replace := snapshots[[2]int32{cx, cz}]; replace {
				switch tag {
				case bedrockTagVersion, bedrockTagData2D, bedrockTagData2DLegacy,
					bedrockTagSubChunk, bedrockTagLegacyTerrain, bedrockTagBlockEntity, bedrockTagFinalizedState:
					continue
				}
			}
		}
		out = append(out, e)
	}
	keys := make([][2]int32, 0, len(snapshots))
	for k := range snapshots {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		if keys[i][0] != keys[j][0] {
			return keys[i][0] < keys[j][0]
		}
		return keys[i][1] < keys[j][1]
	})
	for _, k := range keys {
		add, err := w.chunkSnapshotEntries(snapshots[k])
		if err != nil {
			return nil, err
		}
		out = append(out, add...)
	}
	return out, nil
}

func loadWorldLevelDBState(db *levelDBSnapshot) (map[[2]int32]ChunkLifecycle, map[[2]int32]bool, []chestRecord, []furnaceRecord, []bedColourRecord, []signRecord, []containerRecord, []spawnerRecord, error) {
	states := make(map[[2]int32]ChunkLifecycle)
	persisted := make(map[[2]int32]bool)
	var cr []chestRecord
	var fr []furnaceRecord
	var br []bedColourRecord
	var sr []signRecord
	var newContainers []containerRecord
	var spawners []spawnerRecord
	err := db.Iterate(func(k, v []byte) error {
		if cx, cz, tag, suffix, ok := decodeBedrockChunkKey(k); ok {
			switch tag {
			case bedrockTagVersion:
				if len(suffix) != 0 || len(v) != 1 || (v[0] != bedrockChunkVersion && v[0] != 5) {
					return fmt.Errorf("chunk %d:%d version record malformed", cx, cz)
				}
				persisted[[2]int32{cx, cz}] = true
				if _, exists := states[[2]int32{cx, cz}]; !exists {
					states[[2]int32{cx, cz}] = ChunkLifecycle{Generated: true, Populated: true}
				}
			case bedrockTagData2D:
				if len(suffix) != 0 || len(v) < 768 {
					return fmt.Errorf("chunk %d:%d Data2D malformed: len=%d", cx, cz, len(v))
				}
			case bedrockTagData2DLegacy:
				if len(suffix) != 0 || len(v) < 1280 {
					return fmt.Errorf("chunk %d:%d legacy Data2D malformed: len=%d", cx, cz, len(v))
				}
			case bedrockTagLegacyTerrain:
				if len(suffix) != 0 || len(v) < 83200 {
					return fmt.Errorf("chunk %d:%d legacy terrain malformed: len=%d", cx, cz, len(v))
				}
			case bedrockTagSubChunk:
				if len(suffix) != 1 || int(suffix[0]) >= SubChunkCount || len(v) < 6145 || v[0] != 0 {
					return fmt.Errorf("chunk %d:%d subchunk record malformed", cx, cz)
				}
			case bedrockTagBlockEntity:
				if len(suffix) != 0 {
					return fmt.Errorf("chunk %d:%d block-entity key malformed", cx, cz)
				}
				if err := parseBlockEntityRecords(v, &cr, &fr, &br, &sr, &newContainers, &spawners); err != nil {
					return fmt.Errorf("chunk %d:%d block entities: %w", cx, cz, err)
				}
			case bedrockTagFinalizedState:
				if len(suffix) != 0 || len(v) != 4 {
					return fmt.Errorf("chunk %d:%d finalized-state malformed", cx, cz)
				}
				st := states[[2]int32{cx, cz}]
				st.Generated = true
				st.Populated = binary.LittleEndian.Uint32(v) >= 2
				states[[2]int32{cx, cz}] = st
			}
			return nil
		}
		return nil
	})
	return states, persisted, cr, fr, br, sr, newContainers, spawners, err
}

var _ = io.EOF

func chunkFromDiskSnapshot(s chunkDiskSnapshot) *Chunk {
	c := &Chunk{
		X: s.X, Z: s.Z,
		blocks:     append([]byte(nil), s.Blocks...),
		meta:       append([]byte(nil), s.Meta...),
		biomes:     s.Biomes,
		generated:  s.Lifecycle.Generated,
		populated:  s.Lifecycle.Populated,
		dirtyChunk: s.Lifecycle.Dirty,
		revision:   s.Revision,
	}
	c.recountLightSources()
	return c
}
