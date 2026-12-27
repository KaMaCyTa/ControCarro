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

	ccapi "ControCarro/api"
	"ControCarro/block"
	"ControCarro/combat"
	"ControCarro/entity"
	"ControCarro/item"
	"ControCarro/mobs"
	"ControCarro/packet"
	"ControCarro/world"
)

const (
	blockTNT        int32   = 46
	entityPrimedTNT int32   = 65
	tntFuseTicks    int32   = 80
	tntHalfSize     float32 = 0.49
)

type primedTNT struct {
	id         int32
	x, y, z    float32
	vx, vy, vz float32
	fuse       int32
}

func (l *Engine) igniteTNT(x, y, z, fuseTicks int32) bool {
	if world.Default.GetBlock(x, y, z) != blockTNT || l.entities == nil {
		return false
	}
	if fuseTicks <= 0 {
		fuseTicks = tntFuseTicks
	}
	l.applyBlock(nil, x, y, z, world.BlockAir, 0)

	px, py, pz := float32(x)+0.5, float32(y)+tntHalfSize, float32(z)+0.5
	angle := rand.Float64() * math.Pi * 2
	vx := float32(-math.Sin(angle) * 0.02)
	vz := float32(-math.Cos(angle) * 0.02)
	vy := float32(0.20)

	e := l.entities.Spawn(entity.KindOther, entity.Vec3{X: px, Y: py, Z: pz})
	tnt := &primedTNT{id: e.ID, x: px, y: py, z: pz, vx: vx, vy: vy, vz: vz, fuse: fuseTicks}

	rt := l.rtState()
	rt.tntMu.Lock()
	if rt.tnts == nil {
		rt.tnts = make(map[int32]*primedTNT)
	}
	rt.tnts[e.ID] = tnt
	rt.tntMu.Unlock()

	l.broadcastNear(px, pz, 96,
		packet.AddPrimedTNT(e.ID, px, py, pz, vx, vy, vz, fuseTicks),
		packet.PlaySound("random.fuse", px, py, pz, 1.0, 0.5),
	)
	return true
}

func tntCollides(x, y, z float32) bool {

	const half = float64(tntHalfSize)
	const eps = 1e-3
	fx, fy, fz := float64(x), float64(y), float64(z)
	return world.Default.Collides(block.Box(
		fx-half, fy-half+eps, fz-half,
		fx+half, fy+half-eps, fz+half,
	))
}

func (l *Engine) tickTNT() {
	rt := l.rtState()
	rt.tntMu.Lock()
	if len(rt.tnts) == 0 {
		rt.tntMu.Unlock()
		return
	}
	var exploded []*primedTNT
	var moved []*primedTNT
	for id, t := range rt.tnts {
		t.vy -= 0.04

		ny := t.y + t.vy
		if tntCollides(t.x, ny, t.z) {
			if t.vy < 0 {

				snapped := float32(math.Floor(float64(ny)-float64(tntHalfSize))+1) + tntHalfSize
				if snapped >= ny && snapped <= t.y+0.02 && !tntCollides(t.x, snapped, t.z) {
					t.y = snapped
				} else {
					lo, hi := ny, t.y
					for i := 0; i < 6; i++ {
						mid := (lo + hi) * 0.5
						if tntCollides(t.x, mid, t.z) {
							lo = mid
						} else {
							hi = mid
						}
					}
					if !tntCollides(t.x, hi, t.z) {
						t.y = hi
					}
				}
				t.vx *= 0.7
				t.vz *= 0.7
			}
			t.vy = 0
		} else {
			t.y = ny
		}
		if !tntCollides(t.x+t.vx, t.y, t.z) {
			t.x += t.vx
		} else {
			t.vx = 0
		}
		if !tntCollides(t.x, t.y, t.z+t.vz) {
			t.z += t.vz
		} else {
			t.vz = 0
		}
		t.vx *= 0.98
		t.vz *= 0.98
		t.fuse--
		if t.fuse <= 0 || t.y < 0 {
			delete(rt.tnts, id)
			exploded = append(exploded, t)
		} else {
			cp := *t
			moved = append(moved, &cp)
		}
	}
	rt.tntMu.Unlock()

	for _, t := range moved {
		pkts := [][]byte{packet.MoveEntityState(t.id, t.x, t.y, t.z, t.vy == 0)}
		if t.fuse%2 == 0 || t.fuse <= 12 {
			pkts = append(pkts, packet.SetTNTFuse(t.id, t.fuse))
		}
		l.broadcastNear(t.x, t.z, 96, pkts...)
	}
	for _, t := range exploded {
		if l.entities != nil {
			l.entities.Remove(t.id)
		}
		l.broadcastNear(t.x, t.z, 96, packet.RemoveEntity(t.id))
		if t.y >= 0 {
			l.explodeAt(t.x, t.y, t.z, 4.0, true, true)
		}
	}
}

