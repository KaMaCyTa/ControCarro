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
	"sync"

	"ControCarro/logger"
)

const (
	SubChunkCount = 16
	Height        = SubChunkCount * 16

	minSentSubChunks = 4

	BlockAir                = 0
	BlockStone              = 1
	BlockGrass              = 2
	BlockDirt               = 3
	BlockBedrock            = 7
	BlockWaterFlowing       = 8
	BlockWater              = 9
	BlockLavaFlowing        = 10
	BlockLava               = 11
	BlockSand               = 12
	BlockGravel             = 13
	BlockGoldOre            = 14
	BlockIronOre            = 15
	BlockCoalOre            = 16
	BlockLog                = 17
	BlockLeaves             = 18
	BlockLapisOre           = 21
	BlockSandstone          = 24
	BlockBed                = 26
	BlockTallGrass          = 31
	BlockDeadBush           = 32
	BlockDandelion          = 37
	BlockRedFlower          = 38
	BlockBrownMushroom      = 39
	BlockRedMushroom        = 40
	BlockMossStone          = 48
	BlockChest              = 54
	BlockTrappedChest       = 146
	BlockDiamondOre         = 56
	BlockFurnace            = 61
	BlockFurnaceLit         = 62
	BlockRedstoneOre        = 73
	BlockSnowLayer          = 78
	BlockIce                = 79
	BlockSnow               = 80
	BlockCactus             = 81
	BlockClay               = 82
	BlockSugarCane          = 83
	BlockPumpkin            = 86
	BlockMonsterEgg         = 97
	BlockBrownMushroomBlock = 99
	BlockRedMushroomBlock   = 100
	BlockMelon              = 103
	BlockVine               = 106
	BlockMycelium           = 110
	BlockWaterLily          = 111
	BlockCocoa              = 127
	BlockEmeraldOre         = 129
	BlockStainedClay        = 159
	BlockLeaves2            = 161
	BlockLog2               = 162
	BlockHardenedClay       = 172
	BlockPackedIce          = 174
	BlockDoublePlant        = 175

	GroundLevel = 59
)

type Chunk struct {
	mu sync.Mutex

	X int32
	Z int32

	blocks       []byte
	meta         []byte
	biomes       [256]byte
	lightSources int

	generated  bool
	populated  bool
	dirtyChunk bool
	revision   uint64

	chestCache [][3]int32

	encoded []byte
}

func newChunkWithGenerator(x, z int32, g Generator) *Chunk {
	if g == nil {
		g = defaultGenerator()
	}
	c := &Chunk{
		X:      x,
		Z:      z,
		blocks: make([]byte, SubChunkCount*4096),
		meta:   make([]byte, SubChunkCount*2048),
	}
	for i := range c.biomes {
		c.biomes[i] = BiomePlains
	}
	g.Generate(c)
	c.generated = true
	c.recountLightSources()
	return c
}

func newChunk(x, z int32) *Chunk {
	return newChunkWithGenerator(x, z, defaultGenerator())
}

func blockIndex(x, y, z int) int {
	sub := y >> 4

	return sub*4096 + ((x << 8) | (z << 4) | (y & 0x0f))
}

func metaOffset(x, y, z int) (int, bool) {
	sub := y >> 4
	i := (x << 8) | (z << 4) | (y & 0x0f)

	return sub*2048 + (i >> 1), i&1 == 1
}

func (c *Chunk) getBlock(x, y, z int) byte {
	if y < 0 || y >= Height {
		return BlockAir
	}

	return c.blocks[blockIndex(x, y, z)]
}

func (c *Chunk) getMeta(x, y, z int) byte {
	if y < 0 || y >= Height {
		return 0
	}

	idx, high := metaOffset(x, y, z)

	if high {
		return c.meta[idx] >> 4
	}

	return c.meta[idx] & 0x0f
}

