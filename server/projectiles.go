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
	"ControCarro/combat"
	ccentity "ControCarro/entity"
	"ControCarro/inventory"
	"ControCarro/item"
	"ControCarro/lang"
	"ControCarro/mobs"
	"ControCarro/packet"
	"ControCarro/world"
)

const (
	arrowEntityType      = 80
	arrowItemID          = 262
	snowballEntityType   = 81
	eggEntityType        = 82
	enderPearlEntityType = 87
)

type simpleProjectile struct {
	id, kind, meta int32
	ownerEID       int64
	worldName      string
	x, y, z        float32
	vx, vy, vz     float32
	spawned        time.Time
}

func (l *Engine) spawnSimpleProjectile(kind int32, x, y, z, vx, vy, vz float32) {
	l.spawnSimpleProjectileMetaInWorld("", kind, 0, 0, x, y, z, vx, vy, vz)
}

func (l *Engine) spawnSimpleProjectileMeta(kind, meta int32, ownerEID int64, x, y, z, vx, vy, vz float32) {
	l.spawnSimpleProjectileMetaInWorld("", kind, meta, ownerEID, x, y, z, vx, vy, vz)
}

func (l *Engine) spawnSimpleProjectileMetaInWorld(worldName string, kind, meta int32, ownerEID int64, x, y, z, vx, vy, vz float32) {
	if l.entities == nil {
		return
	}
	w := l.dropWorld(worldName)
	managed := l.entities.Spawn(ccentity.KindProjectile, ccentity.Vec3{X: x, Y: y, Z: z})
	rt := l.rtState()
	rt.projectilesMu.Lock()
	if rt.simple == nil {
		rt.simple = make(map[int32]*simpleProjectile)
	}
	rt.simple[managed.ID] = &simpleProjectile{
		id: managed.ID, kind: kind, meta: meta, ownerEID: ownerEID, worldName: worldName,
		x: x, y: y, z: z, vx: vx, vy: vy, vz: vz, spawned: time.Now(),
	}
	rt.projectilesMu.Unlock()
	yaw, pitch := arrowRotation(vx, vy, vz)
	if kind == entitySplashPot {
		l.broadcastInWorld(w, packet.AddSplashPotion(managed.ID, x, y, z, vx, vy, vz, yaw, pitch, meta))
		return
	}
	l.broadcastInWorld(w, packet.AddEntity(managed.ID, uint32(kind), x, y, z, vx, vy, vz, yaw, pitch))
}

func throwSoundPacket(x, y, z float32) []byte {
	pitch := float32(0.33 + rand.Float64()*0.17)
	return packet.PlaySound("random.bow", x, y+packet.EyeHeight-0.1, z, 0.5, pitch)
}

func (l *Engine) throwSimpleItem(sess *Session, itemID, entityKind int32, speed float64) {
	stack := sess.HeldItem()
	if (stack.ID != itemID && sess.GameMode() != 1) || sess.IsDead() {
		return
	}
	if sess.GameMode() != 1 {
		if !l.consumeHeldItem(sess, itemID, stack.Damage, 1) {
			return
		}
		l.sendInventoryContent(sess)
	}
	x, y, z := sess.Position()
	yaw, pitch := sess.Rotation()
	yr := float64(yaw) * math.Pi / 180
	pr := float64(pitch) * math.Pi / 180
	vx := float32(-math.Sin(yr) * math.Cos(pr) * speed)
	vy := float32(-math.Sin(pr)*speed + 0.08)
	vz := float32(math.Cos(yr) * math.Cos(pr) * speed)
	l.spawnSimpleProjectileMetaInWorld(sess.WorldName(), entityKind, stack.Damage, sess.EntityID, x, y+packet.EyeHeight-0.15, z, vx, vy, vz)
	l.broadcastInWorldNear(l.worldOf(sess), x, z, 48, throwSoundPacket(x, y, z))
}

func (l *Engine) throwSnowball(sess *Session) {
	l.throwSimpleItem(sess, 332, snowballEntityType, 1.35)
}

func (l *Engine) throwEgg(sess *Session) {
	l.throwSimpleItem(sess, 344, eggEntityType, 1.35)
}

