//   _____            _             _____
//  / ____|          | |           / ____|
// | |     ___  _ __ | |_ _ __ ___| |     __ _ _ __ _ __ ___
// | |    / _ \| '_ \| __| '__/ _ \ |    / _` | '__| '__/ _ \
// | |___| (_) | | | | |_| | | (_) | |___| (_| | |  | | | (_) |
//  \_____\___/|_| |_|\__|_|  \___/ \_____\__,_|_|  |_|  \___/
// author: vk.com/kamacyta

package server

import (
	"math/rand"

	ccapi "ControCarro/api"
	"ControCarro/block"
	"ControCarro/combat"
	"ControCarro/packet"
	"ControCarro/world"
)

const (
	fireBlockID           int32 = 51
	maxFireUpdatesPerTick       = 128
)

var fireSides = [...]struct{ x, y, z int32 }{
	{1, 0, 0}, {-1, 0, 0}, {0, 0, 1}, {0, 0, -1}, {0, 1, 0}, {0, -1, 0},
}

func fireOdds(id int32) (catch, burn int) { return block.FireOdds(id) }
func fireIsGroundCover(id int32) bool     { return block.FireIsGroundCover(id) }

func fireHasNearbyFuelInWorld(w *world.World, x, y, z int32) bool {
	if w == nil {
		w = world.Default
	}
	for _, side := range fireSides {
		if catch, _ := fireOdds(w.GetBlock(x+side.x, y+side.y, z+side.z)); catch > 0 {
			return true
		}
	}
	return false
}

func fireHasNearbyFuel(x, y, z int32) bool {
	return fireHasNearbyFuelInWorld(world.Default, x, y, z)
}

func fireCanStandInWorld(w *world.World, x, y, z int32) bool {
	if w == nil {
		w = world.Default
	}
	if y <= 0 || y >= world.Height {
		return false
	}
	below := w.GetBlock(x, y-1, z)
	if block.SolidSupport(below) {
		return true
	}
	return fireHasNearbyFuelInWorld(w, x, y, z)
}

func fireCanStand(x, y, z int32) bool {
	return fireCanStandInWorld(world.Default, x, y, z)
}

func fireEternal(x, y, z int32) bool {
	return world.Default.GetBlock(x, y-1, z) == 87
}

func fireCanReplace(id int32) bool {
	return id == world.BlockAir || (block.Replaceable(id) && !block.IsFluid(id) && id != fireBlockID)
}

func (l *Engine) igniteBlockInWorld(actor *Session, w *world.World, x, y, z int32, age int32) bool {
	if w == nil {
		w = world.Default
	}
	if y <= 0 || y >= world.Height || !fireCanReplace(w.GetBlock(x, y, z)) || !fireCanStandInWorld(w, x, y, z) {
		return false
	}
	if age < 0 {
		age = 0
	}
	if age > 15 {
		age = 15
	}
	l.applyBlock(actor, x, y, z, fireBlockID, age)
	return true
}

func (l *Engine) igniteBlock(x, y, z int32, age int32) bool {
	return l.igniteBlockInWorld(nil, world.Default, x, y, z, age)
}

func (l *Engine) handleFlintAndSteel(sess *Session, x, y, z, face int32) bool {
	if sess == nil || !withinReach(sess, x, y, z) || face < 0 || face > 5 {
		return false
	}
	held := sess.HeldItem()
	if held.ID != 259 {
		return false
	}
	dx, dy, dz := faceOffset(face)
	tx, ty, tz := x+dx, y+dy, z+dz
	if ty <= 0 || ty >= world.Height {
		return false
	}

	if l.tryActivateNetherPortal(sess, tx, ty, tz) {
		if sess.GameMode() != 1 {
			after, changed, _ := sess.damageHeld(1)
			if changed {
				l.sendInventorySlot(sess, sess.HeldSlot(), after)
			}
		}
		return true
	}
	w := l.worldOf(sess)

	if !l.igniteBlockInWorld(sess, w, tx, ty, tz, 0) {
		return false
	}
	if sess.GameMode() != 1 {
		after, changed, _ := sess.damageHeld(1)
		if changed {
			l.sendInventorySlot(sess, sess.HeldSlot(), after)
		}
	}
	l.broadcastWorldSound(w, packet.SoundIgnite, float32(tx)+.5, float32(ty)+.5, float32(tz)+.5, -1)
	return true
}

