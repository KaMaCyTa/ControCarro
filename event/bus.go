//   _____            _             _____
//  / ____|          | |           / ____|
// | |     ___  _ __ | |_ _ __ ___| |     __ _ _ __ _ __ ___
// | |    / _ \| '_ \| __| '__/ _ \ |    / _` | '__| '__/ _ \
// | |___| (_) | | | | |_| | | (_) | |___| (_| | |  | | | (_) |
//  \_____\___/|_| |_|\__|_|  \___/ \_____\__,_|_|  |_|  \___/
// author: vk.com/kamacyta

package event

import (
	"ControCarro/api/types"
	"sync"
)

type Cancellable struct{ cancelled bool }

func (c *Cancellable) Cancel()             { c.cancelled = true }
func (c *Cancellable) SetCancelled(v bool) { c.cancelled = v }
func (c *Cancellable) Cancelled() bool     { return c.cancelled }

type PlayerJoinEvent struct {
	Player types.Player
}

type PlayerQuitEvent struct {
	Player types.Player
	Reason string
}

type PlayerChatEvent struct {
	Cancellable
	Player  types.Player
	Message string
}

func (e *PlayerChatEvent) SetMessage(v string) { e.Message = v }

type CommandPreprocessEvent struct {
	Cancellable
	Player  types.Player
	Command string
}

func (e *CommandPreprocessEvent) SetCommand(v string) { e.Command = v }

type BlockBreakEvent struct {
	Cancellable
	Player types.Player
	Block  types.BlockSnapshot
}

type BlockPlaceEvent struct {
	Cancellable
	Player types.Player
	Block  types.BlockSnapshot
}

type PlayerMoveEvent struct {
	Cancellable
	Player types.Player
	From   types.Vec3
	To     types.Vec3
}

type PlayerDamageEvent struct {
	Cancellable
	Player types.Player
	Cause  string
	Amount float32
}

func (e *PlayerDamageEvent) SetAmount(v float32) { e.Amount = v }

type PlayerDeathEvent struct {
	Player        types.Player
	Message       string
	KeepInventory bool
}

func (e *PlayerDeathEvent) SetMessage(v string) { e.Message = v }

type EntityExplodeEvent struct {
	Cancellable
	X, Y, Z     float32
	Radius      float32
	BreakBlocks bool
}

type WeatherChangeEvent struct {
	Cancellable
	From string
	To   string
}

type MobSpawnEvent struct {
	Cancellable
	EntityID int32
	Species  int32
	X, Y, Z  float32
	Baby     bool
}

type MobDeathEvent struct {
	EntityID int32
	Species  int32
	X, Y, Z  float32
}

type PlayerJoinHandler func(*PlayerJoinEvent)
type PlayerQuitHandler func(*PlayerQuitEvent)
type PlayerChatHandler func(*PlayerChatEvent)
type PlayerMoveHandler func(*PlayerMoveEvent)
type PlayerDamageHandler func(*PlayerDamageEvent)
type PlayerDeathHandler func(*PlayerDeathEvent)
type BlockBreakHandler func(*BlockBreakEvent)
type BlockPlaceHandler func(*BlockPlaceEvent)
type CommandPreprocessHandler func(*CommandPreprocessEvent)
type EntityExplodeHandler func(*EntityExplodeEvent)
type WeatherChangeHandler func(*WeatherChangeEvent)
type MobSpawnHandler func(*MobSpawnEvent)
type MobDeathHandler func(*MobDeathEvent)

type EventBus struct {
	mu                sync.RWMutex
	join              map[uint64]PlayerJoinHandler
	quit              map[uint64]PlayerQuitHandler
	chat              map[uint64]PlayerChatHandler
	move              map[uint64]PlayerMoveHandler
	damage            map[uint64]PlayerDamageHandler
	death             map[uint64]PlayerDeathHandler
	blockBreak        map[uint64]BlockBreakHandler
	blockPlace        map[uint64]BlockPlaceHandler
	commandPreprocess map[uint64]CommandPreprocessHandler
	explode           map[uint64]EntityExplodeHandler
	weather           map[uint64]WeatherChangeHandler
	mobSpawn          map[uint64]MobSpawnHandler
	mobDeath          map[uint64]MobDeathHandler
	preLogin          map[uint64]PlayerPreLoginHandler
	respawn           map[uint64]PlayerRespawnHandler
	interact          map[uint64]PlayerInteractHandler
	dropItem          map[uint64]PlayerDropItemHandler
	pickupItem        map[uint64]PlayerPickupItemHandler
	consume           map[uint64]PlayerConsumeHandler
	worldChange       map[uint64]PlayerWorldChangeHandler
	entityDamage      map[uint64]EntityDamageByEntityHandler
	containerOpen     map[uint64]ContainerOpenHandler
	containerClose    map[uint64]ContainerCloseHandler
	signChange        map[uint64]SignChangeHandler
	projectileHit     map[uint64]ProjectileHitHandler
	npcInteract       map[uint64]NPCInteractHandler
	nextID            uint64
	onPanic           func(interface{})
}

