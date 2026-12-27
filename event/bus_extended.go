//   _____            _             _____
//  / ____|          | |           / ____|
// | |     ___  _ __ | |_ _ __ ___| |     __ _ _ __ _ __ ___
// | |    / _ \| '_ \| __| '__/ _ \ |    / _` | '__| '__/ _ \
// | |___| (_) | | | | |_| | | (_) | |___| (_| | |  | | | (_) |
//  \_____\___/|_| |_|\__|_|  \___/ \_____\__,_|_|  |_|  \___/
// author: vk.com/kamacyta

package event

import "ControCarro/api/types"

type PlayerPreLoginEvent struct {
	Cancellable
	Name        string
	IP          string
	KickMessage string
}

func (e *PlayerPreLoginEvent) SetKickMessage(v string) { e.KickMessage = v }

type PlayerRespawnEvent struct {
	Player   types.Player
	Position types.Vec3
}

type PlayerInteractEvent struct {
	Cancellable
	Player types.Player
	Block  types.BlockSnapshot
	Face   int32
	Item   types.ItemSnapshot
}

type PlayerDropItemEvent struct {
	Cancellable
	Player types.Player
	Item   types.ItemSnapshot
}

type PlayerPickupItemEvent struct {
	Cancellable
	Player types.Player
	Item   types.ItemSnapshot
}

type PlayerConsumeEvent struct {
	Cancellable
	Player types.Player
	Item   types.ItemSnapshot
}

type PlayerWorldChangeEvent struct {
	Cancellable
	Player types.Player
	From   string
	To     string
}

type EntityDamageByEntityEvent struct {
	Cancellable
	AttackerName string
	AttackerEID  int64
	VictimName   string
	VictimEID    int64
	Amount       float32
}

func (e *EntityDamageByEntityEvent) SetAmount(v float32) { e.Amount = v }

type ContainerOpenEvent struct {
	Cancellable
	Player  types.Player
	X, Y, Z int32
	BlockID int32
}

type ContainerCloseEvent struct {
	Player  types.Player
	X, Y, Z int32
	BlockID int32
}

type SignChangeEvent struct {
	Cancellable
	Player  types.Player
	X, Y, Z int32
	Lines   [4]string
}

type NPCInteractEvent struct {
	Cancellable
	Player types.Player
	NPC    types.NPC
}

type NPCInteractHandler func(*NPCInteractEvent)

type ProjectileHitEvent struct {
	ShooterEID int64
	Kind       string
	X, Y, Z    float32
	HitEID     int64
}

type PlayerPreLoginHandler func(*PlayerPreLoginEvent)
type PlayerRespawnHandler func(*PlayerRespawnEvent)
type PlayerInteractHandler func(*PlayerInteractEvent)
type PlayerDropItemHandler func(*PlayerDropItemEvent)
type PlayerPickupItemHandler func(*PlayerPickupItemEvent)
type PlayerConsumeHandler func(*PlayerConsumeEvent)
type PlayerWorldChangeHandler func(*PlayerWorldChangeEvent)
type EntityDamageByEntityHandler func(*EntityDamageByEntityEvent)
type ContainerOpenHandler func(*ContainerOpenEvent)
type ContainerCloseHandler func(*ContainerCloseEvent)
type SignChangeHandler func(*SignChangeEvent)
type ProjectileHitHandler func(*ProjectileHitEvent)

func (b *EventBus) PlayerPreLogin(h PlayerPreLoginHandler) func() {
	if h == nil {
		return func() {}
	}
	b.mu.Lock()
	b.nextID++
	id := b.nextID
	b.preLogin[id] = h
	b.mu.Unlock()
	return func() { b.mu.Lock(); delete(b.preLogin, id); b.mu.Unlock() }
}

func (b *EventBus) EmitPlayerPreLogin(ev *PlayerPreLoginEvent) {
	b.mu.RLock()
	list := make([]PlayerPreLoginHandler, 0, len(b.preLogin))
	for _, h := range b.preLogin {
		list = append(list, h)
	}
	onPanic := b.onPanic
	b.mu.RUnlock()
	for _, h := range list {
		h := h
		callEventHandler(onPanic, func() { h(ev) })
	}
}

func (b *EventBus) PlayerRespawn(h PlayerRespawnHandler) func() {
	if h == nil {
		return func() {}
	}
	b.mu.Lock()
	b.nextID++
	id := b.nextID
	b.respawn[id] = h
	b.mu.Unlock()
	return func() { b.mu.Lock(); delete(b.respawn, id); b.mu.Unlock() }
}

