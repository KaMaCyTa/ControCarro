//   _____            _             _____
//  / ____|          | |           / ____|
// | |     ___  _ __ | |_ _ __ ___| |     __ _ _ __ _ __ ___
// | |    / _ \| '_ \| __| '__/ _ \ |    / _` | '__| '__/ _ \
// | |___| (_) | | | | |_| | | (_) | |___| (_| | |  | | | (_) |
//  \_____\___/|_| |_|\__|_|  \___/ \_____\__,_|_|  |_|  \___/
// author: vk.com/kamacyta

package world

import "sync"

type DimensionID int32

const (
	DimensionOverworld DimensionID = 0
	DimensionNether    DimensionID = 1
	DimensionEnd       DimensionID = 2
)

type Dimension struct {
	ID    DimensionID
	Name  string
	World *World
}

type DimensionManager struct {
	mu   sync.RWMutex
	dims map[DimensionID]*Dimension
}

func NewDimensionManager(overworld *World) *DimensionManager {
	m := &DimensionManager{dims: make(map[DimensionID]*Dimension)}
	if overworld != nil {
		m.dims[DimensionOverworld] = &Dimension{ID: DimensionOverworld, Name: "overworld", World: overworld}
	}
	return m
}

func (m *DimensionManager) Get(id DimensionID) (*Dimension, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	d, ok := m.dims[id]
	return d, ok
}

func (m *DimensionManager) Register(id DimensionID, name string, w *World) *Dimension {
	if w == nil {
		return nil
	}
	d := &Dimension{ID: id, Name: name, World: w}
	m.mu.Lock()
	m.dims[id] = d
	m.mu.Unlock()
	return d
}

func (m *DimensionManager) Create(id DimensionID, name, generator string, seed int64) *Dimension {
	return m.Register(id, name, NewWithGenerator(NewGenerator(generator, seed)))
}

func (m *DimensionManager) All() []*Dimension {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]*Dimension, 0, len(m.dims))
	for _, d := range m.dims {
		out = append(out, d)
	}
	return out
}

var Dimensions = NewDimensionManager(Default)
