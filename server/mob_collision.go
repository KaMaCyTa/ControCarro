//   _____            _             _____
//  / ____|          | |           / ____|
// | |     ___  _ __ | |_ _ __ ___| |     __ _ _ __ _ __ ___
// | |    / _ \| '_ \| __| '__/ _ \ |    / _` | '__| '__/ _ \
// | |___| (_) | | | | |_| | | (_) | |___| (_| | |  | | | (_) |
//  \_____\___/|_| |_|\__|_|  \___/ \_____\__,_|_|  |_|  \___/
// author: vk.com/kamacyta

package server

import (
	"ControCarro/block"
	"ControCarro/mobs"
	"ControCarro/world"
	"math"
)

func mobWorldClear(m mobs.Mob, x, y, z float32) bool {
	d, ok := mobs.Info(m.Type)
	if !ok {
		return false
	}
	scale := float64(1)
	if m.Baby {
		scale = .5
	}
	r := float64(d.Width)*scale/2 + .035
	h := float64(d.Height) * scale
	return !world.Default.Collides(block.Box(float64(x)-r, float64(y)+.02, float64(z)-r,
		float64(x)+r, float64(y)+h-.02, float64(z)+r))
}

func mobActorClear(self mobs.Mob, x, y, z float32, nearby []mobs.Mob, sessions []*Session) bool {
	d, ok := mobs.Info(self.Type)
	if !ok {
		return false
	}
	w := d.Width
	h := d.Height
	if self.Baby {
		w *= .5
		h *= .5
	}
	for _, other := range nearby {
		if other.ID == self.ID || !other.Living() {
			continue
		}
		od, ok := mobs.Info(other.Type)
		if !ok {
			continue
		}
		ow, oh := od.Width, od.Height
		if other.Baby {
			ow *= .5
			oh *= .5
		}
		radius := (w+ow)*.5 + .04
		if y < other.Y+oh && y+h > other.Y &&
			mobCollisionOverlap(x, z, other.X, other.Z, radius) >= mobCollisionOverlap(self.X, self.Z, other.X, other.Z, radius)-.0001 &&
			mobCollisionOverlap(x, z, other.X, other.Z, radius) > 0 {
			return false
		}
	}
	for _, s := range sessions {
		if s.State() != StateSpawned || s.IsDead() || s.isClosed() || s.GameMode() == 3 {
			continue
		}
		px, py, pz := s.Position()
		radius := w*.5 + .3 + .04
		if y < py+1.8 && y+h > py &&
			mobCollisionOverlap(x, z, px, pz, radius) >= mobCollisionOverlap(self.X, self.Z, px, pz, radius)-.0001 &&
			mobCollisionOverlap(x, z, px, pz, radius) > 0 {
			return false
		}
	}
	return true
}

func mobCollisionOverlap(x, z, ox, oz, radius float32) float32 {
	dx := radius - float32(math.Abs(float64(x-ox)))
	dz := radius - float32(math.Abs(float64(z-oz)))
	if dx <= 0 || dz <= 0 {
		return 0
	}
	return dx * dz
}

func mobHazardAt(x, y, z float32) bool {
	bx := int32(math.Floor(float64(x)))
	by := int32(math.Floor(float64(y)))
	bz := int32(math.Floor(float64(z)))
	for _, checkY := range [...]int32{by, by - 1} {
		if checkY < 0 || checkY >= world.Height {
			continue
		}
		id := world.Default.GetBlock(bx, checkY, bz)
		if id == 10 || id == 11 || id == 51 || id == 81 {
			return true
		}
	}
	return false
}

func mobInWater(m mobs.Mob) bool {
	bx := int32(math.Floor(float64(m.X)))
	bz := int32(math.Floor(float64(m.Z)))
	y0 := int32(math.Floor(float64(m.Y + 0.1)))
	y1 := int32(math.Floor(float64(m.Y + mobsHeight(m)*0.55)))
	for _, by := range [...]int32{y0, y1} {
		if by < 0 || by >= world.Height {
			continue
		}
		id := world.Default.GetBlock(bx, by, bz)
		if id == 8 || id == 9 {
			return true
		}
	}
	return false
}

func mobSafeFooting(m mobs.Mob, x, y, z float32) bool {
	def, ok := mobs.Info(m.Type)
	if !ok {
		return false
	}
	r := def.Width * .34
	if m.Baby {
		r *= .5
	}
	if r > .36 {
		r = .36
	}
	points := [][2]float32{{0, 0}, {r, r}, {r, -r}, {-r, r}, {-r, -r}}
	supported := 0
	for _, p := range points {
		if mobGround(x+p[0], y, z+p[1]) {
			supported++
		}
	}
	return supported >= 4
}