func (b *EventBus) EmitPlayerRespawn(ev *PlayerRespawnEvent) {
	b.mu.RLock()
	list := make([]PlayerRespawnHandler, 0, len(b.respawn))
	for _, h := range b.respawn {
		list = append(list, h)
	}
	onPanic := b.onPanic
	b.mu.RUnlock()
	for _, h := range list {
		h := h
		callEventHandler(onPanic, func() { h(ev) })
	}
}

func (b *EventBus) PlayerInteract(h PlayerInteractHandler) func() {
	if h == nil {
		return func() {}
	}
	b.mu.Lock()
	b.nextID++
	id := b.nextID
	b.interact[id] = h
	b.mu.Unlock()
	return func() { b.mu.Lock(); delete(b.interact, id); b.mu.Unlock() }
}

func (b *EventBus) EmitPlayerInteract(ev *PlayerInteractEvent) {
	b.mu.RLock()
	list := make([]PlayerInteractHandler, 0, len(b.interact))
	for _, h := range b.interact {
		list = append(list, h)
	}
	onPanic := b.onPanic
	b.mu.RUnlock()
	for _, h := range list {
		h := h
		callEventHandler(onPanic, func() { h(ev) })
	}
}

func (b *EventBus) PlayerDropItem(h PlayerDropItemHandler) func() {
	if h == nil {
		return func() {}
	}
	b.mu.Lock()
	b.nextID++
	id := b.nextID
	b.dropItem[id] = h
	b.mu.Unlock()
	return func() { b.mu.Lock(); delete(b.dropItem, id); b.mu.Unlock() }
}

func (b *EventBus) EmitPlayerDropItem(ev *PlayerDropItemEvent) {
	b.mu.RLock()
	list := make([]PlayerDropItemHandler, 0, len(b.dropItem))
	for _, h := range b.dropItem {
		list = append(list, h)
	}
	onPanic := b.onPanic
	b.mu.RUnlock()
	for _, h := range list {
		h := h
		callEventHandler(onPanic, func() { h(ev) })
	}
}

func (b *EventBus) PlayerPickupItem(h PlayerPickupItemHandler) func() {
	if h == nil {
		return func() {}
	}
	b.mu.Lock()
	b.nextID++
	id := b.nextID
	b.pickupItem[id] = h
	b.mu.Unlock()
	return func() { b.mu.Lock(); delete(b.pickupItem, id); b.mu.Unlock() }
}

func (b *EventBus) EmitPlayerPickupItem(ev *PlayerPickupItemEvent) {
	b.mu.RLock()
	list := make([]PlayerPickupItemHandler, 0, len(b.pickupItem))
	for _, h := range b.pickupItem {
		list = append(list, h)
	}
	onPanic := b.onPanic
	b.mu.RUnlock()
	for _, h := range list {
		h := h
		callEventHandler(onPanic, func() { h(ev) })
	}
}

func (b *EventBus) PlayerConsume(h PlayerConsumeHandler) func() {
	if h == nil {
		return func() {}
	}
	b.mu.Lock()
	b.nextID++
	id := b.nextID
	b.consume[id] = h
	b.mu.Unlock()
	return func() { b.mu.Lock(); delete(b.consume, id); b.mu.Unlock() }
}

func (b *EventBus) EmitPlayerConsume(ev *PlayerConsumeEvent) {
	b.mu.RLock()
	list := make([]PlayerConsumeHandler, 0, len(b.consume))
	for _, h := range b.consume {
		list = append(list, h)
	}
	onPanic := b.onPanic
	b.mu.RUnlock()
	for _, h := range list {
		h := h
		callEventHandler(onPanic, func() { h(ev) })
	}
}

func (b *EventBus) PlayerWorldChange(h PlayerWorldChangeHandler) func() {
	if h == nil {
		return func() {}
	}
	b.mu.Lock()
	b.nextID++
	id := b.nextID
	b.worldChange[id] = h
	b.mu.Unlock()
	return func() { b.mu.Lock(); delete(b.worldChange, id); b.mu.Unlock() }
}

func (b *EventBus) EmitPlayerWorldChange(ev *PlayerWorldChangeEvent) {
	b.mu.RLock()
	list := make([]PlayerWorldChangeHandler, 0, len(b.worldChange))
	for _, h := range b.worldChange {
		list = append(list, h)
	}
	onPanic := b.onPanic
	b.mu.RUnlock()
	for _, h := range list {
		h := h
		callEventHandler(onPanic, func() { h(ev) })
	}
}

func (b *EventBus) EntityDamageByEntity(h EntityDamageByEntityHandler) func() {
	if h == nil {
		return func() {}
	}
	b.mu.Lock()
	b.nextID++
	id := b.nextID
	b.entityDamage[id] = h
	b.mu.Unlock()
	return func() { b.mu.Lock(); delete(b.entityDamage, id); b.mu.Unlock() }
}

