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
	"math/rand"
	"time"

	"ControCarro/farming"
	"ControCarro/item"
	"ControCarro/packet"
	"ControCarro/world"
)

func (l *Engine) publishFarming(e *farming.Engine) {

	const maxBatch = 120
	for start := 0; start < len(e.Changes); start += maxBatch {
		end := start + maxBatch
		if end > len(e.Changes) {
			end = len(e.Changes)
		}
		pkts := make([][]byte, 0, end-start)
		for _, c := range e.Changes[start:end] {
			pkts = append(pkts, packet.UpdateBlock(c.X, c.Y, c.Z, c.ID, c.Meta))
		}
		if len(pkts) > 0 {
			l.broadcastInWorld(world.Default, pkts...)
		}
	}
	for _, d := range e.Drops {
		l.spawnDroppedItem(item.Stack{ID: d.ID, Damage: d.Meta, Count: d.Count}, float32(d.X)+.5, float32(d.Y)+.35, float32(d.Z)+.5, 0, .12, 0, 0)
	}
}
func (l *Engine) settleFarmingAround(x, y, z int32) {
	e := farming.NewEngine(world.Default, nil)
	e.NeighbourChanged(x, y, z)
	l.publishFarming(e)
}
func (l *Engine) tickFarming(sessions []*Session) {
	centres := make([][2]int32, 0, len(sessions))
	for _, s := range sessions {
		if s == nil || s.isClosed() || s.State() != StateSpawned || s.IsDead() || l.worldOf(s) != world.Default {
			continue
		}
		x, _, z := s.Position()
		centres = append(centres, [2]int32{int32(math.Floor(float64(x))) >> 4, int32(math.Floor(float64(z))) >> 4})
	}
	if len(centres) == 0 {
		return
	}
	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	positions := world.Default.RandomFarmTicks(centres, 96, rng)
	e := farming.NewEngine(world.Default, rng)
	for _, p := range positions {
		e.Update(p.X, p.Y, p.Z)
		l.tickNatureAt(p.X, p.Y, p.Z, rng)
	}
	l.publishFarming(e)
}

func (l *Engine) handleFarmingActivation(s *Session, itemID, itemMeta, x, y, z, face int32) bool {
	if !withinReach(s, x, y, z) {
		return false
	}

	serverHeld := s.HeldItem()
	if s.GameMode() != 1 && (serverHeld.ID != itemID || serverHeld.Damage != itemMeta || serverHeld.Empty()) {
		return false
	}
	w := l.worldOf(s)
	oldID, oldMeta := w.GetBlock(x, y, z), w.GetMeta(x, y, z)
	if farming.Hoe(itemID) && face != 0 && (oldID == 2 || oldID == 3) {
		if w.GetBlock(x, y+1, z) != 0 {
			return true
		}
		nextID := farming.Farmland
		if oldID == 3 && oldMeta == 1 {
			nextID = 3
		}
		l.applyBlock(s, x, y, z, nextID, 0)

		l.broadcastWorldSound(w, packet.SoundItemUseOn, float32(x)+.5, float32(y)+.5, float32(z)+.5, nextID)
		if s.GameMode() != 1 {
			after, changed, _ := s.damageHeld(1)
			if changed {
				l.sendInventorySlot(s, s.HeldSlot(), after)
			}
		}
		return true
	}
	if itemID == farming.BoneMealItem && itemMeta == farming.BoneMealDamage {

		if !(farming.IsCrop(oldID) && oldMeta < 7 || oldID == farming.Sapling || oldID == farming.SugarCane || oldID == 2) {
			return false
		}
		if s.GameMode() != 1 && !l.consumeHeldItem(s, itemID, itemMeta, 1) {
			return true
		}
		e := farming.NewEngine(w, rand.New(rand.NewSource(time.Now().UnixNano())))
		if e.BoneMeal(x, y, z) {
			l.publishFarmingInWorld(w, e)

			l.broadcastWorldLevelEvent(w, packet.LevelEventBoneMealUse, float32(x)+.5, float32(y)+.5, float32(z)+.5, 0)

			l.broadcastWorldSound(w, packet.SoundItemUseOn, float32(x)+.5, float32(y)+.5, float32(z)+.5, oldID)
		}
		return true
	}
	return false
}

func (l *Engine) publishFarmingInWorld(w *world.World, e *farming.Engine) {
	if w == nil || w == world.Default {
		l.publishFarming(e)
		return
	}
	const maxBatch = 64
	for start := 0; start < len(e.Changes); start += maxBatch {
		end := start + maxBatch
		if end > len(e.Changes) {
			end = len(e.Changes)
		}
		pkts := make([][]byte, 0, end-start)
		for _, c := range e.Changes[start:end] {
			pkts = append(pkts, packet.UpdateBlock(c.X, c.Y, c.Z, c.ID, c.Meta))
		}
		if len(pkts) > 0 {
			l.broadcastInWorld(w, pkts...)
		}
	}
	wn := worldNameFor(w)
	for _, d := range e.Drops {
		l.spawnDroppedItemInWorld(wn, item.Stack{ID: d.ID, Damage: d.Meta, Count: d.Count}, float32(d.X)+.5, float32(d.Y)+.35, float32(d.Z)+.5, 0, .12, 0, 0)
	}
}

func (l *Engine) spawnFarmingHarvest(sess *Session, blockID, meta, x, y, z int32) bool {
	drops, ok := item.FarmingDrops(blockID, meta, nil)
	if !ok {
		return false
	}
	if sess != nil && sess.GameMode() == 1 {
		return true
	}
	wn := ""
	if sess != nil {
		wn = sess.WorldName()
	}
	for _, drop := range drops {
		l.spawnDroppedItemInWorld(wn, drop, float32(x)+.5, float32(y)+.35, float32(z)+.5, 0, .12, 0, 0)
	}
	return true
}

func (l *Engine) trampleFarmlandOnLanding(s *Session, x, y, z float32, wasOnGround, onGround bool, verticalMove float32) {
	if wasOnGround || !onGround || verticalMove >= 0 || s.GameMode() == 3 {
		return
	}
	s.mu.Lock()

	fall := s.fallDistance - verticalMove
	s.mu.Unlock()
	if fall < 0.5 {
		return
	}
	bx := int32(math.Floor(float64(x)))
	by := int32(math.Floor(float64(y - 0.05)))
	bz := int32(math.Floor(float64(z)))
	if l.worldOf(s).GetBlock(bx, by, bz) != farming.Farmland {
		return
	}
	chance := float64(fall - .5)
	if chance <= 0 || rand.Float64() >= chance {
		return
	}
	l.applyBlock(s, bx, by, bz, 3, 0)
}
