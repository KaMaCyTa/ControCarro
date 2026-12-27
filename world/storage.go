//   _____            _             _____
//  / ____|          | |           / ____|
// | |     ___  _ __ | |_ _ __ ___| |     __ _ _ __ _ __ ___
// | |    / _ \| '_ \| __| '__/ _ \ |    / _` | '__| '__/ _ \
// | |___| (_) | | | | |_| | | (_) | |___| (_| | |  | | | (_) |
//  \_____\___/|_| |_|\__|_|  \___/ \_____\__,_|_|  |_|  \___/
// author: vk.com/kamacyta

package world

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"time"

	"ControCarro/lang"
	"ControCarro/logger"
)

func writeAtomic(path string, data []byte, mode os.FileMode) error {
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, mode); err != nil {
		return err
	}
	if err := renameWithRetry(tmp, path); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return nil
}

func (w *World) storageMetadata(dir string) levelDatMetadata {
	name, _, seed := w.GeneratorInfo()
	w.mu.Lock()
	levelName := w.levelName
	gameMode := w.gameMode
	difficulty := w.difficulty
	spawnX, spawnY, spawnZ, hasSpawn := w.spawnX, w.spawnY, w.spawnZ, w.hasSpawn
	w.mu.Unlock()
	if levelName == "" {
		levelName = filepath.Base(dir)
	}
	if !hasSpawn {
		spawnX, spawnY, spawnZ = 0, int32(SeaLevel+1), 0
	}
	return levelDatMetadata{
		GeneratorName: name, Seed: seed, LevelName: levelName, GameType: gameMode, Difficulty: difficulty,
		SpawnX: spawnX, SpawnY: spawnY, SpawnZ: spawnZ, Time: w.TotalTime(), LastPlayed: time.Now().Unix(),
	}
}

