//   _____            _             _____
//  / ____|          | |           / ____|
// | |     ___  _ __ | |_ _ __ ___| |     __ _ _ __ _ __ ___
// | |    / _ \| '_ \| __| '__/ _ \ |    / _` | '__| '__/ _ \
// | |___| (_) | | | | |_| | | (_) | |___| (_| | |  | | | (_) |
//  \_____\___/|_| |_|\__|_|  \___/ \_____\__,_|_|  |_|  \___/
// author: vk.com/kamacyta

package server

import (
	"math"
	"sync/atomic"
	"time"

	ccapi "ControCarro/api"
	"ControCarro/config"
	ccentity "ControCarro/entity"
	"ControCarro/item"
	"ControCarro/logger"
	"ControCarro/packet"
	"ControCarro/world"
)

const dropLifetime = 5 * time.Minute

type DroppedEntity struct {
	EntityID int32
	Item     item.Stack
	X        float32
	Y        float32
	Z        float32
	VelX     float32
	VelY     float32
	VelZ     float32
	OnGround bool

	PickupDelay int32
	Spawned     time.Time
	WorldName   string
}

func (l *Engine) nextDropID() int32 {
	return atomic.AddInt32(&l.rtState().nextDropEntityID, 1)
}

const (
	pickupHalfWidth = 1.3
	pickupBelow     = 0.5
	pickupAbove     = 2.3

	itemHeight = 0.25
)

func withinPickup(px, py, pz, ix, iy, iz float32) bool {
	if ix < px-pickupHalfWidth || ix > px+pickupHalfWidth {
		return false
	}

	if iz < pz-pickupHalfWidth || iz > pz+pickupHalfWidth {
		return false
	}

	if iy+itemHeight < py-pickupBelow || iy > py+pickupAbove {
		return false
	}

	return true
}

func restingOnGround(x, y, z float32) bool {
	return restingOnGroundInWorld(world.Default, x, y, z)
}

func restingOnGroundInWorld(w *world.World, x, y, z float32) bool {
	if w == nil {
		w = world.Default
	}
	bx := int32(math.Floor(float64(x)))
	bz := int32(math.Floor(float64(z)))
	by := int32(math.Floor(float64(y - groundEpsilon)))

	return w.GetBlock(bx, by, bz) > 0
}

func (l *Engine) dropWorld(worldName string) *world.World {
	if worldName != "" {
		if mw, ok := world.Worlds.Get(worldName); ok && mw != nil && mw.World != nil {
			return mw.World
		}
	}
	return world.Default
}

func (l *Engine) spawnDroppedItem(stack item.Stack, x, y, z float32, velX, velY, velZ float32, delay int32) {
	l.spawnDroppedItemInWorld("", stack, x, y, z, velX, velY, velZ, delay)
}

func (l *Engine) spawnDroppedItemInWorld(worldName string, stack item.Stack, x, y, z float32, velX, velY, velZ float32, delay int32) {
	if stack.ID <= 0 || stack.Count <= 0 {
		return
	}
	w := l.dropWorld(worldName)
	entityID := l.nextDropID()
	rt := l.rtState()

	rt.dropsMu.Lock()
	rt.drops[entityID] = &DroppedEntity{
		EntityID:    entityID,
		Item:        stack,
		X:           x,
		Y:           y,
		Z:           z,
		VelX:        velX,
		VelY:        velY,
		VelZ:        velZ,
		OnGround:    velX == 0 && velY == 0 && velZ == 0 && restingOnGroundInWorld(w, x, y, z),
		PickupDelay: delay,
		Spawned:     time.Now(),
		WorldName:   worldName,
	}
	rt.dropsMu.Unlock()
	if l.entities != nil {
		l.entities.RegisterFixed(ccentity.Entity{ID: entityID, Kind: ccentity.KindItem, Position: ccentity.Vec3{X: x, Y: y, Z: z}})
	}

	l.broadcastInWorld(w,
		packet.AddItemEntityMotion(entityID, stack, x, y, z, velX, velY, velZ),
		packet.ItemEntityData(entityID),
	)

	logger.Debug("Item spawned: id=%d count=%d eid=%d at %.1f %.1f %.1f", stack.ID, stack.Count, entityID, x, y, z)
}

func (l *Engine) spawnBlockDrop(sess *Session, blockID, meta int32, x, y, z int32) {
	l.spawnBlockDropInWorld(l.worldOf(sess), sess, blockID, meta, x, y, z)
}