func (c *Chunk) setBlock(x, y, z int, id, meta byte) {
	if y < 0 || y >= Height {
		return
	}

	idx := blockIndex(x, y, z)
	mIdx, high := metaOffset(x, y, z)

	oldMeta := c.meta[mIdx] & 0x0f
	if high {
		oldMeta = c.meta[mIdx] >> 4
	}

	if c.blocks[idx] == id && oldMeta == meta&0x0f {
		return
	}

	oldID := c.blocks[idx]
	oldLit := lightEmission(oldID) > 0
	newLit := lightEmission(id) > 0
	if oldLit != newLit {
		if newLit {
			c.lightSources++
		} else if c.lightSources > 0 {
			c.lightSources--
		}
	}

	c.blocks[idx] = id

	if high {
		c.meta[mIdx] = (c.meta[mIdx] & 0x0f) | ((meta & 0x0f) << 4)
	} else {
		c.meta[mIdx] = (c.meta[mIdx] & 0xf0) | (meta & 0x0f)
	}
	c.revision++

	c.encoded = nil
}

func (c *Chunk) usedSubChunks() int {
	for s := SubChunkCount - 1; s >= minSentSubChunks; s-- {
		for i := s * 4096; i < (s+1)*4096; i++ {
			if c.blocks[i] != BlockAir {
				return s + 1
			}
		}
	}

	return minSentSubChunks
}

func (c *Chunk) buildPayload() ([]byte, [][3]int32) {
	return c.buildPayloadWithLight(nil)
}

func (c *Chunk) buildPayloadWithLight(blockLight []byte) ([]byte, [][3]int32) {
	count := c.usedSubChunks()

	buf := new(bytes.Buffer)

	buf.WriteByte(byte(count))

	skyLight := c.buildSkyLight(count)

	if len(blockLight) != count*2048 {
		blockLight = c.buildBlockLight(count)
	}

	for s := 0; s < count; s++ {
		buf.WriteByte(0)

		buf.Write(c.blocks[s*4096 : (s+1)*4096])
		buf.Write(c.meta[s*2048 : (s+1)*2048])
		buf.Write(skyLight[s*2048 : (s+1)*2048])
		buf.Write(blockLight[s*2048 : (s+1)*2048])
	}

	var chestPositions [][3]int32

	for z := 0; z < 16; z++ {
		for x := 0; x < 16; x++ {
			h := 0

			for y := Height - 1; y >= 0; y-- {
				id := c.blocks[blockIndex(x, y, z)]

				if id == BlockAir {
					continue
				}

				if h == 0 {
					h = y + 1
				}

				if id == BlockBed {
					chestPositions = append(chestPositions, [3]int32{
						c.X*16 + int32(x), int32(y), c.Z*16 + int32(z),
					})
				}

				if ContainerTileName(int32(id)) != "" {
					chestPositions = append(chestPositions, [3]int32{c.X*16 + int32(x), int32(y), c.Z*16 + int32(z)})
				}
				if id == BlockFurnace || id == BlockFurnaceLit {
					chestPositions = append(chestPositions, [3]int32{
						c.X*16 + int32(x), int32(y), c.Z*16 + int32(z),
					})
				}

				if id == 63 || id == 68 || id == 118 || id == BlockMobSpawner {
					chestPositions = append(chestPositions, [3]int32{
						c.X*16 + int32(x), int32(y), c.Z*16 + int32(z),
					})
				}

				if IsChestBlock(int32(id)) {

					chestPositions = append(chestPositions, [3]int32{
						c.X*16 + int32(x), int32(y), c.Z*16 + int32(z),
					})
				}
			}

			_ = binary.Write(buf, binary.LittleEndian, uint16(h))
		}
	}

	buf.Write(c.biomes[:])

	buf.WriteByte(0)

	buf.WriteByte(0)

	c.chestCache = chestPositions

	expected := 1 + count*10241 + 512 + 256 + 1 + 1

	if buf.Len() != expected {
		logger.Warn(
			"Chunk %d:%d payload is %d bytes, expected %d — layout is off",
			c.X, c.Z, buf.Len(), expected,
		)
	}

	return buf.Bytes(), chestPositions
}

type ChunkLifecycle struct {
	Generated bool `json:"generated"`
	Populated bool `json:"populated"`
	Dirty     bool `json:"dirty,omitempty"`
}

