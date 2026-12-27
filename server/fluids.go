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
	"time"

	"ControCarro/block"
	"ControCarro/item"
	"ControCarro/packet"
	"ControCarro/world"
)

const maxFluidUpdatesPerTick = 256

func fluidDelay(id int32) time.Duration {
	if block.IsLava(id) {
		return 1500 * time.Millisecond
	}
	return 250 * time.Millisecond
}

func fluidDecayPerBlock(id int32) int32 {
	if block.IsLava(id) {
		return 2
	}
	return 1
}

func scheduleFluid(x, y, z int32, after time.Duration) {
	if y <= 0 || y >= world.Height {
		return
	}
	ticks := int64(0)
	if after > 0 {
		ticks = int64((after + 49*time.Millisecond) / (50 * time.Millisecond))
	}
	world.Default.ScheduleTick(world.ScheduledFluid, [3]int32{x, y, z}, 0, ticks)
}

func scheduleFluidAround(x, y, z int32) {
	for _, d := range [][3]int32{
		{0, 0, 0}, {1, 0, 0}, {-1, 0, 0}, {0, 0, 1}, {0, 0, -1},
		{0, 1, 0}, {0, -1, 0},
	} {
		px, py, pz := x+d[0], y+d[1], z+d[2]
		id := world.Default.GetBlock(px, py, pz)
		if block.IsFluid(id) {
			scheduleFluid(px, py, pz, fluidDelay(id))
		}
	}
}

func sameFluidFamily(a, b int32) bool {
	return (block.IsWater(a) && block.IsWater(b)) || (block.IsLava(a) && block.IsLava(b))
}

func flowingID(id int32) int32 {
	if block.IsWater(id) {
		return block.WaterFlowing
	}
	return block.LavaFlowing
}

func rawFluidDecay(meta int32) int32 { return meta & 0x0f }

func effectiveFluidDecay(meta int32) int32 {
	m := rawFluidDecay(meta)
	if m >= 8 {
		return 0
	}
	return m
}

func fluidSource(id, meta int32) bool {
	return block.IsFluid(id) && rawFluidDecay(meta) == 0
}

func (l *Engine) setFluidBlock(x, y, z, id, meta int32) bool {
	oldID := world.Default.GetBlock(x, y, z)
	oldMeta := world.Default.GetMeta(x, y, z)
	meta &= 0x0f
	if oldID == id && oldMeta == meta {
		return false
	}
	world.Default.SetBlock(x, y, z, id, meta)
	l.broadcastInWorld(world.Default, packet.UpdateBlock(x, y, z, id, meta))
	if oldID == fireBlockID {
		world.Default.CancelTick(world.ScheduledFire, [3]int32{x, y, z})
		l.scheduleFireAround(x, y, z)
	}
	scheduleFluidAround(x, y, z)
	l.settleFarmingAround(x, y, z)
	return true
}

func (l *Engine) mixFluidAt(x, y, z, incomingID int32, downward ...bool) bool {
	isDown := len(downward) > 0 && downward[0]
	cur := world.Default.GetBlock(x, y, z)
	curMeta := rawFluidDecay(world.Default.GetMeta(x, y, z))
	if !(block.IsWater(incomingID) && block.IsLava(cur) || block.IsLava(incomingID) && block.IsWater(cur)) {
		return false
	}

	result := int32(4)
	if block.IsWater(incomingID) && block.IsLava(cur) && curMeta == 0 {
		result = 49
	} else if isDown && block.IsLava(incomingID) && block.IsWater(cur) {
		result = 1
	}
	world.Default.SetBlock(x, y, z, result, 0)
	l.broadcastInWorld(world.Default, packet.UpdateBlock(x, y, z, result, 0))

	pitch := int32(2600 + rand.Intn(800) - rand.Intn(800))
	l.broadcastInWorldNear(world.Default, float32(x)+0.5, float32(z)+0.5, 64, packet.LevelSoundEvent(packet.SoundFizz,
		float32(x)+0.5, float32(y)+0.5, float32(z)+0.5, -1, pitch))
	scheduleFluidAround(x, y, z)
	l.settleFarmingAround(x, y, z)
	return true
}

