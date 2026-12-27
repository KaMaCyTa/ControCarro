//   _____            _             _____
//  / ____|          | |           / ____|
// | |     ___  _ __ | |_ _ __ ___| |     __ _ _ __ _ __ ___
// | |    / _ \| '_ \| __| '__/ _ \ |    / _` | '__| '__/ _ \
// | |___| (_) | | | | |_| | | (_) | |___| (_| | |  | | | (_) |
//  \_____\___/|_| |_|\__|_|  \___/ \_____\__,_|_|  |_|  \___/
// author: vk.com/kamacyta

package world

import (
	"os"
	"sync"
	"time"
)

type tileStores struct {
	chestsMu sync.Mutex
	chests   map[[3]int32]*Chest

	furnacesMu sync.Mutex
	furnaces   map[[3]int32]*Furnace

	containersMu sync.Mutex
	containers   map[[3]int32]*ContainerState

	signsMu sync.RWMutex
	signs   map[[3]int32]SignText

	bedColoursMu sync.Mutex
	bedColours   map[[3]int32]int32

	cauldronsMu sync.RWMutex
	cauldrons   map[[3]int32]CauldronState

	spawnersMu sync.RWMutex
	spawners   map[[3]int32]SpawnerState
}

const BlockMobSpawner = 52

type SpawnerState struct {
	EntityID            int32
	Delay               int16
	MinSpawnDelay       int16
	MaxSpawnDelay       int16
	SpawnCount          int16
	MaxNearbyEntities   int16
	RequiredPlayerRange int16
	SpawnRange          int16
}

func DefaultSpawnerState(entityID int32) SpawnerState {
	return SpawnerState{
		EntityID:            entityID,
		Delay:               20,
		MinSpawnDelay:       200,
		MaxSpawnDelay:       800,
		SpawnCount:          4,
		MaxNearbyEntities:   6,
		RequiredPlayerRange: 16,
		SpawnRange:          4,
	}
}

type spawnerRecord struct {
	X, Y, Z int32
	State   SpawnerState
}

type ActiveSpawner struct {
	X, Y, Z int32
	State   SpawnerState
}

type CauldronState struct {
	PotionID    int16
	PotionType  int16
	CustomColor int32
	HasColor    bool
}

func newTileStores() *tileStores {
	return &tileStores{
		chests:     make(map[[3]int32]*Chest),
		furnaces:   make(map[[3]int32]*Furnace),
		containers: make(map[[3]int32]*ContainerState),
		signs:      make(map[[3]int32]SignText),
		bedColours: make(map[[3]int32]int32),
		cauldrons:  make(map[[3]int32]CauldronState),
		spawners:   make(map[[3]int32]SpawnerState),
	}
}

func (w *World) SpawnerStateAt(x, y, z int32) SpawnerState {
	t := w.ensureTiles()
	t.spawnersMu.RLock()
	st, ok := t.spawners[[3]int32{x, y, z}]
	t.spawnersMu.RUnlock()
	if !ok {
		return DefaultSpawnerState(0)
	}
	return st
}

func (w *World) SetSpawnerState(x, y, z int32, st SpawnerState) {
	if st.MinSpawnDelay <= 0 {
		st.MinSpawnDelay = 200
	}
	if st.MaxSpawnDelay < st.MinSpawnDelay {
		st.MaxSpawnDelay = st.MinSpawnDelay
	}
	if st.SpawnCount <= 0 {
		st.SpawnCount = 4
	}
	if st.MaxNearbyEntities <= 0 {
		st.MaxNearbyEntities = 6
	}
	if st.RequiredPlayerRange <= 0 {
		st.RequiredPlayerRange = 16
	}
	if st.SpawnRange <= 0 {
		st.SpawnRange = 4
	}
	t := w.ensureTiles()
	t.spawnersMu.Lock()
	t.spawners[[3]int32{x, y, z}] = st
	t.spawnersMu.Unlock()
	w.InvalidateChunk(x>>4, z>>4)
}

func (w *World) UpdateSpawnerDelay(x, y, z int32, delay int16) {
	t := w.ensureTiles()
	t.spawnersMu.Lock()
	if st, ok := t.spawners[[3]int32{x, y, z}]; ok {
		st.Delay = delay
		t.spawners[[3]int32{x, y, z}] = st
	}
	t.spawnersMu.Unlock()
}