type World struct {
	mu         sync.Mutex
	saveMu     sync.Mutex
	storageErr error
	chunks     map[[2]int32]*Chunk
	scheduler  *TickScheduler
	generator  Generator
	states     map[[2]int32]ChunkLifecycle
	populating map[[2]int32]bool

	dirty map[[3]int32]int32

	disk       *levelDBSnapshot
	persisted  map[[2]int32]bool
	pending    map[[2]int32]chunkDiskSnapshot
	chestPairs map[[3]int32][3]int32
	tiles      *tileStores
	worldTime  int64

	levelName          string
	gameMode           int32
	difficulty         int32
	metadataConfigured bool

	levelDatBase []byte
	spawnX       int32
	spawnY       int32
	spawnZ       int32
	hasSpawn     bool
}

func New() *World {
	return NewWithGenerator(defaultGenerator())
}

func NewWithGenerator(g Generator) *World {
	if g == nil {
		g = defaultGenerator()
	}
	return &World{
		chunks:     make(map[[2]int32]*Chunk),
		dirty:      make(map[[3]int32]int32),
		scheduler:  NewTickScheduler(),
		generator:  g,
		states:     make(map[[2]int32]ChunkLifecycle),
		populating: make(map[[2]int32]bool),
		persisted:  make(map[[2]int32]bool),
		pending:    make(map[[2]int32]chunkDiskSnapshot),
		chestPairs: make(map[[3]int32][3]int32),
		tiles:      newTileStores(),
		worldTime:  TimeDay,
	}
}

func (w *World) SetGenerator(g Generator) {
	if g == nil {
		return
	}
	w.mu.Lock()
	w.generator = g
	w.mu.Unlock()
}

func (w *World) GeneratorInfo() (name string, version int32, seed int64) {
	w.mu.Lock()
	g := w.generator
	w.mu.Unlock()
	if g == nil {
		g = defaultGenerator()
	}
	return g.Name(), g.Version(), g.Seed()
}

func (w *World) ConfigureMetadata(levelName string, gameMode, difficulty int32) {
	w.mu.Lock()
	w.levelName = levelName
	w.gameMode = gameMode
	w.difficulty = difficulty
	w.metadataConfigured = true
	w.mu.Unlock()
}

func (w *World) SetSpawn(x, y, z int32) {
	w.mu.Lock()
	w.spawnX, w.spawnY, w.spawnZ = x, y, z
	w.hasSpawn = true
	w.mu.Unlock()
}

func (w *World) Spawn() (x, y, z int32, ok bool) {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.spawnX, w.spawnY, w.spawnZ, w.hasSpawn
}

func (w *World) ScheduleTick(kind ScheduledKind, pos [3]int32, data int32, delay int64) {
	w.scheduler.Schedule(kind, pos, data, delay)
}

func (w *World) CancelTick(kind ScheduledKind, pos [3]int32) {
	w.scheduler.Cancel(kind, pos)
}

func (w *World) AdvanceTick(limit int) []ScheduledTick {
	return w.scheduler.Advance(limit)
}

func (w *World) PendingTicks() int { return w.scheduler.Pending() }

var Default = New()

func (w *World) StorageError() error {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.storageErr
}

func (w *World) chunkAt(cx, cz int32) *Chunk {
	key := [2]int32{cx, cz}

	if c, ok := w.chunks[key]; ok {
		return c
	}

	state, hasState := w.states[key]
	fromSaved := false
	var c *Chunk
	if pending, ok := w.pending[key]; ok {
		c = chunkFromDiskSnapshot(pending)
		fromSaved = true
	} else if w.persisted[key] && w.disk != nil {
		loaded, err := loadChunkFromLevelDB(w.disk, cx, cz, state)
		if err != nil {
			w.storageErr = fmt.Errorf("failed to read saved chunk %d:%d: %w", cx, cz, err)
			logger.Error("World storage error: %v; saving DISABLED to protect original data", w.storageErr)
		} else {
			c = loaded
			fromSaved = true
		}
	}
	if c == nil {
		if w.storageErr != nil {

			c = &Chunk{X: cx, Z: cz, blocks: make([]byte, SubChunkCount*4096), meta: make([]byte, SubChunkCount*2048)}
			for i := range c.biomes {
				c.biomes[i] = BiomePlains
			}
		} else {
			c = newChunkWithGenerator(cx, cz, w.generator)
		}
	}

	for pos, packed := range w.dirty {
		if pos[0]>>4 != cx || pos[2]>>4 != cz {
			continue
		}
		c.setBlock(int(pos[0]&15), int(pos[1]), int(pos[2]&15), byte(packed&0xff), byte((packed>>8)&0x0f))
	}

	if hasState {
		c.generated = state.Generated || c.generated
		c.populated = state.Populated
		c.dirtyChunk = state.Dirty
	} else {
		w.states[key] = ChunkLifecycle{Generated: true}
	}
	w.chunks[key] = c

	if fromSaved {
		for i, id := range c.blocks {
			if id != 51 {
				continue
			}
			local := i & 4095
			pos := [3]int32{cx*16 + int32(local>>8), int32(i/4096*16 + local&15), cz*16 + int32(local>>4&15)}
			w.scheduler.Schedule(ScheduledFire, pos, 0, 30)
		}
	}
	return c
}