func mobSunExposed(m mobs.Mob) bool {
	day := world.Time() % 24000
	if day < 0 || day >= 12000 {
		return false
	}
	x, z := int32(math.Floor(float64(m.X))), int32(math.Floor(float64(m.Z)))
	return world.Default.HighestBlock(x, z) < int32(math.Floor(float64(m.Y+mobsHeight(m))))
}
func mobsHeight(m mobs.Mob) float32 {
	d, _ := mobs.Info(m.Type)
	if m.Baby {
		return d.Height * .5
	}
	return d.Height
}

func mobLineOfSight(x1, y1, z1, x2, y2, z2 float32) bool {
	dx, dy, dz := x2-x1, y2-y1, z2-z1
	d := math.Sqrt(float64(dx*dx + dy*dy + dz*dz))
	n := int(math.Ceil(d * 5))
	if n <= 2 {
		return true
	}
	for i := 2; i < n-1; i++ {
		t := float64(i) / float64(n)
		if world.Default.PointCollides(float64(x1)+float64(dx)*t, float64(y1)+float64(dy)*t, float64(z1)+float64(dz)*t) {
			return false
		}
	}
	return true
}

func undeadShelter(m mobs.Mob) (float32, float32, bool) {
	return skeletonShelter(m)
}

func skeletonShelter(m mobs.Mob) (float32, float32, bool) {
	origin := mobNode{X: int32(math.Floor(float64(m.X))), Y: int32(math.Round(float64(m.Y))), Z: int32(math.Floor(float64(m.Z)))}
	q := []mobNode{origin}
	seen := map[mobNode]bool{origin: true}
	dirs := [4][2]int32{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}
	for i := 0; i < len(q) && i < 180; i++ {
		node := q[i]
		if node != origin && standableMobNode(m, node) &&
			(world.Default.HighestBlock(node.X, node.Z) >= node.Y+int32(math.Ceil(float64(mobsHeight(m)))) ||
				block.IsFluid(world.Default.GetBlock(node.X, node.Y, node.Z))) {
			return float32(node.X) + .5, float32(node.Z) + .5, true
		}
		for _, dir := range dirs {
			x, z := node.X+dir[0], node.Z+dir[1]
			if absMob(x-origin.X) > 7 || absMob(z-origin.Z) > 7 {
				continue
			}
			for _, dy := range []int32{0, 1, -1, -2} {
				next := mobNode{X: x, Y: node.Y + dy, Z: z}
				if seen[next] || !standableMobNode(m, next) {
					continue
				}
				seen[next] = true
				q = append(q, next)
				break
			}
		}
	}
	return 0, 0, false
}

func mobKnockback(m mobs.Mob, attackerX, attackerZ float32) (mobs.Mob, bool) {
	dx, dz := m.X-attackerX, m.Z-attackerZ
	length := float32(math.Hypot(float64(dx), float64(dz)))
	if length < .001 {
		dx, dz, length = 0, 1, 1
	}
	stepX, stepZ := dx/length*.38, dz/length*.38
	nx, nz := m.X+stepX, m.Z+stepZ
	if mobWorldClear(m, nx, m.Y, nz) {
		m.X, m.Z = nx, nz
		return m, true
	}
	moved := false
	if mobWorldClear(m, nx, m.Y, m.Z) {
		m.X = nx
		moved = true
	}
	if mobWorldClear(m, m.X, m.Y, nz) {
		m.Z = nz
		moved = true
	}
	return m, moved
}