func (l *Engine) spawnBlockDropInWorld(w *world.World, sess *Session, blockID, meta int32, x, y, z int32) {
	if sess != nil && sess.GameMode() == 1 {
		return
	}
	if !l.gameRuleBool("doTileDrops") {
		return
	}

	var held item.Stack
	if sess != nil {
		held = sess.HeldItem()
	}

	dropID, dropMeta, dropCount, ok := item.BlockDropWithEnchant(blockID, meta, held, nil)
	if !ok || dropID <= 0 || dropCount <= 0 {
		return
	}
	drop := item.Stack{ID: dropID, Damage: dropMeta, Count: dropCount}

	wn := worldNameFor(w)
	if sess != nil && sess.WorldName() != "" {
		wn = sess.WorldName()
	}
	l.spawnDroppedItemInWorld(wn,
		drop,
		float32(x)+0.5,
		float32(y)+0.8,
		float32(z)+0.5,
		0, 0.15, 0,
		PickupDelayBlock,
	)
}

func (l *Engine) sendExistingDrops(sess *Session) {
	sw := l.worldOf(sess)
	rt := l.rtState()
	rt.dropsMu.Lock()

	packets := make([][]byte, 0, len(rt.drops))

	for _, d := range rt.drops {
		if l.dropWorld(d.WorldName) != sw {
			continue
		}
		packets = append(packets,
			packet.AddItemEntity(d.EntityID, d.Item, d.X, d.Y, d.Z),
			packet.ItemEntityData(d.EntityID),
		)
	}

	rt.dropsMu.Unlock()

	if len(packets) == 0 {
		return
	}

	l.sendPackets(sess, packets...)
}

func (l *Engine) checkPickupDrops(sess *Session) {
	if sess == nil || sess.IsDead() || sess.State() != StateSpawned {
		return
	}

	px, py, pz := sess.Position()

	type candidate struct {
		eid     int32
		item    item.Stack
		x, y, z float32
	}

	var picks []candidate
	inv := sess.inventoryStore()
	rt := l.rtState()

	sw := l.worldOf(sess)
	rt.dropsMu.Lock()
	for eid, d := range rt.drops {
		if l.dropWorld(d.WorldName) != sw {
			continue
		}
		if d.PickupDelay > 0 || !withinPickup(px, py, pz, d.X, d.Y, d.Z) {
			continue
		}
		if l.apiRuntime != nil {
			ev := &ccapi.PlayerPickupItemEvent{
				Player: apiPlayer{listener: l, sess: sess},
				Item:   ccapi.ItemSnapshot{ID: d.Item.ID, Damage: d.Item.Damage, Count: d.Item.Count},
			}
			l.apiRuntime.Events.EmitPlayerPickupItem(ev)
			if ev.Cancelled() {
				continue
			}
		}

		if !inv.TryAddFull(d.Item) {
			continue
		}
		picks = append(picks, candidate{eid, d.Item, d.X, d.Y, d.Z})
		delete(rt.drops, eid)
	}
	rt.dropsMu.Unlock()

	for _, p := range picks {
		l.broadcastInWorld(sw, packet.TakeItemEntity(sess.EntityID, p.eid))
		if l.entities != nil {
			_, _ = l.entities.Remove(p.eid)
		}
		l.broadcastInWorld(sw, packet.RemoveEntity(p.eid))
		l.broadcastWorldLevelEvent(sw, packet.LevelEventSoundPop, p.x, p.y, p.z, 0)

		logger.Debug("Item picked up: id=%d eid=%d by %s", p.item.ID, p.eid, sess.Name())
	}

	if len(picks) > 0 && sess.Conn != nil {

		l.sendInventoryContent(sess)
	}
}

const (
	dropGravity  = 0.04
	dropTerminal = 0.4

	dropAirFriction    = 0.98
	dropGroundFriction = 0.588

	dropMinSpeed = 0.01

	PickupDelayThrown = 40
	PickupDelayBlock  = 10

	itemRestOffset = 1.0
	groundEpsilon  = 0.1
)

