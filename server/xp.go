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

	ccentity "ControCarro/entity"
	"ControCarro/packet"
)

const xpOrbEntityType = 69
const xpOrbLifetimeTicks = 1200
const xpOrbRange = 6.0
const xpOrbPickupDistance = 1.3

type xpOrb struct {
	EntityID   int32
	Experience int32
	X, Y, Z    float32
	VX, VY, VZ float32
	Age        int32
	WorldName  string
}

func xpLevelRequirement(level int32) int32 {
	if level < 0 {
		return 7
	}
	if level <= 16 {
		return 2*level + 7
	}
	if level <= 31 {
		return 5*level - 38
	}
	return 9*level - 158
}

func xpTotalRequirement(level int32) int32 {
	if level <= 0 {
		return 0
	}
	if level <= 16 {
		return level*level + 6*level
	}
	if level <= 31 {
		return (5*level*level-81*level)/2 + 360
	}
	return (9*level*level-325*level)/2 + 2220
}

func xpFromTotal(total int32) (int32, float32) {
	if total <= 0 {
		return 0, 0
	}
	lo, hi := int32(0), int32(21863)
	for lo < hi {
		mid := lo + (hi-lo+1)/2
		if xpTotalRequirement(mid) <= total {
			lo = mid
		} else {
			hi = mid - 1
		}
	}
	level := lo
	req := xpLevelRequirement(level)
	if req <= 0 {
		return level, 0
	}
	progress := float32(total-xpTotalRequirement(level)) / float32(req)
	if progress < 0 {
		progress = 0
	}
	if progress > 1 {
		progress = 1
	}
	return level, progress
}

func (s *Session) XPState() (level, total int32, progress float32) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.xpLevel, s.xpTotal, s.xpProgress
}

func (s *Session) addXP(amount int32) (level, total int32, progress float32) {
	if amount <= 0 {
		return s.XPState()
	}
	s.mu.Lock()
	if s.xpTotal > math.MaxInt32-amount {
		s.xpTotal = math.MaxInt32
	} else {
		s.xpTotal += amount
	}
	filled := int32(float32(xpLevelRequirement(s.xpLevel)) * s.xpProgress)
	remaining := filled + amount
	for s.xpLevel < 21863 {
		required := xpLevelRequirement(s.xpLevel)
		if remaining < required {
			break
		}
		remaining -= required
		s.xpLevel++
	}
	required := xpLevelRequirement(s.xpLevel)
	if required > 0 {
		s.xpProgress = float32(remaining) / float32(required)
	} else {
		s.xpProgress = 0
	}
	if s.xpProgress > 1 {
		s.xpProgress = 1
	}
	level, total, progress = s.xpLevel, s.xpTotal, s.xpProgress
	s.mu.Unlock()
	return
}

func (s *Session) addXPLevels(amount int32) (level, total int32, progress float32) {
	s.mu.Lock()
	s.xpLevel += amount
	if s.xpLevel < 0 {
		s.xpLevel = 0
	}
	if s.xpLevel > 24791 {
		s.xpLevel = 24791
	}
	level, total, progress = s.xpLevel, s.xpTotal, s.xpProgress
	s.mu.Unlock()
	return
}

func (s *Session) resetXP() int32 {
	s.mu.Lock()
	old := s.xpTotal
	s.xpLevel = 0
	s.xpTotal = 0
	s.xpProgress = 0
	s.mu.Unlock()
	return old
}

func (s *Session) canPickupXP(now time.Time) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.xpPickupAt.IsZero() || now.Sub(s.xpPickupAt) >= 300*time.Millisecond
}

func (s *Session) markXPPickup(now time.Time) {
	s.mu.Lock()
	s.xpPickupAt = now
	s.mu.Unlock()
}

func (l *Engine) spawnXPOrb(x, y, z float32, experience int32) {
	l.spawnXPOrbInWorld("", x, y, z, experience)
}

func (l *Engine) spawnXPOrbInWorld(worldName string, x, y, z float32, experience int32) {
	if experience <= 0 || l.entities == nil {
		return
	}
	w := l.dropWorld(worldName)
	managed := l.entities.Spawn(ccentity.KindExperience, ccentity.Vec3{X: x, Y: y + 0.5, Z: z})
	orb := &xpOrb{EntityID: managed.ID, Experience: experience, X: x, Y: y + 0.5, Z: z, WorldName: worldName}
	rt := l.rtState()
	rt.xpOrbsMu.Lock()
	rt.xpOrbs[orb.EntityID] = orb
	rt.xpOrbsMu.Unlock()
	l.broadcastInWorld(w, packet.AddEntity(orb.EntityID, xpOrbEntityType, orb.X, orb.Y, orb.Z, 0, 0, 0, 0, 0))
}

func (l *Engine) sendExistingXPOrbs(sess *Session) {
	sw := l.worldOf(sess)
	rt := l.rtState()
	rt.xpOrbsMu.Lock()
	packets := make([][]byte, 0, len(rt.xpOrbs))
	for _, orb := range rt.xpOrbs {
		if l.dropWorld(orb.WorldName) != sw {
			continue
		}
		packets = append(packets, packet.AddEntity(orb.EntityID, xpOrbEntityType, orb.X, orb.Y, orb.Z, orb.VX, orb.VY, orb.VZ, 0, 0))
	}
	rt.xpOrbsMu.Unlock()
	if len(packets) > 0 {
		l.sendPackets(sess, packets...)
	}
}

