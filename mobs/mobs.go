//   _____            _             _____
//  / ____|          | |           / ____|
// | |     ___  _ __ | |_ _ __ ___| |     __ _ _ __ _ __ ___
// | |    / _ \| '_ \| __| '__/ _ \ |    / _` | '__| '__/ _ \
// | |___| (_) | | | | |_| | | (_) | |___| (_| | |  | | | (_) |
//  \_____\___/|_| |_|\__|_|  \___/ \_____\__,_|_|  |_|  \___/
// author: vk.com/kamacyta

package mobs

import (
	"math"
	"math/rand"
	"sync"

	"ControCarro/item"
)

type Species uint32

const (
	Chicken    Species = 10
	Cow        Species = 11
	Pig        Species = 12
	Sheep      Species = 13
	Villager   Species = 15
	Zombie     Species = 32
	Creeper    Species = 33
	Skeleton   Species = 34
	Spider     Species = 35
	Vindicator Species = 57
	Evoker     Species = 104
)

type Definition struct {
	Name          string
	Health        float32
	Speed         float32
	Width, Height float32
	Passive       bool
	Food          int32
	XP            int32
	Stub          bool
}

var definitions = map[Species]Definition{
	Chicken:    {"Chicken", 4, .09, .4, .7, true, 295, 2, false},
	Cow:        {"Cow", 10, .075, .9, 1.4, true, 296, 2, false},
	Pig:        {"Pig", 10, .075, .9, .9, true, 391, 2, false},
	Sheep:      {"Sheep", 8, .075, .9, 1.3, true, 296, 2, false},
	Villager:   {"Villager", 20, 0, .6, 1.95, true, 0, 0, true},
	Zombie:     {"Zombie", 20, .09, .6, 1.8, false, 0, 5, false},
	Skeleton:   {"Skeleton", 20, .095, .6, 1.99, false, 0, 5, false},
	Creeper:    {"Creeper", 20, .08, .6, 1.7, false, 0, 5, false},
	Spider:     {"Spider", 16, .115, 1.4, .9, false, 0, 5, false},
	Vindicator: {"Vindicator", 24, 0, .6, 1.95, true, 0, 5, true},
	Evoker:     {"Evoker", 24, 0, .6, 1.95, true, 0, 10, true},
}

func Info(t Species) (Definition, bool) { d, ok := definitions[t]; return d, ok }
func Valid(t Species) bool              { _, ok := Info(t); return ok }
func IsPassive(t Species) bool          { d, ok := Info(t); return ok && d.Passive }
func IsStub(t Species) bool             { d, ok := Info(t); return ok && d.Stub }

type Mob struct {
	ID                                   int32
	Type                                 Species
	X, Y, Z                              float32
	Yaw, Pitch                           float32
	HeadYaw                              float32 `json:"-"`
	Health                               float32
	Baby, Sheared                        bool
	WoolColor                            byte
	Moving                               bool  `json:"-"`
	Attacking                            bool  `json:"-"`
	AttackPoseTicks                      int32 `json:"-"`
	AgeTicks                             int32
	EggLayTicks                          int32
	LoveTicks, BreedCooldown             int32
	TargetID                             int64
	ManualFuse                           bool `json:"-"`
	AttackCooldown, FuseTicks, FireTicks int32
	WanderX, WanderZ                     float32
	WanderTicks                          int32
	RestTicks                            int32 `json:"-"`
	ScaredTicks                          int32
	AngryTicks                           int32   `json:"-"`
	CourtshipTicks                       int32   `json:"-"`
	KnockbackTicks                       int32   `json:"-"`
	KnockbackX, KnockbackY, KnockbackZ   float32 `json:"-"`
	IdleLookYaw                          float32 `json:"-"`
	IdleLookTicks                        int32   `json:"-"`
	NavX, NavY, NavZ                     float32 `json:"-"`
	NavGoalX, NavGoalZ                   float32 `json:"-"`
	JumpTicks                            int32   `json:"-"`
	NavTicks                             int32   `json:"-"`
	PathRetryTicks                       int32   `json:"-"`
	FallDist                             float32 `json:"-"`
	LeapCooldown                         int32   `json:"-"`
	StrafeDir                            int8    `json:"-"`
	StrafeTicks                          int32   `json:"-"`
	AmbientTicks                         int32   `json:"-"`
	Removed                              bool
}