func NewEventBus() *EventBus {
	return &EventBus{
		join:              make(map[uint64]PlayerJoinHandler),
		quit:              make(map[uint64]PlayerQuitHandler),
		chat:              make(map[uint64]PlayerChatHandler),
		move:              make(map[uint64]PlayerMoveHandler),
		damage:            make(map[uint64]PlayerDamageHandler),
		death:             make(map[uint64]PlayerDeathHandler),
		blockBreak:        make(map[uint64]BlockBreakHandler),
		blockPlace:        make(map[uint64]BlockPlaceHandler),
		commandPreprocess: make(map[uint64]CommandPreprocessHandler),
		explode:           make(map[uint64]EntityExplodeHandler),
		weather:           make(map[uint64]WeatherChangeHandler),
		mobSpawn:          make(map[uint64]MobSpawnHandler),
		mobDeath:          make(map[uint64]MobDeathHandler),
		preLogin:          make(map[uint64]PlayerPreLoginHandler),
		respawn:           make(map[uint64]PlayerRespawnHandler),
		interact:          make(map[uint64]PlayerInteractHandler),
		dropItem:          make(map[uint64]PlayerDropItemHandler),
		pickupItem:        make(map[uint64]PlayerPickupItemHandler),
		consume:           make(map[uint64]PlayerConsumeHandler),
		worldChange:       make(map[uint64]PlayerWorldChangeHandler),
		entityDamage:      make(map[uint64]EntityDamageByEntityHandler),
		containerOpen:     make(map[uint64]ContainerOpenHandler),
		containerClose:    make(map[uint64]ContainerCloseHandler),
		signChange:        make(map[uint64]SignChangeHandler),
		projectileHit:     make(map[uint64]ProjectileHitHandler),
		npcInteract:       make(map[uint64]NPCInteractHandler),
	}
}

func (b *EventBus) SetPanicHandler(fn func(interface{})) {
	b.mu.Lock()
	b.onPanic = fn
	b.mu.Unlock()
}

func callEventHandler(onPanic func(interface{}), fn func()) {
	defer func() {
		if r := recover(); r != nil && onPanic != nil {
			onPanic(r)
		}
	}()
	fn()
}

func (b *EventBus) PlayerJoin(handler PlayerJoinHandler) func() {
	if handler == nil {
		return func() {}
	}
	b.mu.Lock()
	b.nextID++
	id := b.nextID
	b.join[id] = handler
	b.mu.Unlock()
	return func() {
		b.mu.Lock()
		delete(b.join, id)
		b.mu.Unlock()
	}
}

func (b *EventBus) BlockBreak(handler BlockBreakHandler) func() {
	if handler == nil {
		return func() {}
	}
	b.mu.Lock()
	b.nextID++
	id := b.nextID
	b.blockBreak[id] = handler
	b.mu.Unlock()
	return func() {
		b.mu.Lock()
		delete(b.blockBreak, id)
		b.mu.Unlock()
	}
}

func (b *EventBus) CommandPreprocess(handler CommandPreprocessHandler) func() {
	if handler == nil {
		return func() {}
	}
	b.mu.Lock()
	b.nextID++
	id := b.nextID
	b.commandPreprocess[id] = handler
	b.mu.Unlock()
	return func() {
		b.mu.Lock()
		delete(b.commandPreprocess, id)
		b.mu.Unlock()
	}
}

func (b *EventBus) EmitPlayerJoin(event *PlayerJoinEvent) {
	b.mu.RLock()
	handlers := make([]PlayerJoinHandler, 0, len(b.join))
	for _, h := range b.join {
		handlers = append(handlers, h)
	}
	onPanic := b.onPanic
	b.mu.RUnlock()
	for _, h := range handlers {
		h := h
		callEventHandler(onPanic, func() { h(event) })
	}
}

func (b *EventBus) EmitBlockBreak(event *BlockBreakEvent) {
	b.mu.RLock()
	handlers := make([]BlockBreakHandler, 0, len(b.blockBreak))
	for _, h := range b.blockBreak {
		handlers = append(handlers, h)
	}
	onPanic := b.onPanic
	b.mu.RUnlock()
	for _, h := range handlers {
		h := h
		callEventHandler(onPanic, func() { h(event) })
	}
}