func (l *Engine) updateXPOrbs(now time.Time) {
	sessions := l.sessions.all()
	type movedOrb struct {
		id         int32
		x, y, z    float32
		vx, vy, vz float32
		worldName  string
	}
	type pickup struct {
		id        int32
		sess      *Session
		xp        int32
		x, y, z   float32
		worldName string
	}
	type removedOrb struct {
		id        int32
		worldName string
	}
	moves := make([]movedOrb, 0)
	picks := make([]pickup, 0)
	remove := make([]removedOrb, 0)

	rt := l.rtState()
	rt.xpOrbsMu.Lock()
	for id, orb := range rt.xpOrbs {
		orb.Age++
		if orb.Age > xpOrbLifetimeTicks {
			delete(rt.xpOrbs, id)
			remove = append(remove, removedOrb{id: id, worldName: orb.WorldName})
			continue
		}
		ow := l.dropWorld(orb.WorldName)
		var target *Session
		best := float64(xpOrbRange)
		for _, sess := range sessions {
			if sess.isClosed() || sess.State() != StateSpawned || sess.IsDead() || sess.GameMode() == 3 {
				continue
			}
			if l.worldOf(sess) != ow {
				continue
			}
			px, py, pz := sess.Position()
			dx := float64(px - orb.X)
			dy := float64(py + packet.EyeHeight - 0.2 - orb.Y)
			dz := float64(pz - orb.Z)
			dist := math.Sqrt(dx*dx + dy*dy + dz*dz)
			if dist < best {
				best = dist
				target = sess
			}
		}
		if target != nil && best <= xpOrbPickupDistance && target.canPickupXP(now) {
			delete(rt.xpOrbs, id)
			picks = append(picks, pickup{id: id, sess: target, xp: orb.Experience, x: orb.X, y: orb.Y, z: orb.Z, worldName: orb.WorldName})
			continue
		}
		if target != nil {
			px, py, pz := target.Position()
			dx := float64(px-orb.X) / 8
			dy := float64(py+packet.EyeHeight-0.2-orb.Y) / 8
			dz := float64(pz-orb.Z) / 8
			dist := math.Sqrt(dx*dx + dy*dy + dz*dz)
			if dist > 0 {
				c := 1 - dist
				if c > 0 {
					c *= c
					orb.VX = float32(dx / dist * c * 0.7)
					orb.VY = float32(dy / dist * c * 0.7)
					orb.VZ = float32(dz / dist * c * 0.7)
				}
			}
		}
		orb.VY -= 0.04
		nx, ny, nz := orb.X+orb.VX, orb.Y+orb.VY, orb.Z+orb.VZ
		if ow.PointCollides(float64(nx), float64(ny), float64(nz)) {
			orb.VX *= 0.4
			orb.VZ *= 0.4
			orb.VY = 0
		} else {
			orb.X, orb.Y, orb.Z = nx, ny, nz
		}
		orb.VX *= 0.98
		orb.VY *= 0.98
		orb.VZ *= 0.98
		moves = append(moves, movedOrb{id: id, x: orb.X, y: orb.Y, z: orb.Z, vx: orb.VX, vy: orb.VY, vz: orb.VZ, worldName: orb.WorldName})
	}
	rt.xpOrbsMu.Unlock()

	for _, r := range remove {
		l.entities.Remove(r.id)
		l.broadcastInWorld(l.dropWorld(r.worldName), packet.RemoveEntity(r.id))
	}
	for _, move := range moves {
		l.entities.Update(move.id, func(e *ccentity.Entity) {
			e.Position = ccentity.Vec3{X: move.x, Y: move.y, Z: move.z}
			e.Motion = ccentity.Vec3{X: move.vx, Y: move.vy, Z: move.vz}
		})
		l.broadcastInWorld(l.dropWorld(move.worldName), packet.MoveEntity(move.id, move.x, move.y, move.z))
	}

	type xpBatch struct {
		amount  int32
		x, y, z float32
	}
	groups := make(map[*Session]*xpBatch)
	for _, pick := range picks {
		l.entities.Remove(pick.id)
		l.broadcastInWorld(l.dropWorld(pick.worldName), packet.RemoveEntity(pick.id))
		group := groups[pick.sess]
		if group == nil {
			group = &xpBatch{x: pick.x, y: pick.y, z: pick.z}
			groups[pick.sess] = group
		}
		group.amount += pick.xp
	}
	for sess, group := range groups {
		sess.markXPPickup(now)
		level, _, progress := sess.addXP(group.amount)
		food, saturation, exhaustion := sess.HungerState()
		l.sendPackets(sess,
			packet.LevelEvent(packet.LevelEventSoundOrb, group.x, group.y, group.z, int32(rand.Intn(1001))),
			packet.PlayerAttributes(sess.EntityID, sess.Health(), food, saturation, exhaustion, level, progress),
		)
	}

}

func blockExperience(blockID int32) int32 {
	switch blockID {
	case 16:
		return int32(rand.Intn(3))
	case 56, 129:
		return int32(3 + rand.Intn(5))
	case 21, 153:
		return int32(2 + rand.Intn(4))
	case 73, 74:
		return int32(1 + rand.Intn(5))
	case 52:
		return int32(15 + rand.Intn(29))
	default:
		return 0
	}
}

func (s *Session) spendXPLevels(levels int32) (int32, float32, bool) {
	if levels < 0 {
		return 0, 0, false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.xpLevel < levels {
		return s.xpLevel, s.xpProgress, false
	}
	s.xpLevel -= levels
	within := int32(float32(xpLevelRequirement(s.xpLevel)) * s.xpProgress)
	s.xpTotal = xpTotalRequirement(s.xpLevel) + within
	return s.xpLevel, s.xpProgress, true
}