func (l *Engine) updateDropPhysics(tick int64) {
	type moved struct {
		eid              int32
		x, y, z          float32
		velX, velY, velZ float32
		worldName        string
	}
	type burnedDrop struct {
		eid       int32
		worldName string
	}

	var updates []moved
	var burned []burnedDrop
	rt := l.rtState()

	rt.dropsMu.Lock()

	for _, d := range rt.drops {
		w := l.dropWorld(d.WorldName)
		_, fire, lava := world.EnvironmentalContactsInWorld(w, d.X, d.Y, d.Z, .25, .25)
		if fire || lava {
			burned = append(burned, burnedDrop{d.EntityID, d.WorldName})
			delete(rt.drops, d.EntityID)
			continue
		}
		if d.PickupDelay > 0 {
			d.PickupDelay--
		}

		if d.OnGround {

			if !restingOnGroundInWorld(w, d.X, d.Y, d.Z) {
				d.OnGround = false
				d.VelY = 0
			}
		}

		moving := !d.OnGround ||
			absF(d.VelX) > dropMinSpeed ||
			absF(d.VelZ) > dropMinSpeed

		if !moving {
			continue
		}

		if !d.OnGround {
			d.VelY -= dropGravity

			if d.VelY < -dropTerminal {
				d.VelY = -dropTerminal
			}
		}

		newY := d.Y + d.VelY

		bx := int32(math.Floor(float64(d.X)))
		bz := int32(math.Floor(float64(d.Z)))
		floorY := int32(math.Floor(float64(newY - groundEpsilon)))

		switch {
		case floorY < 0:

			d.Y = 1
			d.VelY = 0
			d.OnGround = true

		case w.GetBlock(bx, floorY, bz) > 0:
			d.Y = float32(floorY) + itemRestOffset
			d.VelY = 0
			d.OnGround = true

		default:
			d.Y = newY
		}

		if d.VelX != 0 {
			nx := d.X + d.VelX

			if w.GetBlock(int32(math.Floor(float64(nx))), int32(math.Floor(float64(d.Y))), bz) == world.BlockAir {
				d.X = nx
			} else {
				d.VelX = 0
			}
		}

		if d.VelZ != 0 {
			nz := d.Z + d.VelZ

			if w.GetBlock(int32(math.Floor(float64(d.X))), int32(math.Floor(float64(d.Y))), int32(math.Floor(float64(nz)))) == world.BlockAir {
				d.Z = nz
			} else {
				d.VelZ = 0
			}
		}

		friction := float32(dropAirFriction)
		if d.OnGround {
			friction = dropGroundFriction
		}

		d.VelX *= friction
		d.VelZ *= friction

		if absF(d.VelX) < dropMinSpeed {
			d.VelX = 0
		}

		if absF(d.VelZ) < dropMinSpeed {
			d.VelZ = 0
		}

		if tick%5 == 0 {
			updates = append(updates, moved{d.EntityID, d.X, d.Y, d.Z, d.VelX, d.VelY, d.VelZ, d.WorldName})
		}
	}

	rt.dropsMu.Unlock()
	for _, b := range burned {
		if l.entities != nil {
			l.entities.Remove(b.eid)
		}
		l.broadcastInWorld(l.dropWorld(b.worldName), packet.RemoveEntity(b.eid))
	}

	for _, u := range updates {
		if l.entities != nil {
			l.entities.Update(u.eid, func(e *ccentity.Entity) { e.Position = ccentity.Vec3{X: u.x, Y: u.y, Z: u.z} })
		}
		l.broadcastInWorld(l.dropWorld(u.worldName),
			packet.MoveEntity(u.eid, u.x, u.y, u.z),
			packet.SetEntityMotion(int64(u.eid), u.velX, u.velY, u.velZ),
		)
	}
}

func absF(v float32) float32 {
	if v < 0 {
		return -v
	}

	return v
}

func (l *Engine) despawnOldDrops() {
	now := time.Now()

	var expired []int32
	rt := l.rtState()

	rt.dropsMu.Lock()

	lifetime := dropLifetime
	if ticks := config.Core.World.ItemDespawnTicks; ticks > 0 {
		lifetime = time.Duration(ticks) * 50 * time.Millisecond
	}
	for eid, d := range rt.drops {
		if now.Sub(d.Spawned) > lifetime {
			expired = append(expired, eid)
			delete(rt.drops, eid)
		}
	}

	rt.dropsMu.Unlock()

	for _, eid := range expired {
		if l.entities != nil {
			_, _ = l.entities.Remove(eid)
		}
		l.broadcast(packet.RemoveEntity(eid))
	}
}

func (l *Engine) dropInventoryOnDeath(sess *Session) {
	if sess.GameMode() != 0 {
		return
	}
	stacks := sess.inventoryStore().TakeAll()
	stacks = append(stacks, l.drainFloating(sess)...)
	if offhand := sess.OffhandItem(); !offhand.Empty() {
		stacks = append(stacks, offhand)
		sess.setOffhandItem(item.Stack{})
	}

	sess.resetHotbar()

	x, y, z := sess.Position()
	wn := sess.WorldName()
	for i, stack := range stacks {
		angle := float64(i) * 2.399963229728653
		vx := float32(math.Cos(angle) * 0.12)
		vz := float32(math.Sin(angle) * 0.12)
		l.spawnDroppedItemInWorld(wn, stack, x, y+0.8, z, vx, 0.15, vz, PickupDelayThrown)
	}

	l.sendInventoryContent(sess)
	l.sendOffhandContent(sess)
	l.sendPackets(sess, l.heldEquipmentPacket(sess))
	l.broadcastArmor(sess)
	l.broadcastExcept(sess, l.heldEquipmentPacket(sess))
}
