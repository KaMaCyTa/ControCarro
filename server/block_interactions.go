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

	"ControCarro/block"
	"ControCarro/packet"
	"ControCarro/world"
)

func scheduleBlockRelease(x, y, z, blockID int32, delayTicks int64) {
	pos := [3]int32{x, y, z}

	world.Default.CancelTick(world.ScheduledBlockRelease, pos)
	world.Default.ScheduleTick(world.ScheduledBlockRelease, pos, blockID, delayTicks)
}

func (l *Engine) tickBlockReleases(events []world.ScheduledTick) {
	for _, event := range events {
		if event.Kind != world.ScheduledBlockRelease {
			continue
		}
		x, y, z := event.Pos[0], event.Pos[1], event.Pos[2]
		id := event.Data
		if world.Default.GetBlock(x, y, z) != id {
			continue
		}
		meta := world.Default.GetMeta(x, y, z)
		var next int32
		switch {
		case block.IsButton(id) || id == block.Lever:
			next = meta &^ 0x08
		case block.IsPressurePlate(id):
			next = 0
		default:
			continue
		}
		if next == meta {
			continue
		}
		world.Default.SetBlock(x, y, z, id, next)
		l.broadcastInWorld(world.Default, packet.UpdateBlock(x, y, z, id, next))
		l.propagateRedstone(x, y, z)
		if block.IsButton(id) {
			l.broadcastWorldLevelEvent(world.Default, packet.LevelEventRedstoneTrigger, float32(x)+0.5, float32(y)+0.5, float32(z)+0.5, 0)
		}
	}
}

func (l *Engine) activateInteractiveBlock(sess *Session, x, y, z, id int32) bool {
	w := l.worldOf(sess)
	meta := w.GetMeta(x, y, z)
	dir := block.DirectionFromYaw(func() float32 { yaw, _ := sess.Rotation(); return yaw }())

	if block.IsWoodenDoor(id) && meta&0x08 != 0 {
		if y <= 0 || w.GetBlock(x, y-1, z) != id {
			return true
		}
		y--
		meta = w.GetMeta(x, y, z)
	}

	newMeta, changed, releaseTicks := block.Activate(id, meta, dir)
	if !changed {
		return block.IsWoodenDoor(id) || block.IsFenceGate(id) || block.IsButton(id) || id == block.Lever || id == block.WoodenTrapdoor
	}

	w.SetBlock(x, y, z, id, newMeta)
	l.broadcastInWorld(w, packet.UpdateBlock(x, y, z, id, newMeta))
	if w == world.Default {
		l.propagateRedstone(x, y, z)
	}

	if block.IsWoodenDoor(id) || block.IsFenceGate(id) || id == block.WoodenTrapdoor {
		l.broadcastWorldLevelEvent(w, packet.LevelEventSoundDoor, float32(x)+0.5, float32(y)+0.5, float32(z)+0.5, 0)
	} else {
		l.broadcastWorldLevelEvent(w, packet.LevelEventRedstoneTrigger, float32(x)+0.5, float32(y)+0.5, float32(z)+0.5, 0)
	}

	if releaseTicks > 0 && w == world.Default {
		scheduleBlockRelease(x, y, z, id, int64(releaseTicks))
	}
	return true
}

func (l *Engine) tickPressurePlates(sessions []*Session) {
	for _, sess := range sessions {
		if sess == nil || sess.isClosed() || sess.State() != StateSpawned || sess.IsDead() {
			continue
		}
		w := l.worldOf(sess)
		x, y, z := sess.Position()
		bx := int32(math.Floor(float64(x)))
		by := int32(math.Floor(float64(y + 0.05)))
		bz := int32(math.Floor(float64(z)))

		id := w.GetBlock(bx, by, bz)
		if !block.IsPressurePlate(id) {
			continue
		}

		meta := w.GetMeta(bx, by, bz)
		if meta == 0 {

			w.SetBlock(bx, by, bz, id, 1)
			l.broadcastInWorld(w, packet.UpdateBlock(bx, by, bz, id, 1))
			if w == world.Default {
				l.propagateRedstone(bx, by, bz)
			}
			l.broadcastWorldLevelEvent(w, packet.LevelEventSoundClick, float32(bx)+0.5, float32(by)+0.5, float32(bz)+0.5, 0)
		}

		if w == world.Default {
			scheduleBlockRelease(bx, by, bz, id, 4)
		}
	}
}