func (w *World) ClearSpawnerState(x, y, z int32) {
	t := w.ensureTiles()
	t.spawnersMu.Lock()
	_, existed := t.spawners[[3]int32{x, y, z}]
	delete(t.spawners, [3]int32{x, y, z})
	t.spawnersMu.Unlock()
	if existed {
		w.InvalidateChunk(x>>4, z>>4)
	}
}

func (w *World) ActiveSpawners() []ActiveSpawner {
	t := w.ensureTiles()
	t.spawnersMu.RLock()
	if len(t.spawners) == 0 {
		t.spawnersMu.RUnlock()
		return nil
	}
	out := make([]ActiveSpawner, 0, len(t.spawners))
	for pos, st := range t.spawners {
		if st.EntityID > 0 {
			out = append(out, ActiveSpawner{X: pos[0], Y: pos[1], Z: pos[2], State: st})
		}
	}
	t.spawnersMu.RUnlock()
	return out
}

func (w *World) spawnerRecords() []spawnerRecord {
	t := w.ensureTiles()
	t.spawnersMu.RLock()
	defer t.spawnersMu.RUnlock()
	out := make([]spawnerRecord, 0, len(t.spawners))
	for pos, st := range t.spawners {
		out = append(out, spawnerRecord{X: pos[0], Y: pos[1], Z: pos[2], State: st})
	}
	return out
}

func (w *World) restoreSpawners(records []spawnerRecord) {
	t := w.ensureTiles()
	t.spawnersMu.Lock()
	t.spawners = make(map[[3]int32]SpawnerState, len(records))
	for _, r := range records {
		t.spawners[[3]int32{r.X, r.Y, r.Z}] = r.State
	}
	t.spawnersMu.Unlock()
}

func (w *World) CauldronStateAt(x, y, z int32) CauldronState {
	t := w.ensureTiles()
	t.cauldronsMu.RLock()
	st, ok := t.cauldrons[[3]int32{x, y, z}]
	t.cauldronsMu.RUnlock()
	if !ok {
		return CauldronState{PotionID: -1, PotionType: -1}
	}
	return st
}

func (w *World) SetCauldronState(x, y, z int32, st CauldronState) {
	t := w.ensureTiles()
	t.cauldronsMu.Lock()
	if st.PotionID < 0 && st.PotionType < 0 && !st.HasColor {
		delete(t.cauldrons, [3]int32{x, y, z})
	} else {
		t.cauldrons[[3]int32{x, y, z}] = st
	}
	t.cauldronsMu.Unlock()
	w.InvalidateChunk(x>>4, z>>4)
}

func (w *World) ClearCauldronState(x, y, z int32) {
	t := w.ensureTiles()
	t.cauldronsMu.Lock()
	_, existed := t.cauldrons[[3]int32{x, y, z}]
	delete(t.cauldrons, [3]int32{x, y, z})
	t.cauldronsMu.Unlock()
	if existed {
		w.InvalidateChunk(x>>4, z>>4)
	}
}

type ActivePotionCauldron struct {
	X, Y, Z    int32
	PotionID   int16
	PotionType int16
}

func (w *World) ActivePotionCauldrons() []ActivePotionCauldron {
	t := w.ensureTiles()
	t.cauldronsMu.RLock()
	if len(t.cauldrons) == 0 {
		t.cauldronsMu.RUnlock()
		return nil
	}
	out := make([]ActivePotionCauldron, 0, len(t.cauldrons))
	for pos, st := range t.cauldrons {
		if st.PotionID >= 0 {
			out = append(out, ActivePotionCauldron{
				X: pos[0], Y: pos[1], Z: pos[2],
				PotionID: st.PotionID, PotionType: st.PotionType,
			})
		}
	}
	t.cauldronsMu.RUnlock()
	return out
}

func (w *World) ensureTiles() *tileStores {
	if w == nil {
		return Default.ensureTiles()
	}
	w.mu.Lock()
	if w.tiles == nil {
		w.tiles = newTileStores()
	}
	t := w.tiles
	w.mu.Unlock()
	return t
}

func renameWithRetry(oldPath, newPath string) error {
	var err error
	for attempt := 0; attempt < 12; attempt++ {
		err = os.Rename(oldPath, newPath)
		if err == nil {
			return nil
		}
		if attempt < 11 {
			time.Sleep(time.Duration(attempt+1) * 15 * time.Millisecond)
		}
	}
	return err
}