func (l *Engine) throwEnderPearl(sess *Session) {
	l.throwSimpleItem(sess, 368, enderPearlEntityType, 1.45)
}

func (l *Engine) throwExperienceBottle(sess *Session) {
	stack := sess.HeldItem()
	if (stack.ID != 384 && sess.GameMode() != 1) || sess.IsDead() {
		return
	}
	if sess.GameMode() != 1 {
		if !l.consumeHeldItem(sess, 384, stack.Damage, 1) {
			return
		}
		l.sendInventoryContent(sess)
	}
	x, y, z := sess.Position()
	yaw, pitch := sess.Rotation()
	yr := float64(yaw) * math.Pi / 180
	pr := float64(pitch) * math.Pi / 180
	speed := 0.7
	vx := float32(-math.Sin(yr) * math.Cos(pr) * speed)
	vy := float32(-math.Sin(pr)*speed + 0.1)
	vz := float32(math.Cos(yr) * math.Cos(pr) * speed)
	l.spawnSimpleProjectileMetaInWorld(sess.WorldName(), 68, 0, sess.EntityID, x, y+packet.EyeHeight-0.2, z, vx, vy, vz)
	l.broadcastInWorldNear(l.worldOf(sess), x, z, 48, throwSoundPacket(x, y, z))
}

func (l *Engine) splashExperienceBottle(x, y, z float32) {
	color := uint32(0xff2e5299)

	l.broadcast(packet.LevelEvent(2002, x, y, z, int32(color)),
		packet.LevelSoundEvent(packet.SoundGlass, x, y, z, -1, 1))
	for i := 0; i < 3; i++ {
		dx, dz := float32(0), float32(0)
		if i == 1 {
			dx = -0.1
		}
		if i == 2 {
			dz = -0.1
		}
		l.spawnXPOrb(x+dx, y-0.2, z+dz, 1+rand.Int31n(4))
	}
}

func arrowRotation(vx, vy, vz float32) (yaw, pitch float32) {
	horizontal := math.Sqrt(float64(vx*vx + vz*vz))
	yaw = float32(math.Atan2(float64(vx), float64(vz)) * 180 / math.Pi)
	pitch = float32(math.Atan2(float64(vy), horizontal) * 180 / math.Pi)
	return yaw, pitch
}

func consumeArrowForShot(inv *inventory.Inventory) bool {
	if inv == nil {
		return false
	}
	_, ok := inv.ConsumeFirst(arrowItemID, 1)
	return ok
}

func arrowImpactSound(x, y, z float32) []byte {
	return packet.LevelSoundEvent(packet.SoundBowHit, x, y, z, -1, 1)
}