func (b *EventBus) PlayerQuit(handler PlayerQuitHandler) func() {
	if handler == nil {
		return func() {}
	}
	b.mu.Lock()
	b.nextID++
	id := b.nextID
	b.quit[id] = handler
	b.mu.Unlock()
	return func() {
		b.mu.Lock()
		delete(b.quit, id)
		b.mu.Unlock()
	}
}

func (b *EventBus) PlayerChat(handler PlayerChatHandler) func() {
	if handler == nil {
		return func() {}
	}
	b.mu.Lock()
	b.nextID++
	id := b.nextID
	b.chat[id] = handler
	b.mu.Unlock()
	return func() {
		b.mu.Lock()
		delete(b.chat, id)
		b.mu.Unlock()
	}
}

func (b *EventBus) BlockPlace(handler BlockPlaceHandler) func() {
	if handler == nil {
		return func() {}
	}
	b.mu.Lock()
	b.nextID++
	id := b.nextID
	b.blockPlace[id] = handler
	b.mu.Unlock()
	return func() {
		b.mu.Lock()
		delete(b.blockPlace, id)
		b.mu.Unlock()
	}
}

func (b *EventBus) EmitPlayerQuit(event *PlayerQuitEvent) {
	b.mu.RLock()
	handlers := make([]PlayerQuitHandler, 0, len(b.quit))
	for _, h := range b.quit {
		handlers = append(handlers, h)
	}
	onPanic := b.onPanic
	b.mu.RUnlock()
	for _, h := range handlers {
		h := h
		callEventHandler(onPanic, func() { h(event) })
	}
}

func (b *EventBus) EmitPlayerChat(event *PlayerChatEvent) {
	b.mu.RLock()
	handlers := make([]PlayerChatHandler, 0, len(b.chat))
	for _, h := range b.chat {
		handlers = append(handlers, h)
	}
	onPanic := b.onPanic
	b.mu.RUnlock()
	for _, h := range handlers {
		h := h
		callEventHandler(onPanic, func() { h(event) })
	}
}

func (b *EventBus) EmitBlockPlace(event *BlockPlaceEvent) {
	b.mu.RLock()
	handlers := make([]BlockPlaceHandler, 0, len(b.blockPlace))
	for _, h := range b.blockPlace {
		handlers = append(handlers, h)
	}
	onPanic := b.onPanic
	b.mu.RUnlock()
	for _, h := range handlers {
		h := h
		callEventHandler(onPanic, func() { h(event) })
	}
}

func (b *EventBus) EmitCommandPreprocess(event *CommandPreprocessEvent) {
	b.mu.RLock()
	handlers := make([]CommandPreprocessHandler, 0, len(b.commandPreprocess))
	for _, h := range b.commandPreprocess {
		handlers = append(handlers, h)
	}
	onPanic := b.onPanic
	b.mu.RUnlock()
	for _, h := range handlers {
		h := h
		callEventHandler(onPanic, func() { h(event) })
	}
}

func (b *EventBus) PlayerMove(handler PlayerMoveHandler) func() {
	if handler == nil {
		return func() {}
	}
	b.mu.Lock()
	b.nextID++
	id := b.nextID
	b.move[id] = handler
	b.mu.Unlock()
	return func() { b.mu.Lock(); delete(b.move, id); b.mu.Unlock() }
}

func (b *EventBus) EmitPlayerMove(event *PlayerMoveEvent) {
	b.mu.RLock()
	if len(b.move) == 0 {
		b.mu.RUnlock()
		return
	}
	handlers := make([]PlayerMoveHandler, 0, len(b.move))
	for _, h := range b.move {
		handlers = append(handlers, h)
	}
	onPanic := b.onPanic
	b.mu.RUnlock()
	for _, h := range handlers {
		h := h
		callEventHandler(onPanic, func() { h(event) })
	}
}

func (b *EventBus) PlayerDamage(handler PlayerDamageHandler) func() {
	if handler == nil {
		return func() {}
	}
	b.mu.Lock()
	b.nextID++
	id := b.nextID
	b.damage[id] = handler
	b.mu.Unlock()
	return func() { b.mu.Lock(); delete(b.damage, id); b.mu.Unlock() }
}

func (b *EventBus) EmitPlayerDamage(event *PlayerDamageEvent) {
	b.mu.RLock()
	if len(b.damage) == 0 {
		b.mu.RUnlock()
		return
	}
	handlers := make([]PlayerDamageHandler, 0, len(b.damage))
	for _, h := range b.damage {
		handlers = append(handlers, h)
	}
	onPanic := b.onPanic
	b.mu.RUnlock()
	for _, h := range handlers {
		h := h
		callEventHandler(onPanic, func() { h(event) })
	}
}

