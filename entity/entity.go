//   _____            _             _____
//  / ____|          | |           / ____|
// | |     ___  _ __ | |_ _ __ ___| |     __ _ _ __ _ __ ___
// | |    / _ \| '_ \| __| '__/ _ \ |    / _` | '__| '__/ _ \
// | |___| (_) | | | | |_| | | (_) | |___| (_| | |  | | | (_) |
//  \_____\___/|_| |_|\__|_|  \___/ \_____\__,_|_|  |_|  \___/
// author: vk.com/kamacyta

package entity

import "sync"

type Kind uint8

const (
	KindPlayer Kind = iota + 1
	KindItem
	KindProjectile
	KindFallingBlock
	KindExperience
	KindMob
	KindOther
)

type Vec3 struct{ X, Y, Z float32 }

type Entity struct {
	ID       int32
	Kind     Kind
	Position Vec3
	Motion   Vec3
	Alive    bool
}

type Base struct {
	ID         int32
	Kind       Kind
	X, Y, Z    float32
	VX, VY, VZ float32
	Alive      bool
}

type Manager struct {
	mu    sync.RWMutex
	next  int32
	items map[int32]Entity
}

func NewManager(start int32) *Manager { return &Manager{next: start, items: make(map[int32]Entity)} }

func (m *Manager) RegisterFixed(e Entity) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, exists := m.items[e.ID]; exists {
		return false
	}
	if !e.Alive {
		e.Alive = true
	}
	m.items[e.ID] = e
	if e.ID > m.next {
		m.next = e.ID
	}
	return true
}

func (m *Manager) Spawn(kind Kind, pos Vec3) Entity {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.next++
	e := Entity{ID: m.next, Kind: kind, Position: pos, Alive: true}
	m.items[e.ID] = e
	return e
}

func (m *Manager) Update(id int32, fn func(*Entity)) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	e, ok := m.items[id]
	if !ok {
		return false
	}
	fn(&e)
	m.items[id] = e
	return true
}

func (m *Manager) Get(id int32) (Entity, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	e, ok := m.items[id]
	return e, ok
}

func (m *Manager) Remove(id int32) (Entity, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	e, ok := m.items[id]
	if ok {
		delete(m.items, id)
	}
	return e, ok
}

func (m *Manager) Snapshot() []Entity {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]Entity, 0, len(m.items))
	for _, e := range m.items {
		out = append(out, e)
	}
	return out
}