func (w *World) Evict(keep map[[2]int32]bool) int {
	w.mu.Lock()
	defer w.mu.Unlock()

	removed := 0
	for key, c := range w.chunks {
		if keep[key] {
			continue
		}
		state := w.states[key]
		c.mu.Lock()
		needsSnapshot := !w.persisted[key] || c.dirtyChunk
		c.mu.Unlock()
		if needsSnapshot {
			w.pending[key] = snapshotChunk(c, state)
		}
		delete(w.chunks, key)
		removed++
	}
	return removed
}

func (w *World) chunkForGenerated(cx, cz int32) *Chunk {
	w.mu.Lock()
	c := w.chunkAt(cx, cz)
	w.mu.Unlock()
	return c
}

func (w *World) ensurePopulated(cx, cz int32) {
	key := [2]int32{cx, cz}
	w.mu.Lock()
	state := w.states[key]
	if state.Populated || w.populating[key] {
		w.mu.Unlock()
		return
	}
	w.populating[key] = true
	g := w.generator
	w.mu.Unlock()

	if g != nil {
		g.Populate(w, cx, cz)
	}

	w.mu.Lock()
	state = w.states[key]
	state.Generated = true
	state.Populated = true
	w.states[key] = state
	c := w.chunks[key]
	delete(w.populating, key)
	w.mu.Unlock()
	if c != nil {
		c.mu.Lock()
		c.populated = true
		c.encoded = nil
		c.mu.Unlock()
	}
}

func (w *World) chunkFor(cx, cz int32) *Chunk {
	c := w.chunkForGenerated(cx, cz)
	w.ensurePopulated(cx, cz)
	return c
}

func (w *World) GetGeneratedBlock(x, y, z int32) int32 {
	if y < 0 || y >= Height {
		return BlockAir
	}
	c := w.chunkForGenerated(x>>4, z>>4)
	c.mu.Lock()
	defer c.mu.Unlock()
	return int32(c.getBlock(int(x&15), int(y), int(z&15)))
}

func (w *World) GetGeneratedMeta(x, y, z int32) int32 {
	if y < 0 || y >= Height {
		return 0
	}
	c := w.chunkForGenerated(x>>4, z>>4)
	c.mu.Lock()
	defer c.mu.Unlock()
	return int32(c.getMeta(int(x&15), int(y), int(z&15)))
}

func (w *World) HighestGeneratedBlock(x, z int32) int32 {
	c := w.chunkForGenerated(x>>4, z>>4)
	c.mu.Lock()
	defer c.mu.Unlock()
	lx, lz := int(x&15), int(z&15)
	for y := Height - 1; y >= 0; y-- {
		if c.getBlock(lx, y, lz) != BlockAir {
			return int32(y)
		}
	}
	return 0
}