func (b *EventBus) PlayerDeath(handler PlayerDeathHandler) func() {
	if handler == nil {
		return func() {}
	}
	b.mu.Lock()
	b.nextID++
	id := b.nextID
	b.death[id] = handler
	b.mu.Unlock()
	return func() { b.mu.Lock(); delete(b.death, id); b.mu.Unlock() }
}

func (b *EventBus) EmitPlayerDeath(event *PlayerDeathEvent) {
	b.mu.RLock()
	if len(b.death) == 0 {
		b.mu.RUnlock()
		return
	}
	handlers := make([]PlayerDeathHandler, 0, len(b.death))
	for _, h := range b.death {
		handlers = append(handlers, h)
	}
	onPanic := b.onPanic
	b.mu.RUnlock()
	for _, h := range handlers {
		h := h
		callEventHandler(onPanic, func() { h(event) })
	}
}

func (b *EventBus) EntityExplode(handler EntityExplodeHandler) func() {
	if handler == nil {
		return func() {}
	}
	b.mu.Lock()
	b.nextID++
	id := b.nextID
	b.explode[id] = handler
	b.mu.Unlock()
	return func() { b.mu.Lock(); delete(b.explode, id); b.mu.Unlock() }
}

func (b *EventBus) EmitEntityExplode(event *EntityExplodeEvent) {
	b.mu.RLock()
	if len(b.explode) == 0 {
		b.mu.RUnlock()
		return
	}
	handlers := make([]EntityExplodeHandler, 0, len(b.explode))
	for _, h := range b.explode {
		handlers = append(handlers, h)
	}
	onPanic := b.onPanic
	b.mu.RUnlock()
	for _, h := range handlers {
		h := h
		callEventHandler(onPanic, func() { h(event) })
	}
}

func (b *EventBus) WeatherChange(handler WeatherChangeHandler) func() {
	if handler == nil {
		return func() {}
	}
	b.mu.Lock()
	b.nextID++
	id := b.nextID
	b.weather[id] = handler
	b.mu.Unlock()
	return func() { b.mu.Lock(); delete(b.weather, id); b.mu.Unlock() }
}

func (b *EventBus) EmitWeatherChange(event *WeatherChangeEvent) {
	b.mu.RLock()
	if len(b.weather) == 0 {
		b.mu.RUnlock()
		return
	}
	handlers := make([]WeatherChangeHandler, 0, len(b.weather))
	for _, h := range b.weather {
		handlers = append(handlers, h)
	}
	onPanic := b.onPanic
	b.mu.RUnlock()
	for _, h := range handlers {
		h := h
		callEventHandler(onPanic, func() { h(event) })
	}
}

func (b *EventBus) MobSpawn(handler MobSpawnHandler) func() {
	if handler == nil {
		return func() {}
	}
	b.mu.Lock()
	b.nextID++
	id := b.nextID
	b.mobSpawn[id] = handler
	b.mu.Unlock()
	return func() { b.mu.Lock(); delete(b.mobSpawn, id); b.mu.Unlock() }
}

func (b *EventBus) EmitMobSpawn(event *MobSpawnEvent) {
	b.mu.RLock()
	if len(b.mobSpawn) == 0 {
		b.mu.RUnlock()
		return
	}
	handlers := make([]MobSpawnHandler, 0, len(b.mobSpawn))
	for _, h := range b.mobSpawn {
		handlers = append(handlers, h)
	}
	onPanic := b.onPanic
	b.mu.RUnlock()
	for _, h := range handlers {
		h := h
		callEventHandler(onPanic, func() { h(event) })
	}
}

func (b *EventBus) MobDeath(handler MobDeathHandler) func() {
	if handler == nil {
		return func() {}
	}
	b.mu.Lock()
	b.nextID++
	id := b.nextID
	b.mobDeath[id] = handler
	b.mu.Unlock()
	return func() { b.mu.Lock(); delete(b.mobDeath, id); b.mu.Unlock() }
}

func (b *EventBus) EmitMobDeath(event *MobDeathEvent) {
	b.mu.RLock()
	if len(b.mobDeath) == 0 {
		b.mu.RUnlock()
		return
	}
	handlers := make([]MobDeathHandler, 0, len(b.mobDeath))
	for _, h := range b.mobDeath {
		handlers = append(handlers, h)
	}
	onPanic := b.onPanic
	b.mu.RUnlock()
	for _, h := range handlers {
		h := h
		callEventHandler(onPanic, func() { h(event) })
	}
}
