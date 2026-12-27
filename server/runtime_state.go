//   _____            _             _____
//  / ____|          | |           / ____|
// | |     ___  _ __ | |_ _ __ ___| |     __ _ _ __ _ __ ___
// | |    / _ \| '_ \| __| '__/ _ \ |    / _` | '__| '__/ _ \
// | |___| (_) | | | | |_| | | (_) | |___| (_| | |  | | | (_) |
//  \_____\___/|_| |_|\__|_|  \___/ \_____\__,_|_|  |_|  \___/
// author: vk.com/kamacyta

package server

import (
	"sync"

	ccentity "ControCarro/entity"
)

type worldRuntime struct {
	nextDropEntityID int32
	nextFallingID    int32

	dropsMu sync.Mutex
	drops   map[int32]*DroppedEntity

	xpOrbsMu sync.Mutex
	xpOrbs   map[int32]*xpOrb

	fallingMu sync.Mutex
	falling   map[int32]*fallingBlock

	projectilesMu sync.Mutex
	arrows        map[int32]*ccentity.Arrow
	simple        map[int32]*simpleProjectile

	soundMu    sync.Mutex
	blockSound map[[3]int32]int64
	hitSound   map[[3]int32]int64

	signEditorsMu sync.Mutex
	signEditors   map[[3]int32]signEditPermit

	weatherMu    sync.Mutex
	weather      WeatherKind
	weatherTicks int32

	tntMu sync.Mutex
	tnts  map[int32]*primedTNT

	cauldronMu     sync.Mutex
	cauldronColors map[[3]int32]int32

	redstoneMu  sync.Mutex
	notePitch   map[[3]int32]int32
	notePowered map[[3]int32]bool

	rulesMu   sync.RWMutex
	gameRules map[string]bool
}

func newWorldRuntime() *worldRuntime {
	return &worldRuntime{
		nextDropEntityID: 100000,
		nextFallingID:    fallingBaseEntityID,
		drops:            make(map[int32]*DroppedEntity),
		xpOrbs:           make(map[int32]*xpOrb),
		falling:          make(map[int32]*fallingBlock),
		arrows:           make(map[int32]*ccentity.Arrow),
		simple:           make(map[int32]*simpleProjectile),
		blockSound:       make(map[[3]int32]int64),
		hitSound:         make(map[[3]int32]int64),
		signEditors:      make(map[[3]int32]signEditPermit),
		tnts:             make(map[int32]*primedTNT),
		cauldronColors:   make(map[[3]int32]int32),
		notePitch:        make(map[[3]int32]int32),
		notePowered:      make(map[[3]int32]bool),
		gameRules:        defaultGameRules(),
	}
}

func (l *Engine) rtState() *worldRuntime {
	l.rtMu.Lock()
	if l.rt == nil {
		l.rt = newWorldRuntime()
	}
	rt := l.rt
	l.rtMu.Unlock()
	return rt
}

func (l *Engine) dropCount() int {
	rt := l.rtState()
	rt.dropsMu.Lock()
	defer rt.dropsMu.Unlock()
	return len(rt.drops)
}

func (l *Engine) fallingCount() int {
	rt := l.rtState()
	rt.fallingMu.Lock()
	defer rt.fallingMu.Unlock()
	return len(rt.falling)
}