func (w *World) SetGeneratedBlock(x, y, z, id, meta int32) {
	if y < 0 || y >= Height || id < 0 || id > 255 {
		return
	}
	c := w.chunkForGenerated(x>>4, z>>4)
	c.mu.Lock()
	before := c.revision
	c.setBlock(int(x&15), int(y), int(z&15), byte(id), byte(meta&0x0f))
	changed := c.revision != before
	if changed {
		c.dirtyChunk = true
	}
	c.mu.Unlock()
	if changed {
		w.mu.Lock()
		key := [2]int32{x >> 4, z >> 4}
		state := w.states[key]
		state.Generated = true
		state.Dirty = true
		w.states[key] = state
		w.mu.Unlock()
	}
}

func (w *World) HasGeneratedChunk(cx, cz int32) bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	key := [2]int32{cx, cz}
	if _, ok := w.chunks[key]; ok {
		return true
	}
	if state, ok := w.states[key]; ok && state.Generated {
		return true
	}
	if pending, ok := w.pending[key]; ok && pending.Lifecycle.Generated {
		return true
	}
	return w.persisted[key]
}

func (w *World) ChunkLifecycle(cx, cz int32) ChunkLifecycle {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.states[[2]int32{cx, cz}]
}

func (w *World) GetBlock(x, y, z int32) int32 {
	if y < 0 || y >= Height {
		return BlockAir
	}

	c := w.chunkFor(x>>4, z>>4)

	c.mu.Lock()
	defer c.mu.Unlock()

	return int32(c.getBlock(int(x&15), int(y), int(z&15)))
}

func (w *World) GetMeta(x, y, z int32) int32 {
	if y < 0 || y >= Height {
		return 0
	}

	c := w.chunkFor(x>>4, z>>4)

	c.mu.Lock()
	defer c.mu.Unlock()

	return int32(c.getMeta(int(x&15), int(y), int(z&15)))
}

func (w *World) SetBlock(x, y, z, id, meta int32) {
	if y < 0 || y >= Height {
		return
	}

	if id < 0 || id > 255 {
		return
	}

	if meta < 0 || meta > 15 {
		meta = 0
	}

	c := w.chunkFor(x>>4, z>>4)

	c.mu.Lock()
	oldID := c.getBlock(int(x&15), int(y), int(z&15))
	oldMeta := c.getMeta(int(x&15), int(y), int(z&15))
	c.setBlock(int(x&15), int(y), int(z&15), byte(id), byte(meta))
	c.dirtyChunk = true
	c.mu.Unlock()

	w.mu.Lock()
	if IsChestBlock(int32(oldID)) && (oldID != byte(id) || oldMeta != byte(meta)) {
		key := [3]int32{x, y, z}
		if pair, ok := w.chestPairs[key]; ok {
			delete(w.chestPairs, pair)
		}
		delete(w.chestPairs, key)
	}
	w.dirty[[3]int32{x, y, z}] = id | (meta << 8)
	key := [2]int32{x >> 4, z >> 4}
	state := w.states[key]
	state.Generated = true
	state.Populated = true
	state.Dirty = true
	w.states[key] = state
	w.mu.Unlock()

	if oldID == 118 && id != 118 {
		w.ClearCauldronState(x, y, z)
	}
	if oldID == BlockMobSpawner && id != BlockMobSpawner {
		w.ClearSpawnerState(x, y, z)
	}

	if lightingChanged(oldID, byte(id)) {
		w.invalidateLightingAround(x>>4, z>>4)
	}
}

func (w *World) ChunkPayload(cx, cz int32) []byte {
	c := w.chunkFor(cx, cz)

	c.mu.Lock()
	count := c.usedSubChunks()
	c.mu.Unlock()
	blockLight := w.buildBlockLightForChunk(cx, cz, count)

	c.mu.Lock()
	payload, chestPositions := c.buildPayloadWithLight(blockLight)
	c.mu.Unlock()

	if len(chestPositions) == 0 {
		return payload
	}

	buf := bytes.NewBuffer(payload)

	for _, p := range chestPositions {
		id := w.GetBlock(p[0], p[1], p[2])
		switch id {
		case BlockBed:
			buf.Write(BedTileNBT(p[0], p[1], p[2], w.BedColour(p[0], p[1], p[2])))

		case BlockFurnace, BlockFurnaceLit:
			buf.Write(w.FurnaceTileNBT(p[0], p[1], p[2]))
		case BlockHopper, BlockDispenser, BlockDropper, BlockBrewingStand, BlockEnderChest:
			buf.Write(w.ContainerTileNBT(p[0], p[1], p[2], int32(id)))
		case 63, 68:
			buf.Write(w.SignTileNBT(p[0], p[1], p[2]))
		case 118:
			buf.Write(w.CauldronTileNBT(p[0], p[1], p[2]))
		case BlockMobSpawner:
			buf.Write(w.SpawnerTileNBT(p[0], p[1], p[2]))
		default:
			buf.Write(w.ChestTileNBT(p[0], p[1], p[2]))
		}
	}

	return buf.Bytes()
}

