//   _____            _             _____
//  / ____|          | |           / ____|
// | |     ___  _ __ | |_ _ __ ___| |     __ _ _ __ _ __ ___
// | |    / _ \| '_ \| __| '__/ _ \ |    / _` | '__| '__/ _ \
// | |___| (_) | | | | |_| | | (_) | |___| (_| | |  | | | (_) |
//  \_____\___/|_| |_|\__|_|  \___/ \_____\__,_|_|  |_|  \___/
// author: vk.com/kamacyta

package world

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"

	"ControCarro/logger"
)

type ManagedWorld struct {
	Name      string
	Dir       string
	Dimension DimensionID
	World     *World
}

type Manager struct {
	mu      sync.RWMutex
	worlds  map[string]*ManagedWorld
	primary string
}

func NewManager() *Manager {
	return &Manager{worlds: make(map[string]*ManagedWorld)}
}

func sanitizeWorldName(raw string) string {
	s := strings.TrimSpace(raw)
	s = strings.ReplaceAll(s, "/", "_")
	s = strings.ReplaceAll(s, "\\", "_")
	s = strings.ReplaceAll(s, "..", "_")
	return s
}

func (m *Manager) RegisterPrimary(name, dir string, w *World) *ManagedWorld {
	if w == nil {
		w = Default
	}
	clean := sanitizeWorldName(name)
	if clean == "" {
		clean = "world"
	}
	mw := &ManagedWorld{
		Name:      clean,
		Dir:       dir,
		Dimension: DimensionOverworld,
		World:     w,
	}
	m.mu.Lock()
	m.worlds[strings.ToLower(clean)] = mw
	m.primary = strings.ToLower(clean)
	m.mu.Unlock()
	Dimensions.Register(DimensionOverworld, clean, w)
	return mw
}

func (m *Manager) Get(name string) (*ManagedWorld, bool) {
	if m == nil {
		return nil, false
	}
	m.mu.RLock()
	mw, ok := m.worlds[strings.ToLower(strings.TrimSpace(name))]
	m.mu.RUnlock()
	return mw, ok
}

func (m *Manager) Primary() *ManagedWorld {
	if m == nil {
		return nil
	}
	m.mu.RLock()
	mw := m.worlds[m.primary]
	m.mu.RUnlock()
	return mw
}

func (m *Manager) Names() []string {
	if m == nil {
		return nil
	}
	m.mu.RLock()
	primary := m.worlds[m.primary]
	rest := make([]string, 0, len(m.worlds))
	for k, mw := range m.worlds {
		if k == m.primary {
			continue
		}
		rest = append(rest, mw.Name)
	}
	m.mu.RUnlock()
	sort.Strings(rest)
	if primary != nil {
		return append([]string{primary.Name}, rest...)
	}
	return rest
}

func (m *Manager) All() []*ManagedWorld {
	if m == nil {
		return nil
	}
	m.mu.RLock()
	primary := m.worlds[m.primary]
	rest := make([]*ManagedWorld, 0, len(m.worlds))
	for k, mw := range m.worlds {
		if k == m.primary {
			continue
		}
		rest = append(rest, mw)
	}
	m.mu.RUnlock()
	sort.Slice(rest, func(i, j int) bool { return rest[i].Name < rest[j].Name })
	if primary != nil {
		return append([]*ManagedWorld{primary}, rest...)
	}
	return rest
}

func (m *Manager) LoadOrCreate(name, generator string, seed int64) (*ManagedWorld, error) {
	clean := sanitizeWorldName(name)
	if clean == "" || clean == "." {
		return nil, fmt.Errorf("invalid world name %q", name)
	}
	if existing, ok := m.Get(clean); ok {
		return existing, nil
	}

	genName := strings.ToLower(strings.TrimSpace(generator))
	dim := DimensionOverworld
	if genName == "nether" || genName == "hell" {
		dim = DimensionNether
		genName = "nether"
	} else if genName != "flat" {
		genName = "normal"
	}

	dir := filepath.Join("worlds", clean)
	_, statErr := os.Stat(filepath.Join(dir, "level.dat"))
	isNew := os.IsNotExist(statErr)

	w := NewWithGenerator(NewGenerator(genName, seed))
	w.ConfigureMetadata(clean, 0, 1)
	if err := w.Load(dir); err != nil {
		return nil, err
	}
	if isNew {
		if dim == DimensionNether {
			sx, sy, sz := w.FindSafeNetherSpawn(0, 0, 16)
			w.SetSpawn(sx, sy, sz)
		} else {
			sx, sy, sz := w.FindSafeSpawn(0, 0, 24)
			w.SetSpawn(sx, sy, sz)
		}
		if err := w.Save(dir); err != nil {
			return nil, err
		}
		logger.Debug("Created world %q (generator=%s, dim=%d, seed=%d)", clean, genName, dim, seed)
	} else {
		logger.Debug("Loaded world %q (dim=%d)", clean, dim)
	}

	mw := &ManagedWorld{
		Name:      clean,
		Dir:       dir,
		Dimension: dim,
		World:     w,
	}
	m.mu.Lock()
	m.worlds[strings.ToLower(clean)] = mw
	m.mu.Unlock()
	if dim == DimensionNether {
		Dimensions.Register(DimensionNether, clean, w)
	}
	return mw, nil
}

func (m *Manager) SaveAll() error {
	var firstErr error
	for _, mw := range m.All() {
		if mw == nil || mw.World == nil || mw.Dir == "" {
			continue
		}
		if err := mw.World.Save(mw.Dir); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	return firstErr
}

var Worlds = NewManager()