func applyMobKnockbackStep(m *mobs.Mob) bool {
	if m == nil {
		return false
	}
	if m.KnockbackTicks <= 0 && math.Abs(float64(m.KnockbackY)) < 0.005 &&
		math.Abs(float64(m.KnockbackX)) < 0.005 && math.Abs(float64(m.KnockbackZ)) < 0.005 {
		m.KnockbackX, m.KnockbackY, m.KnockbackZ = 0, 0, 0
		return false
	}
	moved := false

	if m.KnockbackY > 0.005 {
		for _, frac := range [...]float32{1.0, 0.5, 0.25} {
			ny := m.Y + m.KnockbackY*frac
			if mobWorldClear(*m, m.X, ny, m.Z) {
				m.Y = ny
				moved = true
				break
			}
		}
		m.KnockbackY -= 0.16
	} else if m.KnockbackY < -0.005 {
		fall := -m.KnockbackY
		if fall > 0.45 {
			fall = 0.45
		}
		descended := false
		for _, frac := range [...]float32{1.0, 0.5, 0.25, 0.1} {
			ny := m.Y - fall*frac
			if mobWorldClear(*m, m.X, ny, m.Z) {
				m.Y = ny
				m.FallDist += fall * frac
				moved = true
				descended = true
				break
			}
		}
		if !descended || mobGround(m.X, m.Y, m.Z) {
			m.KnockbackY = 0
		} else {
			m.KnockbackY -= 0.14
		}
	}

	if math.Abs(float64(m.KnockbackX)) > 0.01 {
		nx := m.X + m.KnockbackX
		if mobWorldClear(*m, nx, m.Y, m.Z) {
			m.X = nx
			moved = true
		} else if m.KnockbackY > 0 && mobWorldClear(*m, nx, m.Y+0.5, m.Z) {
			m.X = nx
			m.Y += 0.5
			moved = true
		} else {
			m.KnockbackX = 0
		}
	}
	if math.Abs(float64(m.KnockbackZ)) > 0.01 {
		nz := m.Z + m.KnockbackZ
		if mobWorldClear(*m, m.X, m.Y, nz) {
			m.Z = nz
			moved = true
		} else if m.KnockbackY > 0 && mobWorldClear(*m, m.X, m.Y+0.5, nz) {
			m.Z = nz
			m.Y += 0.5
			moved = true
		} else {
			m.KnockbackZ = 0
		}
	}

	m.KnockbackX *= 0.62
	m.KnockbackZ *= 0.62
	if math.Abs(float64(m.KnockbackX)) < 0.01 {
		m.KnockbackX = 0
	}
	if math.Abs(float64(m.KnockbackZ)) < 0.01 {
		m.KnockbackZ = 0
	}
	if m.KnockbackTicks <= 0 && mobGround(m.X, m.Y, m.Z) {
		m.KnockbackX, m.KnockbackY, m.KnockbackZ = 0, 0, 0
	}
	return moved
}

func mobSeparate(m *mobs.Mob, nearby []mobs.Mob, sessions []*Session) bool {
	def, ok := mobs.Info(m.Type)
	if !ok {
		return false
	}
	width, height := def.Width, def.Height
	if m.Baby {
		width *= .5
		height *= .5
	}
	for _, other := range nearby {
		if other.ID == m.ID || !other.Living() {
			continue
		}
		od, ok := mobs.Info(other.Type)
		if !ok {
			continue
		}
		ow, oh := od.Width, od.Height
		if other.Baby {
			ow *= .5
			oh *= .5
		}
		radius := (width+ow)/2 + .06
		if float32(math.Abs(float64(m.X-other.X))) >= radius || float32(math.Abs(float64(m.Z-other.Z))) >= radius || m.Y >= other.Y+oh || m.Y+height <= other.Y {
			continue
		}
		dx, dz := m.X-other.X, m.Z-other.Z
		length := float32(math.Hypot(float64(dx), float64(dz)))
		if length < .01 {
			if m.ID < other.ID {
				dx = 1
			} else {
				dx = -1
			}
			dz = 0
			length = 1
		}
		nx, nz := m.X+dx/length*.14, m.Z+dz/length*.14
		if mobWorldClear(*m, nx, m.Y, nz) && mobGround(nx, m.Y, nz) {
			m.X, m.Z = nx, nz
			return true
		}
	}
	for _, s := range sessions {
		if s.isClosed() || s.IsDead() || s.State() != StateSpawned || s.GameMode() == 3 {
			continue
		}
		px, py, pz := s.Position()
		radius := width/2 + .3 + .06
		if float32(math.Abs(float64(m.X-px))) >= radius || float32(math.Abs(float64(m.Z-pz))) >= radius || m.Y >= py+1.8 || m.Y+height <= py {
			continue
		}
		dx, dz := m.X-px, m.Z-pz
		length := float32(math.Hypot(float64(dx), float64(dz)))
		if length < .01 {
			dx, dz, length = 1, 0, 1
		}
		nx, nz := m.X+dx/length*.14, m.Z+dz/length*.14
		if mobWorldClear(*m, nx, m.Y, nz) && mobGround(nx, m.Y, nz) {
			m.X, m.Z = nx, nz
			return true
		}
	}
	return false
}