func (l *Engine) releaseBow(sess *Session) {
	held := sess.HeldItem()
	if held.ID != 261 || sess.IsDead() {
		return
	}
	dur, ok := sess.finishBowUse(time.Now())
	if !ok {
		return
	}

	if dur < 250*time.Millisecond {
		return
	}

	hasInfinity := held.EnchantmentLevel(item.EnchInfinity) > 0
	if sess.GameMode() != 1 {
		if hasInfinity {
			if countInventoryItem(sess, arrowItemID, -1) <= 0 {
				l.sendInventoryContent(sess)
				return
			}
		} else if !consumeArrowForShot(sess.inventoryStore()) {
			l.sendInventoryContent(sess)
			return
		}
	}

	p := float64(dur) / float64(time.Second)
	force := ((p * p) + (p * 2)) / 3
	if force > 1 {
		force = 1
	}
	force *= 2
	if force < 0.1 {
		return
	}

	x, y, z := sess.Position()
	yaw, pitch := sess.Rotation()
	yr := float64(yaw) * math.Pi / 180
	pr := float64(pitch) * math.Pi / 180
	vx := float32(-math.Sin(yr) * math.Cos(pr) * force)
	vy := float32(-math.Sin(pr) * force)
	vz := float32(math.Cos(yr) * math.Cos(pr) * force)

	if l.entities == nil {
		return
	}
	baseDmg := float32(2)
	if power := held.EnchantmentLevel(item.EnchPower); power > 0 {
		baseDmg += 0.5 + 0.25*float32(power)
	}
	managed := l.entities.Spawn(ccentity.KindProjectile, ccentity.Vec3{X: x, Y: y + packet.EyeHeight, Z: z})
	id := managed.ID
	arrow := &ccentity.Arrow{
		Base:     ccentity.Base{ID: id, Kind: ccentity.KindProjectile, X: x, Y: y + packet.EyeHeight, Z: z, VX: vx, VY: vy, VZ: vz, Alive: true},
		OwnerEID: sess.EntityID,
		Damage:   baseDmg,
		Punch:    held.EnchantmentLevel(item.EnchPunch),
		Flame:    held.EnchantmentLevel(item.EnchFlame) > 0,
		Critical: force >= 1.99,
		Spawned:  time.Now(),
	}
	rt := l.rtState()
	rt.projectilesMu.Lock()
	rt.arrows[id] = arrow
	rt.projectilesMu.Unlock()

	arrowYaw, arrowPitch := arrowRotation(vx, vy, vz)
	l.broadcast(packet.AddEntity(id, arrowEntityType, arrow.X, arrow.Y, arrow.Z, vx, vy, vz, arrowYaw, arrowPitch))
	l.broadcastSound(packet.SoundBow, x, y+1, z, -1)

	if sess.GameMode() != 1 {
		if item.UnbreakingConsumesDurability(held, false, nil) {
			after, changed, _ := sess.damageHeld(1)
			if changed {
				l.sendInventorySlot(sess, sess.HeldSlot(), after)
			}
		}
		l.sendInventoryContent(sess)
	}
}

func projectilePassableInWorld(w *world.World, x, y, z float32) bool {
	if w == nil {
		w = world.Default
	}
	return !w.PointCollides(float64(x), float64(y), float64(z))
}

func arrowCollisionPoint(px, py, pz, nx, ny, nz float32) (float32, float32, float32, bool) {
	return arrowCollisionPointInWorld(world.Default, px, py, pz, nx, ny, nz)
}

func arrowCollisionPointInWorld(w *world.World, px, py, pz, nx, ny, nz float32) (float32, float32, float32, bool) {
	dx, dy, dz := nx-px, ny-py, nz-pz
	dist := float32(math.Sqrt(float64(dx*dx + dy*dy + dz*dz)))
	steps := int(math.Ceil(float64(dist / 0.2)))
	if steps < 1 {
		steps = 1
	}

	lastT := float32(0)
	for i := 1; i <= steps; i++ {
		t := float32(i) / float32(steps)
		x, y, z := px+dx*t, py+dy*t, pz+dz*t
		if projectilePassableInWorld(w, x, y, z) {
			lastT = t
			continue
		}

		lo, hi := lastT, t
		for j := 0; j < 8; j++ {
			m := (lo + hi) * 0.5
			mx, my, mz := px+dx*m, py+dy*m, pz+dz*m
			if projectilePassableInWorld(w, mx, my, mz) {
				lo = m
			} else {
				hi = m
			}
		}
		return px + dx*lo, py + dy*lo, pz + dz*lo, true
	}
	return nx, ny, nz, false
}