func (l *Engine) flowInto(x, y, z, fluidID, level int32) bool {
	if y <= 0 || y >= world.Height {
		return false
	}

	level &= 0x0f
	cur := world.Default.GetBlock(x, y, z)
	curMeta := rawFluidDecay(world.Default.GetMeta(x, y, z))

	if block.IsFluid(cur) && !sameFluidFamily(cur, fluidID) {
		return l.mixFluidAt(x, y, z, fluidID, level >= 8)
	}

	if cur == world.BlockAir || (block.Replaceable(cur) && !block.IsFluid(cur)) {
		l.setFluidBlock(x, y, z, flowingID(fluidID), level)
		return true
	}

	if !sameFluidFamily(cur, fluidID) {
		return false
	}

	if fluidSource(cur, curMeta) {
		return false
	}

	incomingEff := effectiveFluidDecay(level)
	currentEff := effectiveFluidDecay(curMeta)
	better := incomingEff < currentEff
	if incomingEff == currentEff {

		better = level >= 8 && curMeta < 8
	}
	if !better {
		return false
	}

	l.setFluidBlock(x, y, z, flowingID(fluidID), level)
	return true
}

func (l *Engine) horizontalFluidState(x, y, z, id int32) (smallest int32, adjacentSources int32) {
	smallest = 1000
	for _, d := range [][2]int32{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
		nx, nz := x+d[0], z+d[1]
		nid := world.Default.GetBlock(nx, y, nz)
		if !sameFluidFamily(id, nid) {
			continue
		}
		nm := rawFluidDecay(world.Default.GetMeta(nx, y, nz))
		if nm == 0 {
			adjacentSources++
		}
		eff := effectiveFluidDecay(nm)
		if eff < smallest {
			smallest = eff
		}
	}
	return smallest, adjacentSources
}

func (l *Engine) updateFluidAt(x, y, z int32) {
	id := world.Default.GetBlock(x, y, z)
	if !block.IsFluid(id) {
		return
	}

	raw := rawFluidDecay(world.Default.GetMeta(x, y, z))
	step := fluidDecayPerBlock(id)

	if raw > 0 {
		smallest, adjacentSources := l.horizontalFluidState(x, y, z, id)
		newDecay := int32(-1)

		aboveID := world.Default.GetBlock(x, y+1, z)
		if sameFluidFamily(id, aboveID) {
			top := rawFluidDecay(world.Default.GetMeta(x, y+1, z))
			newDecay = top | 0x08
		} else if smallest < 1000 {
			newDecay = smallest + step
			if newDecay >= 8 {
				newDecay = -1
			}
		}

		if block.IsWater(id) && adjacentSources >= 2 {
			belowID := world.Default.GetBlock(x, y-1, z)
			belowMeta := rawFluidDecay(world.Default.GetMeta(x, y-1, z))
			if block.SolidSupport(belowID) || (block.IsWater(belowID) && belowMeta == 0) {
				newDecay = 0
			}
		}

		if newDecay != raw {
			if newDecay < 0 {
				l.setFluidBlock(x, y, z, world.BlockAir, 0)
				return
			}
			l.setFluidBlock(x, y, z, flowingID(id), newDecay)
			id = flowingID(id)
			raw = newDecay
		}
	}

	if !block.IsFluid(world.Default.GetBlock(x, y, z)) {
		return
	}
	if block.IsLava(id) && l.gameRuleBool("doFireTick") && rand.Intn(3) == 0 {

		for _, delta := range [...]struct{ x, y, z int32 }{
			{1, 0, 0}, {-1, 0, 0}, {0, 0, 1}, {0, 0, -1}, {0, 1, 0},
		} {
			px, py, pz := x+delta.x, y+delta.y, z+delta.z
			if py > 0 && py < world.Height && fireCanReplace(world.Default.GetBlock(px, py, pz)) {
				if fireHasNearbyFuel(px, py, pz) && fireCanStand(px, py, pz) {
					l.igniteBlock(px, py, pz, 0)
				}
			}
		}
	}

	downLevel := raw | 0x08
	flowedDown := l.flowInto(x, y-1, z, id, downLevel)

	if raw == 0 || !flowedDown {
		adjacent := int32(1)
		if raw < 8 {
			adjacent = raw + step
		}
		if adjacent < 8 {
			for _, d := range [][2]int32{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
				l.flowInto(x+d[0], y, z+d[1], id, adjacent)
			}
		}
	}
}