func (w *World) Save(dir string) error {
	w.saveMu.Lock()
	defer w.saveMu.Unlock()
	if err := w.StorageError(); err != nil {
		return fmt.Errorf("refusing to save world with damaged LevelDB data: %w", err)
	}
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	w.mu.Lock()
	snapshots := make(map[[2]int32]chunkDiskSnapshot, len(w.pending)+len(w.chunks))
	loaded := make(map[[2]int32]*Chunk, len(w.chunks))
	states := make(map[[2]int32]ChunkLifecycle, len(w.states))
	persisted := make(map[[2]int32]bool, len(w.persisted))
	for k, v := range w.states {
		states[k] = v
	}
	for k, v := range w.persisted {
		persisted[k] = v
	}
	for key, snap := range w.pending {
		snapshots[key] = snap
	}
	for key, c := range w.chunks {
		loaded[key] = c
		c.mu.Lock()
		need := !w.persisted[key] || c.dirtyChunk
		c.mu.Unlock()
		if need {
			snapshots[key] = snapshotChunk(c, w.states[key])
		}
	}
	db := w.disk
	levelDatBase := append([]byte(nil), w.levelDatBase...)
	w.mu.Unlock()

	for key := range w.blockEntityChunkKeys() {
		if _, ok := snapshots[key]; ok {
			continue
		}
		if c := loaded[key]; c != nil {
			snapshots[key] = snapshotChunk(c, states[key])
			continue
		}
		if persisted[key] && db != nil {
			c, err := loadChunkFromLevelDB(db, key[0], key[1], states[key])
			if err != nil {
				return fmt.Errorf("load block-entity chunk %d:%d for save: %w", key[0], key[1], err)
			}
			if c != nil {
				snapshots[key] = snapshotChunk(c, states[key])
			}
		}
	}

	dbDir := filepath.Join(dir, "db")
	var newDB *levelDBSnapshot
	if db == nil {

		entries, err := w.mergeWorldLevelDB(nil, snapshots)
		if err != nil {
			return fmt.Errorf("build initial LevelDB snapshot: %w", err)
		}
		if err := writeLevelDBDirectory(dbDir, entries); err != nil {
			return fmt.Errorf("write initial LevelDB: %w", err)
		}
		newDB, err = openLevelDBSnapshot(dbDir)
		if err != nil {
			return fmt.Errorf("re-open written LevelDB: %w", err)
		}
	} else {
		var ops []levelDBOp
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
		for _, key := range keys {
			chunkOps, err := w.chunkSnapshotOps(db, snapshots[key])
			if err != nil {
				return err
			}
			ops = append(ops, chunkOps...)
		}

		w.mu.Lock()
		if w.storageErr != nil {
			err := w.storageErr
			w.mu.Unlock()
			return fmt.Errorf("refusing unsafe save: %w", err)
		}
		if err := db.Append(ops); err != nil {
			w.mu.Unlock()
			return fmt.Errorf("append LevelDB WAL: %w", err)
		}
		needsCompact := db.WALSize() >= 32*1024*1024
		w.mu.Unlock()

		newDB = db
		if needsCompact {
			stagedDir, err := db.PrepareCompact()
			if err != nil {
				return fmt.Errorf("prepare LevelDB compaction: %w", err)
			}
			w.mu.Lock()
			if w.storageErr != nil {
				err := w.storageErr
				w.mu.Unlock()
				_ = os.RemoveAll(stagedDir)
				return fmt.Errorf("refusing unsafe compact: %w", err)
			}
			compacted, err := db.CommitCompact(stagedDir)
			if err != nil {
				w.mu.Unlock()
				return fmt.Errorf("commit LevelDB compaction: %w", err)
			}
			newDB = compacted
			w.disk = newDB
			w.mu.Unlock()
		}
	}

	writtenLevelDat, err := writeLevelDat(dir, w.storageMetadata(dir), levelDatBase)
	if err != nil {
		return err
	}

	w.mu.Lock()
	w.disk = newDB
	w.levelDatBase = append(w.levelDatBase[:0], writtenLevelDat...)
	if w.persisted == nil {
		w.persisted = make(map[[2]int32]bool)
	}
	for key, snap := range snapshots {
		w.persisted[key] = true
		delete(w.pending, key)
		if c := w.chunks[key]; c != nil {
			c.mu.Lock()
			if c.revision == snap.Revision {
				c.dirtyChunk = false
				st := w.states[key]
				st.Dirty = false
				w.states[key] = st
			}
			c.mu.Unlock()
		}
	}

	for pos, packed := range w.dirty {
		key := [2]int32{pos[0] >> 4, pos[2] >> 4}
		snap, ok := snapshots[key]
		if !ok {
			continue
		}
		if saved, ok := snapshotPackedBlock(snap, pos[0], pos[1], pos[2]); ok && saved == packed {
			delete(w.dirty, pos)
		}
	}
	w.mu.Unlock()
	return nil
}