func (w *World) EncodedChunk(cx, cz int32) []byte {
	c := w.chunkFor(cx, cz)

	c.mu.Lock()
	defer c.mu.Unlock()

	return c.encoded
}

func (w *World) InvalidateChunk(cx, cz int32) {
	c := w.chunkFor(cx, cz)

	c.mu.Lock()
	c.encoded = nil
	c.mu.Unlock()
}

func (w *World) SetEncodedChunk(cx, cz int32, data []byte) {
	w.mu.Lock()
	pop := w.populating[[2]int32{cx, cz}]
	w.mu.Unlock()
	if pop {
		return
	}
	c := w.chunkFor(cx, cz)

	c.mu.Lock()
	c.encoded = data
	c.mu.Unlock()
}

func (w *World) HighestBlock(x, z int32) int32 {
	c := w.chunkFor(x>>4, z>>4)

	c.mu.Lock()
	defer c.mu.Unlock()

	lx := int(x & 15)
	lz := int(z & 15)

	for y := Height - 1; y >= 0; y-- {
		if c.getBlock(lx, y, lz) != BlockAir {
			return int32(y)
		}
	}

	return 0
}

func (w *World) ChunkCount() int {
	w.mu.Lock()
	defer w.mu.Unlock()

	return len(w.chunks)
}

func (w *World) DirtyCount() int {
	w.mu.Lock()
	defer w.mu.Unlock()

	return len(w.dirty)
}

func (w *World) FindSafeSpawn(originX, originZ, maxChunkRadius int32) (x, y, z int32) {
	if genName, _, _ := w.GeneratorInfo(); genName == "flat" {
		py := w.HighestBlock(originX, originZ)
		if py >= 0 && py+2 < Height {
			return originX, py + 1, originZ
		}
	}
	if maxChunkRadius < 0 {
		maxChunkRadius = 0
	}
	isSafeSurface := func(id int32) bool {
		switch id {
		case BlockAir, BlockWater, BlockWaterFlowing, BlockLava, BlockLavaFlowing, BlockIce,
			BlockLeaves, BlockLeaves2, BlockCactus, BlockSugarCane:
			return false
		default:
			return true
		}
	}
	try := func(px, pz int32) (int32, bool) {

		py := w.HighestBlock(px, pz)
		if py < SeaLevel-2 || py+2 >= Height {
			return 0, false
		}
		if !isSafeSurface(w.GetBlock(px, py, pz)) {
			return 0, false
		}
		if w.GetBlock(px, py+1, pz) != BlockAir || w.GetBlock(px, py+2, pz) != BlockAir {
			return 0, false
		}
		return py + 1, true
	}

	baseCX, baseCZ := originX>>4, originZ>>4
	for r := int32(0); r <= maxChunkRadius; r++ {
		for dx := -r; dx <= r; dx++ {
			for _, dz := range []int32{-r, r} {
				if r == 0 && dz != 0 {
					continue
				}
				px := (baseCX+dx)*16 + 8
				pz := (baseCZ+dz)*16 + 8
				if py, ok := try(px, pz); ok {
					return px, py, pz
				}
			}
		}
		if r == 0 {
			continue
		}
		for dz := -r + 1; dz <= r-1; dz++ {
			for _, dx := range []int32{-r, r} {
				px := (baseCX+dx)*16 + 8
				pz := (baseCZ+dz)*16 + 8
				if py, ok := try(px, pz); ok {
					return px, py, pz
				}
			}
		}
	}

	py := w.HighestBlock(originX, originZ) + 1
	return originX, py, originZ
}
