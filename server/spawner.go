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

	"ControCarro/config"
	"ControCarro/item"
	"ControCarro/mobs"
	"ControCarro/packet"
	"ControCarro/world"
)

func (l *Engine) configureSpawnerFromEgg(s *Session, x, y, z int32, egg item.Stack) {
	typ := mobs.Species(egg.Damage)
	if !mobs.Valid(typ) {
		return
	}
	w := l.worldOf(s)
	if w.GetBlock(x, y, z) != world.BlockMobSpawner {
		return
	}
	st := w.SpawnerStateAt(x, y, z)
	st.EntityID = int32(typ)
	st.Delay = 20
	w.SetSpawnerState(x, y, z, st)
	l.broadcastInWorld(w, packet.BlockEntityData(x, y, z, w.SpawnerTileNBT(x, y, z)))
	l.broadcastWorldLevelEvent(w, packet.LevelEventSoundPop, float32(x)+0.5, float32(y)+0.5, float32(z)+0.5, 0)
	if s.GameMode() != 1 {
		if l.consumeHeldItem(s, egg.ID, egg.Damage, 1) {
			l.sendInventoryContent(s)
		}
	}
}

func (l *Engine) tickSpawners(tick int64, sessions []*Session) {
	if l.mobs == nil || tick%20 != 0 || len(sessions) == 0 {
		return
	}
	spawners := world.Default.ActiveSpawners()
	if len(spawners) == 0 {
		return
	}
	allMobs := l.mobs.Snapshot()
	maxMobs := config.Core.World.MaxMobs

	for _, sp := range spawners {
		if world.Default.GetBlock(sp.X, sp.Y, sp.Z) != world.BlockMobSpawner {
			world.Default.ClearSpawnerState(sp.X, sp.Y, sp.Z)
			continue
		}
		kind := mobs.Species(sp.State.EntityID)
		if !mobs.Valid(kind) {
			continue
		}
		if config.Properties.Difficulty == 0 && !mobs.IsPassive(kind) {
			continue
		}

		reqR := float32(sp.State.RequiredPlayerRange)
		if reqR <= 0 {
			reqR = 16
		}
		reqR2 := reqR * reqR
		cx, cy, cz := float32(sp.X)+0.5, float32(sp.Y)+0.5, float32(sp.Z)+0.5
		playerNear := false
		for _, s := range sessions {
			if s == nil || s.isClosed() || s.State() != StateSpawned || s.IsDead() || s.GameMode() == 3 {
				continue
			}
			if l.worldOf(s) != world.Default {
				continue
			}
			px, py, pz := s.Position()
			dx, dy, dz := px-cx, py-cy, pz-cz
			if dx*dx+dy*dy+dz*dz <= reqR2 {
				playerNear = true
				break
			}
		}
		if !playerNear {
			continue
		}

		delay := sp.State.Delay - 20
		if delay > 0 {
			world.Default.UpdateSpawnerDelay(sp.X, sp.Y, sp.Z, delay)
			continue
		}

		minD := int(sp.State.MinSpawnDelay)
		maxD := int(sp.State.MaxSpawnDelay)
		if minD < 20 {
			minD = 200
		}
		if maxD < minD {
			maxD = minD
		}
		nextDelay := int16(minD)
		if maxD > minD {
			nextDelay = int16(minD + rand.Intn(maxD-minD+1))
		}
		world.Default.UpdateSpawnerDelay(sp.X, sp.Y, sp.Z, nextDelay)

		if maxMobs > 0 && len(allMobs) >= maxMobs {
			continue
		}

		maxNearby := int(sp.State.MaxNearbyEntities)
		if maxNearby <= 0 {
			maxNearby = 6
		}
		nearby := 0
		for _, m := range allMobs {
			if m.Type != kind || !m.Living() {
				continue
			}
			dx := m.X - cx
			dy := m.Y - cy
			dz := m.Z - cz
			if dx < 0 {
				dx = -dx
			}
			if dy < 0 {
				dy = -dy
			}
			if dz < 0 {
				dz = -dz
			}
			if dx <= 4.5 && dy <= 4.5 && dz <= 4.5 {
				nearby++
			}
		}
		if nearby >= maxNearby {
			continue
		}

		spawnCount := int(sp.State.SpawnCount)
		if spawnCount <= 0 {
			spawnCount = 4
		}
		spawnRange := float32(sp.State.SpawnRange)
		if spawnRange <= 0 {
			spawnRange = 4
		}

		for i := 0; i < spawnCount; i++ {
			if nearby >= maxNearby || (maxMobs > 0 && len(allMobs) >= maxMobs) {
				break
			}
			sx := cx + (rand.Float32()*2-1)*spawnRange
			sy := float32(sp.Y + int32(rand.Intn(3)) - 1)
			sz := cz + (rand.Float32()*2-1)*spawnRange
			if sy <= 1 || sy >= float32(world.Height-3) {
				continue
			}
			candidate := mobs.Mob{Type: kind, X: sx, Y: sy, Z: sz}
			if !mobWorldClear(candidate, sx, sy, sz) {
				continue
			}
			if id, ok := l.spawnMob(kind, sx, sy, sz, false); ok {
				if m, found := l.mobs.Get(id); found {
					allMobs = append(allMobs, m)
				}
				nearby++
				l.broadcastWorldLevelEvent(world.Default, 2004, sx, sy+0.5, sz, 0)
			}
		}
	}
}