func (b *EventBus) EmitEntityDamageByEntity(ev *EntityDamageByEntityEvent) {
	b.mu.RLock()
	list := make([]EntityDamageByEntityHandler, 0, len(b.entityDamage))
	for _, h := range b.entityDamage {
		list = append(list, h)
	}
	onPanic := b.onPanic
	b.mu.RUnlock()
	for _, h := range list {
		h := h
		callEventHandler(onPanic, func() { h(ev) })
	}
}

func (b *EventBus) ContainerOpen(h ContainerOpenHandler) func() {
	if h == nil {
		return func() {}
	}
	b.mu.Lock()
	b.nextID++
	id := b.nextID
	b.containerOpen[id] = h
	b.mu.Unlock()
	return func() { b.mu.Lock(); delete(b.containerOpen, id); b.mu.Unlock() }
}

func (b *EventBus) EmitContainerOpen(ev *ContainerOpenEvent) {
	b.mu.RLock()
	list := make([]ContainerOpenHandler, 0, len(b.containerOpen))
	for _, h := range b.containerOpen {
		list = append(list, h)
	}
	onPanic := b.onPanic
	b.mu.RUnlock()
	for _, h := range list {
		h := h
		callEventHandler(onPanic, func() { h(ev) })
	}
}

func (b *EventBus) ContainerClose(h ContainerCloseHandler) func() {
	if h == nil {
		return func() {}
	}
	b.mu.Lock()
	b.nextID++
	id := b.nextID
	b.containerClose[id] = h
	b.mu.Unlock()
	return func() { b.mu.Lock(); delete(b.containerClose, id); b.mu.Unlock() }
}

func (b *EventBus) EmitContainerClose(ev *ContainerCloseEvent) {
	b.mu.RLock()
	list := make([]ContainerCloseHandler, 0, len(b.containerClose))
	for _, h := range b.containerClose {
		list = append(list, h)
	}
	onPanic := b.onPanic
	b.mu.RUnlock()
	for _, h := range list {
		h := h
		callEventHandler(onPanic, func() { h(ev) })
	}
}

func (b *EventBus) SignChange(h SignChangeHandler) func() {
	if h == nil {
		return func() {}
	}
	b.mu.Lock()
	b.nextID++
	id := b.nextID
	b.signChange[id] = h
	b.mu.Unlock()
	return func() { b.mu.Lock(); delete(b.signChange, id); b.mu.Unlock() }
}

func (b *EventBus) EmitSignChange(ev *SignChangeEvent) {
	b.mu.RLock()
	list := make([]SignChangeHandler, 0, len(b.signChange))
	for _, h := range b.signChange {
		list = append(list, h)
	}
	onPanic := b.onPanic
	b.mu.RUnlock()
	for _, h := range list {
		h := h
		callEventHandler(onPanic, func() { h(ev) })
	}
}

func (b *EventBus) ProjectileHit(h ProjectileHitHandler) func() {
	if h == nil {
		return func() {}
	}
	b.mu.Lock()
	b.nextID++
	id := b.nextID
	b.projectileHit[id] = h
	b.mu.Unlock()
	return func() { b.mu.Lock(); delete(b.projectileHit, id); b.mu.Unlock() }
}

func (b *EventBus) EmitProjectileHit(ev *ProjectileHitEvent) {
	b.mu.RLock()
	list := make([]ProjectileHitHandler, 0, len(b.projectileHit))
	for _, h := range b.projectileHit {
		list = append(list, h)
	}
	onPanic := b.onPanic
	b.mu.RUnlock()
	for _, h := range list {
		h := h
		callEventHandler(onPanic, func() { h(ev) })
	}
}

func (b *EventBus) NPCInteract(h NPCInteractHandler) func() {
	if h == nil {
		return func() {}
	}
	b.mu.Lock()
	b.nextID++
	id := b.nextID
	b.npcInteract[id] = h
	b.mu.Unlock()
	return func() { b.mu.Lock(); delete(b.npcInteract, id); b.mu.Unlock() }
}

func (b *EventBus) EmitNPCInteract(ev *NPCInteractEvent) {
	b.mu.RLock()
	list := make([]NPCInteractHandler, 0, len(b.npcInteract))
	for _, h := range b.npcInteract {
		list = append(list, h)
	}
	onPanic := b.onPanic
	b.mu.RUnlock()
	for _, h := range list {
		h := h
		callEventHandler(onPanic, func() { h(ev) })
	}
}