func (l *Engine) tickFluids(events []world.ScheduledTick) {
	processed := 0
	for _, event := range events {
		if event.Kind != world.ScheduledFluid {
			continue
		}
		if processed >= maxFluidUpdatesPerTick {

			world.Default.ScheduleTick(world.ScheduledFluid, event.Pos, 0, 1)
			continue
		}
		l.updateFluidAt(event.Pos[0], event.Pos[1], event.Pos[2])
		processed++
	}
}

func (l *Engine) handleBucketUse(sess *Session, x, y, z, face, itemID, itemMeta int32) {
	if itemID != block.ItemBucket || !withinReach(sess, x, y, z) {
		return
	}
	w := l.worldOf(sess)

	clicked := w.GetBlock(x, y, z)
	clickedMeta := rawFluidDecay(w.GetMeta(x, y, z))

	if itemMeta == block.BucketMetaEmpty {
		filledDamage, ok := block.BucketDamageForFluid(clicked)
		if !ok || clickedMeta != 0 {
			return
		}

		var sound byte
		if block.IsWater(clicked) {
			sound = packet.SoundBucketFillWater
		} else {
			sound = packet.SoundBucketFillLava
		}

		if sess.GameMode() != 1 {
			if !l.consumeHeldItem(sess, block.ItemBucket, block.BucketMetaEmpty, 1) {
				return
			}
			l.addItemToInventory(sess, item.Stack{ID: block.ItemBucket, Damage: filledDamage, Count: 1})
		}
		if w == world.Default {
			l.setFluidBlock(x, y, z, world.BlockAir, 0)
		} else {
			l.applyBlock(sess, x, y, z, world.BlockAir, 0)
		}
		l.broadcastWorldSound(w, sound, float32(x)+0.5, float32(y)+0.5, float32(z)+0.5, -1)
		return
	}

	fluidID, ok := block.BucketFluid(itemMeta)
	if !ok {
		return
	}

	ox, oy, oz := faceOffset(face)
	px, py, pz := x+ox, y+oy, z+oz
	if py <= 0 || py >= world.Height || !block.Replaceable(w.GetBlock(px, py, pz)) {
		return
	}

	if block.IsWater(fluidID) && sess.Dimension() == int32(world.DimensionNether) {
		if sess.GameMode() != 1 {
			if !l.consumeHeldItem(sess, block.ItemBucket, itemMeta, 1) {
				return
			}
			l.addItemToInventory(sess, item.Stack{ID: block.ItemBucket, Damage: block.BucketMetaEmpty, Count: 1})
		}
		l.broadcastInWorldNear(w, float32(px)+0.5, float32(pz)+0.5, 48,
			packet.LevelSoundEvent(packet.SoundFizz, float32(px)+0.5, float32(py)+0.5, float32(pz)+0.5, -1, 2600))
		return
	}

	sound := byte(packet.SoundBucketEmptyWater)
	if block.IsLava(fluidID) {
		sound = packet.SoundBucketEmptyLava
	}
	if sess.GameMode() != 1 {
		if !l.consumeHeldItem(sess, block.ItemBucket, itemMeta, 1) {
			return
		}
		l.addItemToInventory(sess, item.Stack{ID: block.ItemBucket, Damage: block.BucketMetaEmpty, Count: 1})
	}

	if w == world.Default {
		l.setFluidBlock(px, py, pz, flowingID(fluidID), 0)
		scheduleFluid(px, py, pz, fluidDelay(fluidID))
	} else {
		l.applyBlock(sess, px, py, pz, flowingID(fluidID), 0)
	}
	l.broadcastWorldSound(w, sound, float32(px)+0.5, float32(py)+0.5, float32(pz)+0.5, -1)
}