func (l *Engine) extinguishFireAt(sess *Session, x, y, z int32) bool {
	w := l.worldOf(sess)
	if sess == nil || sess.IsDead() || sess.GameMode() == 3 ||
		!withinReach(sess, x, y, z) || w.GetBlock(x, y, z) != fireBlockID {
		return false
	}
	if l.apiRuntime != nil {
		event := &ccapi.BlockBreakEvent{
			Player: apiPlayer{listener: l, sess: sess},
			Block:  ccapi.BlockSnapshot{X: x, Y: y, Z: z, ID: fireBlockID, Meta: w.GetMeta(x, y, z)},
		}
		l.apiRuntime.Events.EmitBlockBreak(event)
		if event.Cancelled() {
			l.sendPackets(sess, packet.UpdateBlock(x, y, z, fireBlockID, w.GetMeta(x, y, z)))
			return false
		}
	}
	l.applyBlock(sess, x, y, z, world.BlockAir, 0)
	sess.cancelBreak()
	l.broadcastWorldLevelEvent(w, packet.LevelEventBlockStopBreak, float32(x), float32(y), float32(z), 0)
	l.broadcastWorldSound(w, packet.SoundExtinguishFire, float32(x)+.5, float32(y)+.5, float32(z)+.5, -1)
	return true
}

func (l *Engine) scheduleFireAround(x, y, z int32) {
	for _, offset := range [...]struct{ x, y, z int32 }{{0, 0, 0}, {1, 0, 0}, {-1, 0, 0}, {0, 0, 1}, {0, 0, -1}, {0, 1, 0}, {0, -1, 0}} {
		px, py, pz := x+offset.x, y+offset.y, z+offset.z
		if world.Default.GetBlock(px, py, pz) == fireBlockID {
			world.Default.ScheduleTick(world.ScheduledFire, [3]int32{px, py, pz}, 0, 1)
		}
	}
}

func (l *Engine) updateFireAt(x, y, z int32) {
	if world.Default.GetBlock(x, y, z) != fireBlockID {
		return
	}
	if !fireCanStand(x, y, z) {
		l.applyBlock(nil, x, y, z, world.BlockAir, 0)
		return
	}
	age := world.Default.GetMeta(x, y, z)
	eternal := fireEternal(x, y, z)
	if !eternal && l.isRaining() && world.Default.HighestBlock(x, z) <= y {
		l.applyBlock(nil, x, y, z, world.BlockAir, 0)
		return
	}
	if !l.gameRuleBool("doFireTick") {
		return
	}
	if age < 15 && rand.Intn(3) != 0 {
		age++
		l.applyBlock(nil, x, y, z, fireBlockID, age)
	}

	if !eternal {
		below := world.Default.GetBlock(x, y-1, z)
		fuel := false
		for _, side := range fireSides {
			if c, _ := fireOdds(world.Default.GetBlock(x+side.x, y+side.y, z+side.z)); c > 0 {
				fuel = true
				break
			}
		}
		if !fuel && (age >= 15 || !block.SolidSupport(below) || rand.Intn(4) == 0) {
			l.applyBlock(nil, x, y, z, world.BlockAir, 0)
			return
		}
	}

	for _, side := range fireSides {
		nx, ny, nz := x+side.x, y+side.y, z+side.z
		if ny <= 0 || ny >= world.Height {
			continue
		}
		id := world.Default.GetBlock(nx, ny, nz)
		_, burn := fireOdds(id)
		if burn == 0 {
			continue
		}
		denom := 300
		if side.y != 0 {
			denom = 250
		}
		if rand.Intn(denom) >= burn {
			continue
		}

		l.applyBlock(nil, nx, ny, nz, world.BlockAir, 0)

		if !fireIsGroundCover(id) && rand.Intn(3) != 0 && fireCanStand(nx, ny, nz) {
			l.igniteBlock(nx, ny, nz, age/2+int32(rand.Intn(5)))
		}
	}

	for dx := int32(-1); dx <= 1; dx++ {
		for dz := int32(-1); dz <= 1; dz++ {
			for dy := int32(-1); dy <= 4; dy++ {
				nx, ny, nz := x+dx, y+dy, z+dz
				if nx == x && ny == y && nz == z || ny <= 0 || ny >= world.Height {
					continue
				}
				if !fireCanReplace(world.Default.GetBlock(nx, ny, nz)) {
					continue
				}

				maxCatch := 0
				for _, side := range fireSides {
					id := world.Default.GetBlock(nx+side.x, ny+side.y, nz+side.z)
					if fireIsGroundCover(id) {
						continue
					}
					if c, burn := fireOdds(id); burn > 0 && c > maxCatch {
						maxCatch = c
					}
				}
				if maxCatch == 0 {
					continue
				}
				chance := (maxCatch + 40) / (int(age) + 30)
				denom := 100 + int(dy+1)*60
				if rand.Intn(denom) < chance {
					l.igniteBlock(nx, ny, nz, age/2+int32(rand.Intn(5)))
				}
			}
		}
	}
	if world.Default.GetBlock(x, y, z) == fireBlockID {
		world.Default.ScheduleTick(world.ScheduledFire, [3]int32{x, y, z}, 0, 30+int64(rand.Intn(10)))
	}
}

