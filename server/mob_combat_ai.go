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

	"ControCarro/mobs"
	"ControCarro/world"
)

func hostileMeleeRangeSq(kind mobs.Species) float32 {
	switch kind {
	case mobs.Zombie:
		return 2.1
	case mobs.Spider:
		return 2.2
	default:
		return 0
	}
}

func hostileMeleeDamage(kind mobs.Species, difficulty int) float32 {
	if difficulty < 1 || difficulty > 3 {
		return 0
	}
	if kind == mobs.Zombie {
		return [...]float32{0, 2, 3, 4}[difficulty]
	}
	if kind == mobs.Spider {
		return [...]float32{0, 2, 2, 3}[difficulty]
	}
	return 0
}

const hostileMeleeCooldown int32 = 24

const skeletonBowRangeSq float32 = 55
const skeletonBowCooldown int32 = 24

func skeletonMayShoot(attackCooldown int32, distanceSq float32, canSee, facing bool, roll int) bool {
	return attackCooldown <= 0 && distanceSq <= skeletonBowRangeSq && canSee && facing && roll < 3
}

func skeletonKeepDistance(distanceSq float32, canSee bool) bool {
	return canSee && distanceSq <= 6.5*6.5
}

const maxMobRoutesPerAITick = 8

func mobNeedsPath(m mobs.Mob, goalX, goalZ float32) bool {
	if m.PathRetryTicks <= 0 {
		return true
	}
	dx, dz := goalX-m.NavGoalX, goalZ-m.NavGoalZ
	return dx*dx+dz*dz > 4
}

func spiderTryWallClimb(m *mobs.Mob, towardX, towardZ float32) bool {
	if m == nil || m.Type != mobs.Spider {
		return false
	}
	dx, dz := towardX-m.X, towardZ-m.Z
	length := float32(math.Hypot(float64(dx), float64(dz)))
	if length < .2 {
		return false
	}

	faceX := m.X + dx/length*.89
	faceZ := m.Z + dz/length*.89
	bx := int32(math.Floor(float64(faceX)))
	by := int32(math.Floor(float64(m.Y + .4)))
	bz := int32(math.Floor(float64(faceZ)))
	if mobBlockPassable(world.Default.GetBlock(bx, by, bz)) {
		return false
	}
	const rise float32 = .20
	if !mobWorldClear(*m, m.X, m.Y+rise, m.Z) {
		return false
	}
	m.Y += rise
	m.JumpTicks = 4
	m.NavTicks = 0
	return true
}

func mobHostileTargetDistanceSq(m mobs.Mob, x, y, z float32) float32 {
	dx, dy, dz := m.X-x, m.Y-y, m.Z-z
	return dx*dx + dy*dy + dz*dz
}

func skeletonArrowVelocity(sx, sy, sz, tx, ty, tz float32) (vx, vy, vz float32, ok bool) {
	dx, dz := float64(tx-sx), float64(tz-sz)
	horizontal := math.Hypot(dx, dz)
	if horizontal < .4 {
		return 0, 0, 0, false
	}

	flight := math.Max(1, horizontal/.68)
	series := (1 - math.Pow(.99, flight)) / .01
	if series < .01 {
		return 0, 0, 0, false
	}
	vx = float32(dx / series)
	vz = float32(dz / series)
	vy = float32((float64(ty-sy) + 2*(flight-series)) / series)
	return vx, vy, vz, true
}

func skeletonAttackRoll() int { return rand.Intn(32) }

func zombieBurnDuration(difficulty int) int32 {
	if difficulty < 1 {
		return 2
	}
	if difficulty > 3 {
		difficulty = 3
	}
	return int32(difficulty * 2)
}

func creeperKeepFuse(m mobs.Mob, x, y, z float32) bool {
	dx, dz := m.X-x, m.Z-z
	return dx*dx+dz*dz <= 36 &&
		mobLineOfSight(m.X, m.Y+mobsHeight(m)*.5, m.Z, x, y+.9, z)
}

func creeperBlastDamage(difficulty int, dist float64) float32 {
	if dist >= 6.0 {
		return 0
	}
	base := float64(30)
	switch difficulty {
	case 0:
		return 0
	case 1:
		base = 18
	case 2:
		base = 30
	case 3:
		base = 45
	}
	dmg := base * (1.0 - dist/6.0)
	if dmg < 1 {
		return 1
	}
	return float32(dmg)
}

func spiderTryPounce(m *mobs.Mob, tx, ty, tz float32) bool {
	if m == nil || m.Type != mobs.Spider || m.LeapCooldown > 0 || m.JumpTicks > 0 {
		return false
	}
	dx, dy, dz := tx-m.X, ty-m.Y, tz-m.Z
	horizSq := dx*dx + dz*dz
	if horizSq < 3.2 || horizSq > 16.0 || dy < -1.5 || dy > 2.0 {
		return false
	}
	if !mobLineOfSight(m.X, m.Y+.6, m.Z, tx, ty+1.0, tz) {
		return false
	}
	dist := float32(math.Hypot(float64(dx), float64(dz)))
	if dist < 0.1 {
		return false
	}
	nx := m.X + dx/dist*0.55
	nz := m.Z + dz/dist*0.55
	ny := m.Y + 0.40
	if !mobWorldClear(*m, nx, ny, nz) {
		return false
	}
	m.X, m.Y, m.Z = nx, ny, nz
	m.Yaw = yawTo(m.X, m.Z, tx, tz)
	m.JumpTicks = 10
	m.LeapCooldown = 44
	m.NavTicks = 0
	return true
}

func pitchTo(fromX, fromY, fromZ, toX, toY, toZ float32) float32 {
	dx, dy, dz := float64(toX-fromX), float64(toY-fromY), float64(toZ-fromZ)
	horiz := math.Hypot(dx, dz)
	if horiz < 0.05 {
		return 0
	}
	p := float32(-math.Atan2(dy, horiz) * 180 / math.Pi)
	if p > 45 {
		p = 45
	}
	if p < -45 {
		p = -45
	}
	return p
}