func (l *Engine) updateProjectiles() {
	type removal struct{ id int32 }
	type blockImpact struct {
		id         int32
		x, y, z    float32
		yaw, pitch float32
	}
	type movedEntity struct {
		id         int32
		x, y, z    float32
		vx, vy, vz float32
		yaw, pitch float32
	}
	type simpleImpact struct {
		kind, meta int32
		ownerEID   int64
		worldName  string
		x, y, z    float32
		vx, vz     float32
	}

	var remove []removal
	var impacts []blockImpact
	var moved []movedEntity
	var simpleImpacts []simpleImpact
	var flyingArrows []*ccentity.Arrow
	var flyingSimple []*simpleProjectile

	rt := l.rtState()
	rt.projectilesMu.Lock()
	for id, a := range rt.arrows {
		if !a.Alive || time.Since(a.Spawned) > 60*time.Second {
			remove = append(remove, removal{id})
			delete(rt.arrows, id)
			continue
		}

		if a.InGround {
			continue
		}

		prevX, prevY, prevZ := a.X, a.Y, a.Z
		nextX, nextY, nextZ := a.X+a.VX, a.Y+a.VY, a.Z+a.VZ

		if impactX, impactY, impactZ, hitBlock := arrowCollisionPoint(prevX, prevY, prevZ, nextX, nextY, nextZ); hitBlock {
			a.X, a.Y, a.Z = impactX, impactY, impactZ
			yaw, pitch := arrowRotation(a.VX, a.VY, a.VZ)
			a.VX, a.VY, a.VZ = 0, 0, 0
			a.InGround = true
			a.GroundedAt = time.Now()
			impacts = append(impacts, blockImpact{id: a.ID, x: a.X, y: a.Y, z: a.Z, yaw: yaw, pitch: pitch})
			continue
		}

		a.X, a.Y, a.Z = nextX, nextY, nextZ
		a.VX *= 0.99
		a.VY = a.VY*0.99 - 0.02
		a.VZ *= 0.99
		flyingArrows = append(flyingArrows, a)
	}
	for id, p := range rt.simple {
		if time.Since(p.spawned) > 12*time.Second {
			remove = append(remove, removal{id})
			delete(rt.simple, id)
			continue
		}
		nx, ny, nz := p.x+p.vx, p.y+p.vy, p.z+p.vz
		if ix, iy, iz, hit := arrowCollisionPointInWorld(l.dropWorld(p.worldName), p.x, p.y, p.z, nx, ny, nz); hit {
			simpleImpacts = append(simpleImpacts, simpleImpact{kind: p.kind, meta: p.meta, ownerEID: p.ownerEID, worldName: p.worldName, x: ix, y: iy, z: iz, vx: p.vx, vz: p.vz})
			remove = append(remove, removal{id})
			delete(rt.simple, id)
			continue
		}
		p.x, p.y, p.z = nx, ny, nz
		p.vx *= .99
		p.vy = p.vy*.99 - .03
		p.vz *= .99
		flyingSimple = append(flyingSimple, p)
	}
	rt.projectilesMu.Unlock()

	for _, imp := range impacts {
		if l.entities != nil {
			l.entities.Update(imp.id, func(e *ccentity.Entity) {
				e.Position = ccentity.Vec3{X: imp.x, Y: imp.y, Z: imp.z}
				e.Motion = ccentity.Vec3{}
			})
		}
		l.broadcast(packet.MoveEntityRotation(imp.id, imp.x, imp.y, imp.z, imp.yaw, imp.pitch, true))
		l.broadcast(arrowImpactSound(imp.x, imp.y, imp.z))
		if l.apiRuntime != nil {
			l.apiRuntime.Events.EmitProjectileHit(&ccapi.ProjectileHitEvent{
				Kind: "arrow",
				X:    imp.x,
				Y:    imp.y,
				Z:    imp.z,
			})
		}
	}

	var hitArrowIDs []int32
	sessions := l.sessions.all()
	for _, a := range flyingArrows {
		hit := false
		for _, target := range sessions {
			if target.EntityID == a.OwnerEID && time.Since(a.Spawned) < 500*time.Millisecond {
				continue
			}
			if target.IsDead() || target.State() != StateSpawned || target.GameMode() == 3 {
				continue
			}
			tx, ty, tz := target.Position()
			dx, dy, dz := a.X-tx, a.Y-(ty+0.9), a.Z-tz
			if dx*dx+dz*dz > 0.65*0.65 || dy < -1.1 || dy > 1.1 {
				continue
			}
			speed := float32(math.Sqrt(float64(a.VX*a.VX + a.VY*a.VY + a.VZ*a.VZ)))
			dmg := float32(math.Ceil(float64(speed * a.Damage)))
			if a.Critical {
				dmg += 1
			}
			src := combat.Source{Cause: combat.CauseProjectile, Amount: dmg, AttackerEID: a.OwnerEID, Knockback: 0.4}
			attacker := l.sessions.byEntityID(a.OwnerEID)
			name := "был застрелен"
			if attacker != nil {
				name = "был застрелен игроком " + attacker.Name()
			} else if l.mobs != nil {
				if shooter, ok := l.mobs.Get(int32(a.OwnerEID)); ok && shooter.Type == mobs.Skeleton {
					name = lang.T("death.mob.skeleton")
				}
			}
			if attacker != nil && !l.gameRuleBool("pvp") && target.EntityID != a.OwnerEID {
				continue
			}
			if l.damagePlayerSource(target, src, name) {
				l.projectileKnockbackPlayer(target, a)
				if a.Flame && !target.fireResistant() {
					l.ignitePlayer(target, 5)
				}
			}
			l.broadcastSound(packet.SoundBowHit, a.X, a.Y, a.Z, -1)
			hit = true
			break
		}
		if !hit && l.mobArrowHit(a) {
			hit = true
		}
		if hit {
			a.Alive = false
			hitArrowIDs = append(hitArrowIDs, a.ID)
			remove = append(remove, removal{a.ID})
		} else {
			yaw, pitch := arrowRotation(a.VX, a.VY, a.VZ)
			moved = append(moved, movedEntity{id: a.ID, x: a.X, y: a.Y, z: a.Z, vx: a.VX, vy: a.VY, vz: a.VZ, yaw: yaw, pitch: pitch})
		}
	}

	if len(hitArrowIDs) > 0 {
		rt.projectilesMu.Lock()
		for _, id := range hitArrowIDs {
			delete(rt.arrows, id)
		}
		rt.projectilesMu.Unlock()
	}

	var hitSimpleIDs []int32
	for _, p := range flyingSimple {
		hitActor := false
		for _, target := range sessions {
			if target.EntityID == p.ownerEID && time.Since(p.spawned) < 350*time.Millisecond {
				continue
			}
			if target.IsDead() || target.State() != StateSpawned || target.GameMode() == 3 || l.worldOf(target) != l.dropWorld(p.worldName) {
				continue
			}
			tx, ty, tz := target.Position()
			dx, dy, dz := p.x-tx, p.y-(ty+0.9), p.z-tz
			if dx*dx+dz*dz > 0.65*0.65 || dy < -1.1 || dy > 1.1 {
				continue
			}
			if (p.kind == snowballEntityType || p.kind == eggEntityType) && l.gameRuleBool("pvp") && target.GameMode() == 0 {
				l.mobKnockbackPlayer(target, p.x-p.vx, p.z-p.vz, 0.32, 0.22)
				target.grantMotionGrace(700 * time.Millisecond)
				l.broadcast(packet.EntityEvent(target.EntityID, packet.EntityEventHurt, 0))
			}
			hitActor = true
			break
		}
		if !hitActor && l.mobs != nil && (p.kind == snowballEntityType || p.kind == eggEntityType || p.kind == entitySplashPot || p.kind == enderPearlEntityType) {
			for _, m := range l.mobs.Snapshot() {
				if !m.Living() {
					continue
				}
				dx, dy, dz := p.x-m.X, p.y-(m.Y+0.6), p.z-m.Z
				if dx*dx+dz*dz > 0.75*0.75 || dy < -0.9 || dy > 1.1 {
					continue
				}
				if p.kind == snowballEntityType || p.kind == eggEntityType {
					kx, kz := p.vx, p.vz
					kl := float32(math.Hypot(float64(kx), float64(kz)))
					if kl < 0.001 {
						kx, kz, kl = 0, 1, 1
					}
					dirX, dirZ := kx/kl, kz/kl
					l.mobs.Update(m.ID, func(curr *mobs.Mob) {
						curr.KnockbackX = dirX * 0.34
						curr.KnockbackY = 0.28
						curr.KnockbackZ = dirZ * 0.34
						curr.KnockbackTicks = 6
						if mobs.IsPassive(curr.Type) {
							startMobPanic(curr, p.x, p.z, 70)
						}
					})
					l.broadcastVisibleMob(m.ID, packet.EntityEvent(int64(m.ID), packet.EntityEventHurt, 0),
						packet.SetEntityMotion(int64(m.ID), dirX*0.38, 0.32, dirZ*0.38))
				}
				hitActor = true
				break
			}
		}
		if hitActor {
			simpleImpacts = append(simpleImpacts, simpleImpact{kind: p.kind, meta: p.meta, ownerEID: p.ownerEID, worldName: p.worldName, x: p.x, y: p.y, z: p.z, vx: p.vx, vz: p.vz})
			hitSimpleIDs = append(hitSimpleIDs, p.id)
			remove = append(remove, removal{p.id})
		} else {
			yaw, pitch := arrowRotation(p.vx, p.vy, p.vz)
			moved = append(moved, movedEntity{id: p.id, x: p.x, y: p.y, z: p.z, vx: p.vx, vy: p.vy, vz: p.vz, yaw: yaw, pitch: pitch})
		}
	}
	if len(hitSimpleIDs) > 0 {
		rt.projectilesMu.Lock()
		for _, id := range hitSimpleIDs {
			delete(rt.simple, id)
		}
		rt.projectilesMu.Unlock()
	}

	for _, imp := range simpleImpacts {
		switch imp.kind {
		case 68:
			l.splashExperienceBottle(imp.x, imp.y, imp.z)
		case eggEntityType:
			if rand.Intn(8) == 0 {
				l.spawnMob(10, imp.x, imp.y, imp.z, true)
			}
		case entitySplashPot:
			l.splashPotionImpact(imp.x, imp.y, imp.z, imp.meta, imp.ownerEID)
		case enderPearlEntityType:
			l.enderPearlTeleport(imp.ownerEID, imp.x, imp.y, imp.z)
		}
	}

	for _, m := range moved {
		if l.entities != nil {
			l.entities.Update(m.id, func(e *ccentity.Entity) {
				e.Position = ccentity.Vec3{X: m.x, Y: m.y, Z: m.z}
				e.Motion = ccentity.Vec3{X: m.vx, Y: m.vy, Z: m.vz}
			})
		}
		l.broadcast(packet.MoveEntityRotation(m.id, m.x, m.y, m.z, m.yaw, m.pitch, false))
	}

	for _, r := range remove {
		if l.entities != nil {
			_, _ = l.entities.Remove(r.id)
		}
		l.broadcast(packet.RemoveEntity(r.id))
	}
}