func (m Mob) MaxHealth() float32 { d, _ := Info(m.Type); return d.Health }
func (m Mob) Living() bool       { return !m.Removed && m.Health > 0 }

func (m Mob) Drops(r *rand.Rand) []item.Stack {
	if m.Baby {
		return nil
	}
	roll := func(n int) int32 { return int32(r.Intn(n)) }
	switch m.Type {
	case Cow:
		meat := int32(363)
		if m.FireTicks > 0 {
			meat = 364
		}
		return []item.Stack{{ID: meat, Count: 1 + roll(3)}, {ID: 334, Count: roll(3)}}
	case Pig:
		meat := int32(319)
		if m.FireTicks > 0 {
			meat = 320
		}
		return []item.Stack{{ID: meat, Count: 1 + roll(3)}}
	case Sheep:
		meat := int32(423)
		if m.FireTicks > 0 {
			meat = 424
		}
		if m.Sheared {
			return []item.Stack{{ID: meat, Count: 1 + roll(2)}}
		}
		return []item.Stack{{ID: 35, Damage: int32(m.WoolColor), Count: 1}, {ID: meat, Count: 1 + roll(2)}}
	case Chicken:
		meat := int32(365)
		if m.FireTicks > 0 {
			meat = 366
		}
		return []item.Stack{{ID: meat, Count: 1}, {ID: 288, Count: roll(3)}}
	case Zombie:
		return []item.Stack{{ID: 367, Count: roll(3)}}
	case Skeleton:
		return []item.Stack{{ID: 262, Count: roll(3)}, {ID: 352, Count: roll(3)}}
	case Creeper:
		return []item.Stack{{ID: 289, Count: roll(3)}}
	case Spider:
		return []item.Stack{{ID: 287, Count: roll(3)}, {ID: 375, Count: roll(2)}}
	}
	return nil
}

type World struct {
	mu    sync.RWMutex
	items map[int32]Mob
}

func NewWorld() *World { return &World{items: make(map[int32]Mob)} }
func (w *World) Add(m Mob) bool {
	if !Valid(m.Type) || m.ID <= 0 {
		return false
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	if len(w.items) >= 256 {
		return false
	}
	if _, exists := w.items[m.ID]; exists {
		return false
	}
	if m.Health <= 0 {
		m.Health = m.MaxHealth()
	}
	w.items[m.ID] = m
	return true
}
func (w *World) Update(id int32, fn func(*Mob)) (Mob, bool) {
	w.mu.Lock()
	defer w.mu.Unlock()
	m, ok := w.items[id]
	if !ok {
		return Mob{}, false
	}
	fn(&m)
	w.items[id] = m
	return m, true
}
func (w *World) Get(id int32) (Mob, bool) {
	w.mu.RLock()
	defer w.mu.RUnlock()
	m, ok := w.items[id]
	return m, ok
}
func (w *World) Remove(id int32) (Mob, bool) {
	w.mu.Lock()
	defer w.mu.Unlock()
	m, ok := w.items[id]
	delete(w.items, id)
	return m, ok
}
func (w *World) Snapshot() []Mob {
	w.mu.RLock()
	defer w.mu.RUnlock()
	result := make([]Mob, 0, len(w.items))
	for _, m := range w.items {
		result = append(result, m)
	}
	return result
}
func (w *World) Len() int { w.mu.RLock(); defer w.mu.RUnlock(); return len(w.items) }
func (w *World) Restore(ms []Mob) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.items = make(map[int32]Mob)
	for _, m := range ms {
		if m.ID > 0 && Valid(m.Type) && m.Living() && len(w.items) < 256 {
			w.items[m.ID] = m
		}
	}
}
func DistSq(m Mob, x, y, z float32) float32 {
	return float32(math.Pow(float64(m.X-x), 2) + math.Pow(float64(m.Y-y), 2) + math.Pow(float64(m.Z-z), 2))
}

func RandomWoolColor(r *rand.Rand) byte {
	n := r.Intn(1000)
	switch {
	case n < 818:
		return 0
	case n < 868:
		return 15
	case n < 918:
		return 7
	case n < 968:
		return 8
	case n < 998:
		return 12
	default:
		return 6
	}
}