func (l *Engine) tickFireBlocks(events []world.ScheduledTick) {
	processed := 0
	for _, event := range events {
		if event.Kind != world.ScheduledFire {
			continue
		}
		if !l.gameRuleBool("doFireTick") {
			world.Default.ScheduleTick(world.ScheduledFire, event.Pos, 0, 20)
			continue
		}
		if processed >= maxFireUpdatesPerTick {
			world.Default.ScheduleTick(world.ScheduledFire, event.Pos, 0, 1)
			continue
		}
		processed++
		l.updateFireAt(event.Pos[0], event.Pos[1], event.Pos[2])
	}
}

func (s *Session) ignite(seconds int32) {
	if seconds <= 0 {
		return
	}
	ticks := seconds * 20
	s.mu.Lock()
	if ticks > s.fireTicks {
		s.fireTicks = ticks
	}
	s.mu.Unlock()
}

func (s *Session) extinguish() {
	s.mu.Lock()
	s.fireTicks = 0
	s.mu.Unlock()
}

func (s *Session) burning() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.fireTicks > 0
}

func (s *Session) tickFire() bool {
	s.mu.Lock()
	if s.fireTicks <= 0 {
		s.mu.Unlock()
		return false
	}
	damage := s.fireTicks%20 == 0
	s.fireTicks--
	s.mu.Unlock()
	return damage
}

func (l *Engine) ignitePlayer(sess *Session, seconds int32) {
	if sess == nil || sess.IsDead() || sess.fireResistant() || sess.GameMode() == 1 || sess.GameMode() == 3 {
		return
	}
	was := sess.burning()
	sess.ignite(seconds)
	if !was && sess.burning() {
		l.broadcastInWorld(l.worldOf(sess), packet.SetEntityFlags(sess.EntityID, sess.playerFlags()))
	}
}

func (l *Engine) tickBurning() {
	for _, sess := range l.sessions.all() {
		if sess.isClosed() || sess.State() != StateSpawned || sess.IsDead() {
			continue
		}
		if gm := sess.GameMode(); gm == 1 || gm == 3 {
			continue
		}
		if sess.fireResistant() {
			if sess.burning() {
				sess.extinguish()
				l.broadcastInWorld(l.worldOf(sess), packet.SetEntityFlags(sess.EntityID, sess.playerFlags()))
			}
			continue
		}
		if !sess.burning() {
			continue
		}
		x, y, z := sess.Position()
		water, _, _ := world.EnvironmentalContactsInWorld(l.worldOf(sess), x, y, z, playerHalfWidth*2, playerHeight)
		if water {
			sess.extinguish()
			l.broadcastInWorld(l.worldOf(sess), packet.SetEntityFlags(sess.EntityID, sess.playerFlags()))
			continue
		}
		if sess.tickFire() {
			l.applyDamageEvent(sess, combat.Damage{Cause: combat.CauseFireTick, Amount: 1}, "сгорел")
		}
		if !sess.burning() {
			l.broadcastInWorld(l.worldOf(sess), packet.SetEntityFlags(sess.EntityID, sess.playerFlags()))
		}
	}
}