func (l *Engine) explodeAt(x, y, z, radius float32, breakBlocks, isTNT bool) {
	if l.apiRuntime != nil {
		ev := &ccapi.EntityExplodeEvent{
			X:           x,
			Y:           y,
			Z:           z,
			Radius:      radius,
			BreakBlocks: breakBlocks,
		}
		l.apiRuntime.Events.EmitEntityExplode(ev)
		if ev.Cancelled() {
			return
		}
		breakBlocks = ev.BreakBlocks
	}
	if isTNT && !l.gameRuleBool("tntExplodes") {
		breakBlocks = false
	}

	explodePitch := float32(0.84 + rand.Float64()*0.72)
	l.broadcastNear(x, z, 128,
		packet.PlaySound("random.explode", x, y, z, 4.0, explodePitch),
		packet.LevelEvent(2004, x, y, z, 0),
	)

	blastRange := float64(radius * 2)
	if l.sessions != nil {
		for _, s := range l.sessions.all() {
			if s == nil || s.isClosed() || s.IsDead() || s.State() != StateSpawned {
				continue
			}
			px, py, pz := s.Position()
			dist := math.Sqrt(float64((px-x)*(px-x) + (py+0.9-y)*(py+0.9-y) + (pz-z)*(pz-z)))
			if dist >= blastRange {
				continue
			}
			exposure := 1.0 - dist/blastRange
			dmg := float32((exposure*exposure+exposure)*0.5*7.0*float64(radius) + 1.0)
			if l.damagePlayerSource(s, combat.Source{Cause: combat.CauseGeneric, Amount: dmg}, "погиб от взрыва") {
				s.grantMotionGrace(1200 * time.Millisecond)
				strength := float32(exposure * 1.1)
				if strength < 0.25 {
					strength = 0.25
				}
				l.mobKnockbackPlayer(s, x, z, strength, float32(0.35+exposure*0.3))
			}
		}
	}
	if l.mobs != nil {
		for _, m := range l.mobs.Snapshot() {
			if !m.Living() {
				continue
			}
			dist := math.Sqrt(float64((m.X-x)*(m.X-x) + (m.Y+0.5-y)*(m.Y+0.5-y) + (m.Z-z)*(m.Z-z)))
			if dist >= blastRange {
				continue
			}
			exposure := 1.0 - dist/blastRange
			dmg := float32((exposure*exposure+exposure)*0.5*7.0*float64(radius) + 1.0)
			updated, ok := l.mobs.Update(m.ID, func(curr *mobs.Mob) { curr.Health -= dmg })
			if !ok {
				continue
			}
			l.broadcastVisibleMob(m.ID,
				packet.EntityEvent(int64(m.ID), packet.EntityEventHurt, 0),
				packet.MobHealth(m.ID, maxFloat(updated.Health, 0), updated.MaxHealth()))
			if updated.Health <= 0 {
				l.removeMob(updated, true)
			}
		}
	}

	if !breakBlocks {
		return
	}
	r := int32(math.Ceil(float64(radius)))
	if r > 5 {
		r = 5
	}
	cx, cy, cz := int32(math.Floor(float64(x))), int32(math.Floor(float64(y))), int32(math.Floor(float64(z)))
	broken := 0
	dropsSpawned := 0
	cleared := make([][3]int32, 0, 96)
	allowDrops := l.gameRuleBool("doTileDrops")
	dropChance := float32(0.35)
	if radius > 0 {
		if c := float32(1.0) / radius; c > dropChance {
			dropChance = c
		}
	}
	for dx := -r; dx <= r; dx++ {
		for dy := -r; dy <= r; dy++ {
			for dz := -r; dz <= r; dz++ {
				if dx*dx+dy*dy+dz*dz > r*r || broken >= 180 {
					continue
				}
				bx, by, bz := cx+dx, cy+dy, cz+dz
				if by <= 0 || by >= world.Height-1 {
					continue
				}
				id := world.Default.GetBlock(bx, by, bz)
				if id == 0 || id == 7 || id == 49 || id == 130 || id == 116 || block.IsFluid(id) {
					continue
				}
				if id == blockTNT {
					l.igniteTNT(bx, by, bz, int32(10+rand.Intn(20)))
					cleared = append(cleared, [3]int32{bx, by, bz})
					broken++
					continue
				}
				if id == 54 || id == 146 || id == 61 || id == 62 {
					continue
				}
				fragile := isGroundPlant(id) || block.IsAttachment(id)
				if !fragile && rand.Float32() > 0.72 {
					continue
				}
				meta := world.Default.GetMeta(bx, by, bz)
				l.applyBlock(nil, bx, by, bz, 0, 0)
				cleared = append(cleared, [3]int32{bx, by, bz})
				broken++
				if allowDrops && dropsSpawned < 48 && rand.Float32() <= dropChance {
					drop := item.DropForTool(id, meta, 278)
					if !drop.Empty() {
						vx := (rand.Float32() - 0.5) * 0.22
						vy := 0.20 + rand.Float32()*0.12
						vz := (rand.Float32() - 0.5) * 0.22
						l.spawnDroppedItem(drop, float32(bx)+0.5, float32(by)+0.5, float32(bz)+0.5, vx, vy, vz, PickupDelayBlock)
						dropsSpawned++
					}
				}
			}
		}
	}

	for _, p := range cleared {
		l.settleAround(p[0], p[1], p[2])
	}
}