func (w *World) Load(dir string) error {
	levelPath := filepath.Join(dir, "level.dat")
	if _, err := os.Stat(levelPath); err != nil {
		if !os.IsNotExist(err) {
			return err
		}
		entries, dirErr := os.ReadDir(dir)
		if dirErr == nil && len(entries) != 0 {
			return fmt.Errorf("incomplete world directory %s: level.dat is missing", dir)
		}
		if dirErr != nil && !os.IsNotExist(dirErr) {
			return dirErr
		}
		return nil
	}

	rawLevelDat, err := os.ReadFile(levelPath)
	if err != nil {
		return err
	}
	meta, err := unmarshalLevelDat(rawLevelDat)
	if err != nil {
		return err
	}
	if meta.StorageVersion > 5 {
		return fmt.Errorf("world StorageVersion %d is newer than MCPE 1.1.5 storage version 5", meta.StorageVersion)
	}
	if meta.NetworkVersion > 113 {
		return fmt.Errorf("world NetworkVersion %d is newer than protocol 113", meta.NetworkVersion)
	}
	switch meta.GeneratorName {
	case "normal", "flat":
	case "limited":
		return fmt.Errorf("limited MCPE worlds (Generator=0) are not supported yet")
	default:
		return fmt.Errorf("unknown world generator %d/%q", meta.GeneratorID, meta.GeneratorName)
	}

	dbDir := filepath.Join(dir, "db")
	if _, err := os.Stat(dbDir); err != nil {
		return fmt.Errorf("world LevelDB missing: %w", err)
	}

	db, err := openLevelDBSnapshotFast(dbDir)
	if err != nil {
		return fmt.Errorf("open world LevelDB: %w", err)
	}

	curGen, _, _ := w.GeneratorInfo()
	if curGen == "nether" {
		w.SetGenerator(NewGenerator("nether", meta.Seed))
	} else if meta.GeneratorName == "flat" {
		layers, err := readVanillaFlatLayers(db)
		if err != nil {
			return fmt.Errorf("read flat-world layers: %w", err)
		}
		w.SetGenerator(NewImportedFlatGenerator(meta.Seed, layers))
	} else {
		w.SetGenerator(NewGenerator("normal", meta.Seed))
	}
	states, persisted, chestsIn, furnacesIn, bedsIn, signsIn, containersIn, spawnersIn, err := loadWorldLevelDBState(db)
	if err != nil {
		return fmt.Errorf("read world LevelDB: %w", err)
	}

	w.mu.Lock()
	w.states = states
	w.persisted = persisted
	w.pending = make(map[[2]int32]chunkDiskSnapshot)
	w.dirty = make(map[[3]int32]int32)
	w.chunks = make(map[[2]int32]*Chunk)
	w.populating = make(map[[2]int32]bool)
	w.disk = db
	w.storageErr = nil
	w.levelDatBase = append([]byte(nil), rawLevelDat...)
	if !w.metadataConfigured {
		w.levelName = meta.LevelName
		w.gameMode = meta.GameType
		w.difficulty = meta.Difficulty
	}
	w.spawnX, w.spawnY, w.spawnZ = meta.SpawnX, meta.SpawnY, meta.SpawnZ
	w.hasSpawn = true
	w.mu.Unlock()
	w.SetTotalTime(meta.Time)

	w.restoreChests(chestsIn)
	w.loadChestPairRecords(chestsIn)
	w.restoreFurnaces(furnacesIn)
	w.restoreContainers(containersIn)
	w.restoreBedColours(bedsIn)
	w.restoreSigns(signsIn)
	w.restoreSpawners(spawnersIn)
	logger.Info("%s", lang.T("server.world_loaded", filepath.Base(dir)))
	return nil
}

func (w *World) PutMetaRecord(dir, key string, val []byte) error {
	if key == "" {
		return fmt.Errorf("empty metadata key")
	}
	w.saveMu.Lock()
	defer w.saveMu.Unlock()
	if err := w.StorageError(); err != nil {
		return err
	}
	dbDir := filepath.Join(dir, "db")
	absDBDir, _ := filepath.Abs(dbDir)

	w.mu.Lock()
	db := w.disk
	if db != nil {
		if existingAbs, err := filepath.Abs(db.dir); err != nil || existingAbs != absDBDir {
			db = nil
		}
	}
	w.mu.Unlock()

	if db == nil {
		if opened, err := openLevelDBSnapshot(dbDir); err == nil {
			db = opened
			w.mu.Lock()
			w.disk = db
			w.mu.Unlock()
		} else if errors.Is(err, os.ErrNotExist) {
			if err := os.MkdirAll(dir, 0755); err != nil {
				return err
			}
			if err := writeLevelDBDirectory(dbDir, []levelDBKV{{Key: []byte(key), Value: append([]byte(nil), val...)}}); err != nil {
				return err
			}
			if opened, openErr := openLevelDBSnapshot(dbDir); openErr == nil {
				w.mu.Lock()
				w.disk = opened
				w.mu.Unlock()
			}
			return nil
		} else {
			return err
		}
	}
	return db.Append([]levelDBOp{{Key: []byte(key), Value: append([]byte(nil), val...)}})
}

func (w *World) GetMetaRecord(dir, key string) ([]byte, bool, error) {
	if key == "" {
		return nil, false, nil
	}
	dbDir := filepath.Join(dir, "db")
	absDBDir, _ := filepath.Abs(dbDir)

	w.mu.Lock()
	db := w.disk
	if db != nil {
		if existingAbs, err := filepath.Abs(db.dir); err != nil || existingAbs != absDBDir {
			db = nil
		}
	}
	w.mu.Unlock()

	if db == nil {
		opened, err := openLevelDBSnapshot(dbDir)
		if err != nil {
			if errors.Is(err, os.ErrNotExist) {
				return nil, false, nil
			}
			return nil, false, err
		}
		db = opened
		w.mu.Lock()
		w.disk = db
		w.mu.Unlock()
	}
	return db.Get([]byte(key))
}