func (l *Engine) enderPearlTeleport(ownerEID int64, x, y, z float32) {
	if ownerEID == 0 || l.sessions == nil {
		return
	}
	sess := l.sessions.byEntityID(ownerEID)
	if sess == nil || sess.isClosed() || sess.IsDead() || sess.State() != StateSpawned {
		return
	}
	if y < 1 {
		y = 1
	}
	if y > world.Height-2 {
		y = world.Height - 2
	}
	oldX, oldY, oldZ := sess.Position()
	yaw, pitch := sess.Rotation()
	sess.setPosition(x, y, z, yaw, pitch)
	sess.resetFall(y)
	sess.lockMovementTo(x, y, z)
	sess.grantMotionGrace(1200 * time.Millisecond)
	l.sendPackets(sess, packet.MovePlayerWithState(sess.EntityID, x, y, z, yaw, pitch, packet.MovePlayerModeTeleport, false))
	l.broadcastExcept(sess, packet.MovePlayer(sess.EntityID, x, y, z, yaw, pitch))

	fx := make([][]byte, 0, 26)
	for i := 0; i < 6; i++ {
		ox := oldX + (rand.Float32()-0.5)*0.9
		oy := oldY + 0.2 + rand.Float32()*1.5
		oz := oldZ + (rand.Float32()-0.5)*0.9
		fx = append(fx, packet.LevelEvent(packet.LevelEventParticlePortal, ox, oy, oz, 0))
	}
	for i := 0; i < 18; i++ {
		px := x + (rand.Float32()-0.5)*1.1
		py := y + 0.15 + rand.Float32()*1.6
		pz := z + (rand.Float32()-0.5)*1.1
		fx = append(fx, packet.LevelEvent(packet.LevelEventParticlePortal, px, py, pz, 0))
	}
	fx = append(fx, packet.PlaySound("mob.endermen.portal", x, y+1, z, 1, 1))
	l.broadcastInWorldNear(l.worldOf(sess), x, z, 64, fx...)
	if sess.GameMode() == 0 {
		l.damagePlayerSource(sess, combat.Source{Cause: combat.CauseFall, Amount: 5}, "разбился от эндер-жемчуга")
	}
}
