//   _____            _             _____
//  / ____|          | |           / ____|
// | |     ___  _ __ | |_ _ __ ___| |     __ _ _ __ _ __ ___
// | |    / _ \| '_ \| __| '__/ _ \ |    / _` | '__| '__/ _ \
// | |___| (_) | | | | |_| | | (_) | |___| (_| | |  | | | (_) |
//  \_____\___/|_| |_|\__|_|  \___/ \_____\__,_|_|  |_|  \___/
// author: vk.com/kamacyta

package server

import (
	"encoding/json"
	"math"
	"math/rand"
	"os"
	"path/filepath"
	"sort"
	"time"

	ccapi "ControCarro/api"
	"ControCarro/block"
	"ControCarro/combat"
	"ControCarro/config"
	"ControCarro/entity"
	"ControCarro/item"
	"ControCarro/lang"
	"ControCarro/logger"
	"ControCarro/mobs"
	"ControCarro/packet"
	"ControCarro/world"
)

const spawnEggItemID = 383

func (l *Engine) spawnMob(kind mobs.Species, x, y, z float32, baby bool, inheritedColor ...byte) (int32, bool) {
	if l.mobs == nil || l.entities == nil || !mobs.Valid(kind) || y <= 0 || y >= world.Height-3 {
		return 0, false
	}
	if maxMobs := config.Core.World.MaxMobs; maxMobs > 0 && len(l.mobs.Snapshot()) >= maxMobs {
		return 0, false
	}

	if baby {
		for _, offset := range [][2]float32{{0, 0}, {0, .85}, {0, -.85}, {.85, 0}, {-.85, 0}, {1, 1}, {-1, -1}} {
			nx, nz := x+offset[0], z+offset[1]
			candidate := mobs.Mob{Type: kind, X: nx, Y: y, Z: nz, Baby: true}
			if mobWorldClear(candidate, nx, y, nz) && mobActorClear(candidate, nx, y, nz, l.mobs.Snapshot(), l.sessions.all()) {
				x, z = nx, nz
				break
			}
		}
	}
	if l.apiRuntime != nil {
		ev := &ccapi.MobSpawnEvent{Species: int32(kind), X: x, Y: y, Z: z, Baby: baby}
		l.apiRuntime.Events.EmitMobSpawn(ev)
		if ev.Cancelled() {
			return 0, false
		}
	}
	e := l.entities.Spawn(entity.KindMob, entity.Vec3{X: x, Y: y, Z: z})
	m := mobs.Mob{ID: e.ID, Type: kind, X: x, Y: y, Z: z, Baby: baby, Health: 0, WoolColor: 0}
	if baby {
		m.AgeTicks = -24000
	}
	if kind == mobs.Sheep {
		m.WoolColor = mobs.RandomWoolColor(rand.New(rand.NewSource(time.Now().UnixNano() + int64(e.ID))))
		if len(inheritedColor) > 0 {
			m.WoolColor = inheritedColor[0]
		}
	}
	if !l.mobs.Add(m) {
		l.entities.Remove(e.ID)
		return 0, false
	}
	m, _ = l.mobs.Get(e.ID)

	for _, viewer := range l.sessions.all() {
		if viewer.State() == StateSpawned && !viewer.isClosed() && mobVisibleTo(viewer, m) {
			viewer.mu.Lock()
			if !viewer.mobSyncReady {
				viewer.mu.Unlock()
				continue
			}
			if viewer.visibleMobs == nil {
				viewer.visibleMobs = make(map[int32]bool)
			}
			viewer.visibleMobs[m.ID] = true
			viewer.mu.Unlock()
			packets := [][]byte{mobSpawnPacket(m), mobEquipmentPacket(m)}
			packets = append(packets, mobInitialStatePackets(m)...)
			l.sendPackets(viewer, packets...)
		}
	}
	logger.Debug("Spawned mob %v eid=%d at %.1f %.1f %.1f", kind, e.ID, x, y, z)
	return e.ID, true
}

func yawTo(fromX, fromZ, toX, toZ float32) float32 {
	return float32(math.Atan2(float64(-(toX-fromX)), float64(toZ-fromZ)) * 180 / math.Pi)
}
func normalizeMobYawDelta(d float32) float32 {
	return float32(math.Mod(float64(d+540), 360)) - 180
}
func smoothMobYaw(old, desired, maxStep float32) float32 {
	diff := float32(math.Mod(float64(desired-old+540), 360)) - 180
	if diff > maxStep {
		diff = maxStep
	}
	if diff < -maxStep {
		diff = -maxStep
	}
	return old + diff
}

func constrainedHeadYaw(body, old, wanted float32) float32 {
	diff := normalizeMobYawDelta(wanted - body)
	if diff > 50 {
		diff = 50
	}
	if diff < -50 {
		diff = -50
	}
	return smoothMobYaw(old, body+diff, 7)
}

func mobFacingTarget(body, mobX, mobZ, x, z, tolerance float32) bool {
	return float32(math.Abs(float64(normalizeMobYawDelta(body-yawTo(mobX, mobZ, x, z))))) <= tolerance
}

func mobEquipmentPacket(m mobs.Mob) []byte {
	if m.Type != mobs.Skeleton {
		return nil
	}

	return packet.MobEquipment(int64(m.ID), item.Stack{ID: 261, Count: 1}, 0, 0)
}

func mobSpawnPacket(m mobs.Mob) []byte {
	return packet.AddMob(m.ID, uint32(m.Type), m.X, m.Y, m.Z, m.Yaw, m.Pitch, m.Health, m.MaxHealth(), m.Baby, m.Sheared, m.FireTicks > 0, m.WoolColor)
}

func mobInitialStatePackets(m mobs.Mob) [][]byte {
	var extra [][]byte
	if m.TargetID != 0 {
		extra = append(extra,
			packet.MobTarget(m.ID, m.TargetID),
			packet.MobMetadataState(m.ID, m.Baby, m.Sheared, m.FireTicks > 0,
				m.WoolColor, m.Type == mobs.Sheep, m.LoveTicks > 0,
				m.FuseTicks > 0, m.Moving, m.Attacking))
	}
	if m.Type == mobs.Creeper && m.FuseTicks > 0 {
		extra = append(extra, packet.CreeperFuse(m.ID, true),
			packet.CreeperSwell(m.ID, 30-m.FuseTicks, 30))
	}
	return extra
}

func mobVisibleTo(s *Session, m mobs.Mob) bool {
	if s == nil || !m.Living() {
		return false
	}
	if mw, ok := world.Worlds.Get(s.WorldName()); ok && mw != nil && mw.World != world.Default {
		return false
	}
	x, _, z := s.Position()
	r := float32(s.ViewDistance()*16 + 16)
	if r < 32 {
		r = 32
	}
	return (m.X-x)*(m.X-x)+(m.Z-z)*(m.Z-z) <= r*r
}

func (l *Engine) sendExistingMobs(s *Session) {
	if s == nil {
		return
	}

	s.mu.Lock()
	s.mobSyncReady = true
	s.mu.Unlock()
	l.syncVisibleMobs(s)
}

func (l *Engine) broadcastVisibleMob(id int32, packets ...[]byte) {
	for _, s := range l.sessions.all() {
		if s == nil || s.Conn == nil || s.isClosed() {
			continue
		}
		s.mu.Lock()
		known := s.visibleMobs[id]
		s.mu.Unlock()
		if known {
			l.sendPackets(s, packets...)
		}
	}
}

func (l *Engine) syncVisibleMobs(s *Session) {
	if l.mobs == nil || s == nil || s.Conn == nil || s.State() != StateSpawned || s.isClosed() {
		return
	}
	s.mu.Lock()
	ready := s.mobSyncReady
	s.mu.Unlock()
	if !ready {
		return
	}

	if s.Conn.PendingBytes() > 48*1024 {
		return
	}
	all := l.mobs.Snapshot()

	x, _, z := s.Position()
	sort.Slice(all, func(i, j int) bool {
		a, b := all[i], all[j]
		ad := (a.X-x)*(a.X-x) + (a.Z-z)*(a.Z-z)
		bd := (b.X-x)*(b.X-x) + (b.Z-z)*(b.Z-z)
		if ad == bd {
			return a.ID < b.ID
		}
		return ad < bd
	})
	desired := make(map[int32]bool, len(all))
	for _, m := range all {
		if mobVisibleTo(s, m) {
			desired[m.ID] = true
		}
	}
	s.mu.Lock()
	if s.visibleMobs == nil {
		s.visibleMobs = make(map[int32]bool)
	}
	var removed []int32
	for id := range s.visibleMobs {
		if !desired[id] {
			delete(s.visibleMobs, id)
			removed = append(removed, id)
		}
	}
	s.mu.Unlock()
	for _, id := range removed {
		l.sendPackets(s, packet.RemoveEntity(id))
	}
	var packets [][]byte
	sent := 0
	for _, m := range all {
		if !desired[m.ID] {
			continue
		}
		s.mu.Lock()
		already := s.visibleMobs[m.ID]
		if !already && sent < 8 {
			s.visibleMobs[m.ID] = true
		}
		s.mu.Unlock()
		if already || sent >= 8 {
			continue
		}
		packets = append(packets, mobSpawnPacket(m))
		if m.Type == mobs.Skeleton {
			packets = append(packets, mobEquipmentPacket(m))
		}
		packets = append(packets, mobInitialStatePackets(m)...)
		sent++
	}

	if len(packets) > 0 {
		l.sendPackets(s, packets...)
	}
}

func (l *Engine) spawnEggUse(s *Session, egg item.Stack, x, y, z int32, face int32) bool {
	if egg.ID != spawnEggItemID {
		return false
	}
	typ := mobs.Species(egg.Damage)
	if !mobs.Valid(typ) {
		return true
	}
	if !withinReach(s, x, y, z) || face < 0 || face > 5 {
		return true
	}
	w := l.worldOf(s)
	if w.GetBlock(x, y, z) == world.BlockMobSpawner {
		l.configureSpawnerFromEgg(s, x, y, z, egg)
		return true
	}
	dx, dy, dz := faceOffset(face)
	sx, sy, sz := x+dx, y+dy, z+dz
	if sy <= 0 || sy >= world.Height-3 {
		return true
	}
	at := world.Default.GetBlock(sx, sy, sz)
	if !block.Replaceable(at) {
		return true
	}
	if s.GameMode() != 1 && !l.consumeHeldItem(s, egg.ID, egg.Damage, 1) {
		return true
	}
	if _, ok := l.spawnMob(typ, float32(sx)+0.5, float32(sy), float32(sz)+0.5, false); !ok && s.GameMode() != 1 {
		l.addItemToInventory(s, item.Stack{ID: egg.ID, Damage: egg.Damage, Count: 1})
	}
	l.sendInventoryContent(s)
	return true
}

func (l *Engine) mobHit(attacker *Session, id int32) bool {
	if l.mobs == nil || attacker == nil || attacker.IsDead() || attacker.GameMode() == 3 {
		return false
	}
	m, ok := l.mobs.Get(id)
	if !ok || !m.Living() {
		return false
	}
	ax, ay, az := attacker.Position()
	reach := float32(6.0)
	if attacker.GameMode() == 1 {
		reach = 10.0
	}
	dxEye := m.X - ax
	dyEye := (m.Y + mobsHeight(m)*0.5) - (ay + 1.2)
	dzEye := m.Z - az
	if dxEye*dxEye+dyEye*dyEye+dzEye*dzEye > reach*reach {
		return false
	}
	held := attacker.HeldItem()
	damage, isCrit := meleeDamageWithModifiers(attacker, held, combat.AttackDamage(held.ID), &m)
	fireAspect := held.EnchantmentLevel(item.EnchFireAspect)
	knockLvl := held.EnchantmentLevel(item.EnchKnockback)
	lootingLvl := held.EnchantmentLevel(item.EnchLooting)
	sprinting := attacker.Sprinting()
	if sprinting {
		attacker.setSprinting(false)
	}

	wasBurning := m.FireTicks > 0
	m, ok = l.mobs.Update(id, func(m *mobs.Mob) {
		m.Health -= damage
		if fireAspect > 0 {
			ft := int32(fireAspect) * 80
			if m.FireTicks < ft {
				m.FireTicks = ft
			}
		}
		if m.Type == mobs.Spider {
			m.AngryTicks = 2400
		}
		if mobs.IsPassive(m.Type) {
			startMobPanic(m, ax, az, 60+int32(rand.Intn(41)))
		}
		m.NavTicks = 0
		if !mobs.IsPassive(m.Type) {
			m.TargetID = attacker.EntityID
		}
	})
	if !ok {
		return false
	}
	if isCrit {
		l.broadcastVisibleMob(id, packet.Animate(int64(id), 4))
	}
	if !wasBurning && m.FireTicks > 0 {
		l.broadcastVisibleMob(id, packet.MobMetadataState(m.ID, m.Baby, m.Sheared, true, m.WoolColor, m.Type == mobs.Sheep, m.LoveTicks > 0, m.FuseTicks > 0, m.Moving))
	}
	l.broadcastInWorld(world.Default, packet.EntityEvent(int64(id), packet.EntityEventHurt, 0), packet.MobHealth(id, maxFloat(m.Health, 0), m.MaxHealth()))
	if m.Health <= 0 {
		l.removeMobWithLooting(m, attacker.GameMode() != 1, int(lootingLvl))
	} else {

		dx, dz := m.X-ax, m.Z-az
		dist := float32(math.Hypot(float64(dx), float64(dz)))
		if dist < 0.001 {
			yaw, _ := attacker.Rotation()
			rad := float64(yaw) * math.Pi / 180
			dx, dz, dist = float32(-math.Sin(rad)), float32(math.Cos(rad)), 1
		}
		dirX, dirZ := dx/dist, dz/dist
		horiz := float32(0.42) + float32(knockLvl)*0.30
		vy := float32(0.36)
		if sprinting {
			horiz += 0.25
			vy = 0.40
		} else if knockLvl > 0 {
			vy = 0.40
		}
		initX, initZ := m.X, m.Z
		if pushed, ok := mobKnockback(m, ax, az); ok {
			initX, initZ = pushed.X, pushed.Z
		}
		l.mobs.Update(id, func(curr *mobs.Mob) {
			curr.X, curr.Z = initX, initZ
			curr.KnockbackX = dirX * (horiz * 0.65)
			curr.KnockbackY = 0
			curr.KnockbackZ = dirZ * (horiz * 0.65)
			curr.KnockbackTicks = 4 + int32(knockLvl)*2
		})
		l.broadcastInWorld(world.Default,
			packet.MoveMobOrientation(id, initX, m.Y, initZ, m.Yaw, 0, m.HeadYaw, false),
			packet.SetEntityMotion(int64(id), dirX*horiz, vy, dirZ*horiz),
		)
		l.broadcastSound(packet.SoundHurt, initX, m.Y, initZ, int32(m.Type))
	}
	if attacker.GameMode() == 0 {
		if cost := item.CombatDurabilityCost(held.ID); cost > 0 && item.UnbreakingConsumesDurability(held, false, nil) {
			after, changed, _ := attacker.damageHeld(cost)
			if changed {
				l.sendInventorySlot(attacker, attacker.HeldSlot(), after)
			}
		}
		l.applyExhaustion(attacker, exhaustionAttack)
	}
	return true
}
func maxFloat(a, b float32) float32 {
	if a > b {
		return a
	}
	return b
}

func (l *Engine) removeMob(m mobs.Mob, drop bool) {
	l.removeMobWithLooting(m, drop, 0)
}

func (l *Engine) removeMobWithLooting(m mobs.Mob, drop bool, looting int) {
	if l.mobs == nil {
		return
	}
	_, ok := l.mobs.Remove(m.ID)
	if !ok {
		return
	}
	if l.entities != nil {
		l.entities.Remove(m.ID)
	}
	if l.apiRuntime != nil {
		l.apiRuntime.Events.EmitMobDeath(&ccapi.MobDeathEvent{
			EntityID: m.ID, Species: int32(m.Type), X: m.X, Y: m.Y, Z: m.Z,
		})
	}

	l.broadcastInWorld(world.Default, packet.MobHealth(m.ID, 0, m.MaxHealth()),
		packet.EntityEvent(int64(m.ID), packet.EntityEventHurt, 0),
		packet.EntityEvent(int64(m.ID), packet.EntityEventDeath, 0))
	l.broadcastSound(packet.SoundDeath, m.X, m.Y, m.Z, int32(m.Type))
	if drop && l.gameRuleBool("doMobLoot") {
		rng := rand.New(rand.NewSource(time.Now().UnixNano() + int64(m.ID)))
		for _, stack := range m.Drops(rng) {
			if !stack.Empty() {
				if looting > 0 {
					stack.Count += int32(rng.Intn(looting + 1))
				}
				l.spawnDroppedItem(stack, m.X, m.Y+0.4, m.Z, 0, .10, 0, 20)
			}
		}
		if info, ok := mobs.Info(m.Type); ok {
			l.spawnXPOrb(m.X, m.Y, m.Z, info.XP)
		}
	}

	l.queueMobRemoval(m.ID, m.X, m.Y, m.Z)
}

func mobAcceptsFood(kind mobs.Species, stack item.Stack) bool {
	def, ok := mobs.Info(kind)
	if !ok || !def.Passive {
		return false
	}
	switch kind {
	case mobs.Pig:
		return stack.ID == 391 || stack.ID == 392 || stack.ID == 457
	case mobs.Chicken:

		return stack.ID == 295 || stack.ID == 361 || stack.ID == 362 || stack.ID == 458
	default:
		return stack.ID == def.Food
	}
}

func mobAttractsItem(kind mobs.Species, stack item.Stack) bool {
	if kind == mobs.Pig && stack.ID == 398 {
		return true
	}
	return mobAcceptsFood(kind, stack)
}

func startMobPanic(m *mobs.Mob, attackerX, attackerZ float32, ticks int32) {
	if !mobs.IsPassive(m.Type) || ticks <= 0 {
		return
	}
	m.ScaredTicks = ticks
	m.WanderX, m.WanderZ, m.WanderTicks = attackerX, attackerZ, ticks
	m.NavTicks = 0
	m.RestTicks = 0
	m.CourtshipTicks = 0
}

func mobWalkingSpeed(def mobs.Definition, m mobs.Mob) float32 {
	speed := def.Speed * 2
	if m.Baby {
		if m.Type == mobs.Zombie {
			speed *= 1.5
		} else {
			speed *= 1.2
		}
	}
	if mobs.IsPassive(m.Type) && m.ScaredTicks > 0 {
		speed *= 1.8
	}
	if mobInWater(m) {
		speed *= 0.65
	}
	return speed
}

func (l *Engine) mobKnockbackPlayer(target *Session, fromX, fromZ, horizontal, vertical float32) {
	if target == nil || target.IsDead() {
		return
	}
	px, _, pz := target.Position()
	dx, dz := px-fromX, pz-fromZ
	length := float32(math.Hypot(float64(dx), float64(dz)))
	if length < .001 {
		dx, dz, length = 0, 1, 1
	}
	vx, vz := dx/length*horizontal, dz/length*horizontal
	target.setMotion(vx, vertical, vz)
	l.broadcastInWorld(world.Default, packet.SetEntityMotion(target.EntityID, vx, vertical, vz))
}

func (l *Engine) interactMob(s *Session, id int32) bool {
	if l.mobs == nil {
		return false
	}
	m, ok := l.mobs.Get(id)
	if !ok || !m.Living() {
		return false
	}
	px, py, pz := s.Position()
	if mobs.DistSq(m, px, py, pz) > 64 {
		return true
	}
	held := s.HeldItem()

	if m.Type == mobs.Creeper && held.ID == 259 && m.FuseTicks == 0 {
		if s.GameMode() != 1 {
			after, changed, _ := s.damageHeld(1)
			if changed {
				l.sendInventorySlot(s, s.HeldSlot(), after)
			}
		}
		l.mobs.Update(m.ID, func(x *mobs.Mob) {
			x.ManualFuse = true
			x.FuseTicks = 30
			x.NavTicks = 0
		})
		l.broadcastVisibleMob(m.ID, packet.CreeperFuse(m.ID, true),
			packet.EntityEvent(int64(m.ID), packet.EntityEventCreeperPrime, 0))
		l.broadcastInWorld(world.Default,
			packet.LevelEvent(1005, m.X, m.Y, m.Z, 0),
			packet.PlaySound("random.fuse", m.X, m.Y+0.5, m.Z, 1.0, 0.5),
		)
		l.broadcastSound(packet.SoundFuse, m.X, m.Y, m.Z, int32(m.Type))
		return true
	}
	if m.Type == mobs.Sheep && held.ID == 359 && !m.Sheared && !m.Baby {
		if s.GameMode() != 1 {
			after, changed, _ := s.damageHeld(1)
			if changed {
				l.sendInventorySlot(s, s.HeldSlot(), after)
			}
		}
		l.mobs.Update(m.ID, func(x *mobs.Mob) { x.Sheared = true })
		l.broadcastInWorld(world.Default, packet.MobMetadataState(m.ID, m.Baby, true, m.FireTicks > 0, m.WoolColor, true, m.LoveTicks > 0, m.FuseTicks > 0, m.Moving), packet.LevelSoundEvent(packet.SoundShear, px, py, pz, -1, 1))
		l.spawnDroppedItem(item.Stack{ID: 35, Damage: int32(m.WoolColor), Count: 1 + int32(rand.Intn(3))}, m.X, m.Y+.7, m.Z, 0, .1, 0, 15)
		return true
	}

	if m.Type == mobs.Sheep && held.ID == 351 && held.Damage >= 0 && held.Damage <= 15 {
		newColor := byte(15 - held.Damage)
		if m.WoolColor != newColor {
			if s.GameMode() != 1 && !l.consumeHeldItem(s, held.ID, held.Damage, 1) {
				return true
			}
			if s.GameMode() != 1 {
				l.sendInventoryContent(s)
			}
			l.mobs.Update(m.ID, func(x *mobs.Mob) { x.WoolColor = newColor })
			l.broadcastInWorld(world.Default,
				packet.MobMetadataState(m.ID, m.Baby, m.Sheared, m.FireTicks > 0, newColor, true, m.LoveTicks > 0, m.FuseTicks > 0, m.Moving),
				packet.LevelEvent(packet.LevelEventSoundPop, m.X, m.Y+0.8, m.Z, 0),
			)
		}
		return true
	}
	if m.Type == mobs.Cow && held.ID == 325 && held.Damage == 0 && !m.Baby {
		if s.GameMode() != 1 && !l.consumeHeldItem(s, 325, 0, 1) {
			return true
		}
		l.addItemToInventory(s, item.Stack{ID: 325, Damage: 1, Count: 1})
		l.sendInventoryContent(s)
		l.broadcastSound(packet.SoundMilk, px, py, pz, -1)
		return true
	}
	def, _ := mobs.Info(m.Type)
	if def.Passive && mobAcceptsFood(m.Type, held) {

		if m.AgeTicks >= 0 && m.BreedCooldown > 0 {
			return true
		}
		if s.GameMode() != 1 && !l.consumeHeldItem(s, held.ID, held.Damage, 1) {
			return true
		}
		l.sendInventoryContent(s)
		l.mobs.Update(m.ID, func(x *mobs.Mob) {
			if x.AgeTicks < 0 {
				x.AgeTicks += 1200
			} else if x.BreedCooldown == 0 {
				x.LoveTicks = 600
			}
		})
		if m.AgeTicks >= 0 {
			l.broadcastInWorld(world.Default, packet.LevelEvent(packet.LevelEventParticleHeart, m.X, m.Y+1, m.Z, 0))
			l.broadcastInWorld(world.Default, packet.MobMetadataState(m.ID, m.Baby, m.Sheared, m.FireTicks > 0, m.WoolColor, m.Type == mobs.Sheep, true, false, m.Moving))
		}
		l.broadcastSound(packet.SoundEat, m.X, m.Y, m.Z, int32(m.Type))
		return true
	}
	return true
}

func mobBlockPassable(id int32) bool {
	if id == 0 || block.IsFluid(id) {
		return true
	}
	if !block.SolidSupport(id) {
		return true
	}
	switch id {
	case 20, 102:
		return false
	}
	return false
}
func mobFeetFree(x, y, z float32, height float32) bool {
	box := block.Box(float64(x)-.35, float64(y)+.02, float64(z)-.35, float64(x)+.35, float64(y)+float64(height)-.02, float64(z)+.35)
	return !world.Default.Collides(box)
}
func mobGround(x, y, z float32) bool {
	return world.Default.Collides(block.Box(float64(x)-.2, float64(y)-.12, float64(z)-.2, float64(x)+.2, float64(y), float64(z)+.2))
}

func tryMobStep(m *mobs.Mob, nx, nz float32) bool {
	if !mobWorldClear(*m, nx, m.Y, nz) {

		if topWaterY, inWater := mobWaterSurfaceY(*m); inWater {
			shoreY := float32(topWaterY + 1)
			if shoreY-m.Y <= 1.25 && mobWorldClear(*m, nx, shoreY, nz) && mobSafeFooting(*m, nx, shoreY, nz) {
				m.X, m.Y, m.Z = nx, shoreY, nz
				m.JumpTicks = 4
				return true
			}
		}
		return beginMobJump(m, nx, nz)
	}
	if mobInWater(*m) {
		m.X, m.Z = nx, nz
		return true
	}
	if mobSafeFooting(*m, nx, m.Y, nz) {
		m.X, m.Z = nx, nz
		m.JumpTicks = 0
		return true
	}

	bx, bz := int32(math.Floor(float64(nx))), int32(math.Floor(float64(nz)))
	byBelow := int32(math.Floor(float64(m.Y - 0.2)))
	if byBelow >= 0 && byBelow < world.Height {
		if id := world.Default.GetBlock(bx, byBelow, bz); id == 8 || id == 9 {
			m.X, m.Z = nx, nz
			return true
		}
	}

	if _, ok := mobLandingBelow(*m, nx, m.Y, nz); ok {
		m.X, m.Z = nx, nz
		return true
	}
	dx, dz := nx-m.X, nz-m.Z
	d := float32(math.Hypot(float64(dx), float64(dz)))
	if d < .00001 {
		return false
	}
	for _, length := range []float32{.65, 1.05, 1.40} {
		lx, lz := m.X+dx/d*length, m.Z+dz/d*length
		if _, ok := mobLandingBelow(*m, lx, m.Y, lz); ok {
			m.X, m.Z = nx, nz
			return true
		}

		if m.JumpTicks > 0 && mobWorldClear(*m, lx, m.Y, lz) && mobSafeFooting(*m, lx, m.Y, lz) {
			m.X, m.Z = nx, nz
			return true
		}
	}
	return beginMobJump(m, nx, nz)
}

func beginMobJump(m *mobs.Mob, nx, nz float32) bool {
	if m.JumpTicks > 0 {
		return false
	}
	dx, dz := nx-m.X, nz-m.Z
	d := float32(math.Hypot(float64(dx), float64(dz)))
	if d < .00001 {
		return false
	}

	for _, distance := range []float32{.65, 1.0, 1.4} {
		lx, lz := m.X+dx/d*distance, m.Z+dz/d*distance
		if mobWorldClear(*m, lx, m.Y+1, lz) && mobSafeFooting(*m, lx, m.Y+1, lz) && mobWorldClear(*m, m.X, m.Y+1, m.Z) {
			m.Y += 1
			m.JumpTicks = 8
			return true
		}
	}
	return false
}

func mobWaterSurfaceY(m mobs.Mob) (int32, bool) {
	bx := int32(math.Floor(float64(m.X)))
	bz := int32(math.Floor(float64(m.Z)))
	baseY := int32(math.Floor(float64(m.Y + 0.1)))
	found := false
	topY := int32(-1)
	for dy := int32(-1); dy <= 2; dy++ {
		by := baseY + dy
		if by < 0 || by >= world.Height {
			continue
		}
		id := world.Default.GetBlock(bx, by, bz)
		if id == 8 || id == 9 {
			if !found || by > topY {
				topY = by
				found = true
			}
		} else if found {
			break
		}
	}
	if !found {
		return 0, false
	}

	surfaceY := float32(topY) + 0.88
	if m.Y > surfaceY+0.15 {
		return 0, false
	}
	return topY, true
}

func settleMobVertical(m *mobs.Mob) bool {
	if topWaterY, inWater := mobWaterSurfaceY(*m); inWater {
		m.FallDist = 0
		m.JumpTicks = 0
		surfaceY := float32(topWaterY) + 0.88
		submerge := mobsHeight(*m) * 0.55
		if submerge < 0.35 {
			submerge = 0.35
		}
		if submerge > 0.95 {
			submerge = 0.95
		}
		targetY := surfaceY - submerge
		diff := targetY - m.Y
		if diff > 0.05 {

			step := diff
			if step > 0.14 {
				step = 0.14
			}
			if mobWorldClear(*m, m.X, m.Y+step, m.Z) {
				m.Y += step
				return true
			}
		} else if diff < -0.05 {

			step := -diff
			if step > 0.16 {
				step = 0.16
			}
			for _, frac := range [...]float32{1.0, 0.5, 0.25} {
				if mobWorldClear(*m, m.X, m.Y-step*frac, m.Z) {
					m.Y -= step * frac
					return true
				}
			}
		}
		return false
	}
	if mobSafeFooting(*m, m.X, m.Y, m.Z) {
		m.JumpTicks = 0
	}
	if m.JumpTicks > 0 {
		m.JumpTicks -= 2
		return false
	}
	if mobGround(m.X, m.Y, m.Z) {
		return false
	}
	steps := []float32{.4, .2, .10, .05, .025}
	if m.Type == mobs.Chicken {

		steps = []float32{.16, .08, .04, .02}
	}
	for _, step := range steps {
		if mobWorldClear(*m, m.X, m.Y-step, m.Z) {
			m.Y -= step
			m.FallDist += step
			return true
		}
	}
	return false
}

func consumeMobFallDamage(m *mobs.Mob) float32 {
	if mobInWater(*m) {
		m.FallDist = 0
		return 0
	}
	if !mobGround(m.X, m.Y, m.Z) && !mobSafeFooting(*m, m.X, m.Y, m.Z) {
		return 0
	}
	dist := m.FallDist
	m.FallDist = 0
	if m.Type == mobs.Chicken || dist <= 3.0 {
		return 0
	}
	return float32(math.Floor(float64(dist - 3.0)))
}
func mobHeight(typ mobs.Species) float32 { d, _ := mobs.Info(typ); return d.Height }

func nearestMobTarget(sessions []*Session, m mobs.Mob, attract bool) *Session {
	var target, previous *Session
	nearest := float32(18 * 18)
	if !attract && m.Type == mobs.Zombie {
		nearest = 24 * 24
	}
	if attract {
		nearest = 7 * 7
	}
	previousDistance := nearest
	for _, s := range sessions {
		if s.State() != StateSpawned || s.IsDead() || s.isClosed() || s.GameMode() == 3 {
			continue
		}
		if !attract && (s.GameMode() == 1 || config.Properties.Difficulty == 0) {
			continue
		}
		if attract && !mobAttractsItem(m.Type, s.HeldItem()) {
			continue
		}
		x, y, z := s.Position()
		d := mobs.DistSq(m, x, y, z)
		if d < nearest {
			nearest, target = d, s
		}
		if s.EntityID == m.TargetID && d < previousDistance {
			previous, previousDistance = s, d
		}
	}

	if previous != nil && (target == nil || mobKeepPreviousTarget(previousDistance, nearest)) {
		return previous
	}
	return target
}

func spiderRetaliationTarget(sessions []*Session, m mobs.Mob) *Session {
	if m.AngryTicks <= 0 || m.TargetID == 0 {
		return nil
	}
	for _, s := range sessions {
		if s == nil || s.EntityID != m.TargetID || s.State() != StateSpawned ||
			s.IsDead() || s.isClosed() || s.GameMode() == 1 || s.GameMode() == 3 ||
			config.Properties.Difficulty == 0 {
			continue
		}
		x, y, z := s.Position()
		if mobs.DistSq(m, x, y, z) <= 18*18 {
			return s
		}
	}
	return nil
}

func creeperCanIgnite(m mobs.Mob, x, y, z float32) bool {
	dx, dz := m.X-x, m.Z-z
	return dx*dx+dz*dz < 4 &&
		mobLineOfSight(m.X, m.Y+mobsHeight(m)*.5, m.Z, x, y+.9, z)
}

func mobKeepPreviousTarget(previousDistance, nearestDistance float32) bool {
	return previousDistance <= nearestDistance*1.35
}

func nearestMate(all []mobs.Mob, self mobs.Mob) (mobs.Mob, bool) {
	if !mobs.IsPassive(self.Type) || self.Baby || self.LoveTicks <= 0 || self.BreedCooldown > 0 {
		return mobs.Mob{}, false
	}
	best := float32(8 * 8)
	var mate mobs.Mob
	found := false
	for _, other := range all {
		if other.ID == self.ID || other.Type != self.Type || other.Baby || other.LoveTicks <= 0 || other.BreedCooldown > 0 || !other.Living() {
			continue
		}
		if d := mobs.DistSq(other, self.X, self.Y, self.Z); d < best {
			best, mate, found = d, other, true
		}
	}
	return mate, found
}

func nearestParent(all []mobs.Mob, self mobs.Mob) (mobs.Mob, bool) {
	if !mobs.IsPassive(self.Type) || !self.Baby {
		return mobs.Mob{}, false
	}
	best := float32(10 * 10)
	var parent mobs.Mob
	found := false
	for _, other := range all {
		if other.ID == self.ID || other.Type != self.Type || other.Baby || !other.Living() {
			continue
		}
		if d := mobs.DistSq(other, self.X, self.Y, self.Z); d < best {
			best, parent, found = d, other, true
		}
	}
	return parent, found
}

func nearestLookPlayer(sessions []*Session, m mobs.Mob) *Session {
	var best *Session
	bestDist := float32(6 * 6)
	eyeY := m.Y + mobsHeight(m)*0.85
	for _, s := range sessions {
		if s == nil || s.State() != StateSpawned || s.IsDead() || s.isClosed() || s.GameMode() == 3 {
			continue
		}
		px, py, pz := s.Position()
		d := mobs.DistSq(m, px, py, pz)
		if d < bestDist && mobLineOfSight(m.X, eyeY, m.Z, px, py+1.5, pz) {
			bestDist, best = d, s
		}
	}
	return best
}

func mobPanicFleeTarget(m mobs.Mob) (float32, float32) {
	dx, dz := m.X-m.WanderX, m.Z-m.WanderZ
	length := float32(math.Hypot(float64(dx), float64(dz)))
	if length < 0.05 {
		rad := float64(m.Yaw) * math.Pi / 180
		dx, dz, length = float32(-math.Sin(rad)), float32(math.Cos(rad)), 1
	}
	return m.X + dx/length*8, m.Z + dz/length*8
}

func mergeMobTickState(current, initial, next mobs.Mob) mobs.Mob {
	if current.Health != initial.Health {
		next.Health = current.Health
	}

	if current.TargetID != initial.TargetID {
		next.TargetID = current.TargetID
	}
	if current.ManualFuse != initial.ManualFuse || current.FuseTicks != initial.FuseTicks {
		next.ManualFuse = current.ManualFuse
		next.FuseTicks = current.FuseTicks
	}
	if current.NavTicks != initial.NavTicks && current.NavTicks == 0 {
		next.NavTicks = 0
	}
	if current.ScaredTicks != initial.ScaredTicks {
		next.ScaredTicks = current.ScaredTicks
	}
	if current.AngryTicks != initial.AngryTicks {
		next.AngryTicks = current.AngryTicks
	}
	if current.KnockbackTicks != initial.KnockbackTicks {
		next.KnockbackTicks = current.KnockbackTicks
		next.KnockbackX, next.KnockbackY, next.KnockbackZ = current.KnockbackX, current.KnockbackY, current.KnockbackZ
		next.X, next.Y, next.Z = current.X, current.Y, current.Z
	}
	if current.BreedCooldown != initial.BreedCooldown {
		next.BreedCooldown = current.BreedCooldown
	}
	if current.LoveTicks != initial.LoveTicks {
		next.LoveTicks = current.LoveTicks
	}
	if current.AgeTicks != initial.AgeTicks {
		next.AgeTicks = current.AgeTicks
	}
	if current.Sheared != initial.Sheared {
		next.Sheared = current.Sheared
	}
	if current.WoolColor != initial.WoolColor {
		next.WoolColor = current.WoolColor
	}
	if current.FireTicks != initial.FireTicks {
		next.FireTicks = current.FireTicks
	}
	return next
}

func (l *Engine) tickMobs(tick int64) {
	if l.mobs == nil || tick%2 != 0 || !config.Core.World.MobAI {
		return
	}
	sessions := l.sessions.all()

	all := l.mobs.Snapshot()

	routesLeft := maxMobRoutesPerAITick
	for i, initial := range all {
		m := initial
		def, ok := mobs.Info(m.Type)
		if !ok || !m.Living() {
			continue
		}
		if def.Stub {
			continue
		}
		m.AgeTicks += 2
		if m.LoveTicks > 0 {
			m.LoveTicks -= 2
		}
		if m.BreedCooldown > 0 {
			m.BreedCooldown -= 2
		}
		if m.AttackCooldown > 0 {
			m.AttackCooldown -= 2
		}
		if m.AttackPoseTicks > 0 {
			m.AttackPoseTicks -= 2
		}
		m.Attacking = m.AttackPoseTicks > 0
		if m.ScaredTicks > 0 {
			m.ScaredTicks -= 2
			if m.ScaredTicks <= 0 {

				m.WanderTicks = 0
				m.NavTicks = 0
			}
		}
		if m.AngryTicks > 0 {
			m.AngryTicks -= 2
		}
		if m.KnockbackTicks > 0 {
			m.KnockbackTicks -= 2
			if m.KnockbackTicks < 0 {
				m.KnockbackTicks = 0
			}
		}
		if m.PathRetryTicks > 0 {
			m.PathRetryTicks -= 2
		}
		if m.LeapCooldown > 0 {
			m.LeapCooldown -= 2
		}
		if m.StrafeTicks > 0 {
			m.StrafeTicks -= 2
		}
		if m.FuseTicks > 2 {
			m.FuseTicks -= 2
		} else if m.FuseTicks > 0 {
			m.FuseTicks = 1
		}
		if m.Baby && m.AgeTicks >= 0 {
			m.Baby = false
			l.broadcastInWorld(world.Default, packet.MobMetadataState(m.ID, false, m.Sheared, m.FireTicks > 0, m.WoolColor, m.Type == mobs.Sheep, m.LoveTicks > 0, m.FuseTicks > 0, m.Moving))
		}
		if m.Type == mobs.Chicken && !m.Baby && m.AgeTicks > 0 {

			if m.EggLayTicks <= 0 {
				m.EggLayTicks = 6000 + int32(rand.Intn(6001))
			}
			m.EggLayTicks -= 2
			if m.EggLayTicks <= 0 {
				l.spawnDroppedItem(item.Stack{ID: 344, Count: 1}, m.X, m.Y+.3, m.Z, 0, 0, 0, 15)
				l.broadcastVisibleMob(m.ID, packet.LevelEvent(packet.LevelEventSoundPop, m.X, m.Y+.3, m.Z, 0))
				m.EggLayTicks = 6000 + int32(rand.Intn(6001))
			}
		}
		if m.Type == mobs.Sheep && m.AgeTicks%160 == 0 && rand.Intn(5) == 0 {
			bx, byFeet, bz := int32(math.Floor(float64(m.X))), int32(math.Floor(float64(m.Y))), int32(math.Floor(float64(m.Z)))
			grazed := false
			if byFeet >= 0 && byFeet < world.Height && world.Default.GetBlock(bx, byFeet, bz) == 31 {
				l.broadcastInWorld(world.Default, packet.EntityEvent(int64(m.ID), packet.EntityEventEatGrass, 0))
				l.broadcastInWorld(world.Default, packet.LevelEvent(packet.LevelEventParticleDestroy, float32(bx)+.5, float32(byFeet)+.5, float32(bz)+.5, 31))
				l.broadcastSound(packet.SoundBreak, float32(bx)+.5, float32(byFeet)+.5, float32(bz)+.5, 31)
				l.applyBlock(nil, bx, byFeet, bz, 0, 0)
				grazed = true
			} else if byFeet-1 >= 0 && world.Default.GetBlock(bx, byFeet-1, bz) == 2 {
				l.broadcastInWorld(world.Default, packet.EntityEvent(int64(m.ID), packet.EntityEventEatGrass, 0))
				l.broadcastInWorld(world.Default, packet.LevelEvent(packet.LevelEventParticleDestroy, float32(bx)+.5, float32(byFeet-1)+.7, float32(bz)+.5, 2))
				l.broadcastSound(packet.SoundBreak, float32(bx)+.5, float32(byFeet-1)+.5, float32(bz)+.5, 2)
				l.applyBlock(nil, bx, byFeet-1, bz, 3, 0)
				grazed = true
			}
			if grazed {
				if m.Baby && m.AgeTicks < 0 {
					m.AgeTicks += 1200
				}
				if m.Sheared {
					m.Sheared = false
					l.broadcastInWorld(world.Default, packet.MobMetadataState(m.ID, m.Baby, false, m.FireTicks > 0, m.WoolColor, true, m.LoveTicks > 0, m.FuseTicks > 0, m.Moving))
				}
			}
		}
		wasBurning := m.FireTicks > 0
		water, touchingFire, touchingLava := world.EnvironmentalContacts(m.X, m.Y, m.Z, def.Width, def.Height)
		if water {
			m.FireTicks = 0
		} else if touchingLava {
			if m.FireTicks < 300 {
				m.FireTicks = 300
			}
		} else if touchingFire {
			if m.FireTicks < 160 {
				m.FireTicks = 160
			}
		}

		if (m.Type == mobs.Zombie && !m.Baby) || m.Type == mobs.Skeleton {
			day := world.Time() % 24000
			if day >= 0 && day < 12000 && !l.isRaining() && m.AgeTicks%20 == 0 && mobSunExposed(m) && !water && !touchingLava {
				if m.FireTicks < 160 {
					m.FireTicks = 160
				}
			}
		}
		if m.FireTicks > 0 {
			if m.AgeTicks%60 == 0 {
				l.broadcastSound(packet.SoundFire, m.X, m.Y, m.Z, int32(m.Type))
			}
			m.FireTicks -= 2
			if m.FireTicks < 0 {
				m.FireTicks = 0
			}

			damage := m.AgeTicks%20 == 0
			if !damage && m.AgeTicks%10 == 0 && (touchingFire || touchingLava) {
				damage = true
			}
			if damage {
				m.Health--
				l.broadcastInWorld(world.Default, packet.EntityEvent(int64(m.ID), packet.EntityEventHurt, 0), packet.MobHealth(m.ID, maxFloat(m.Health, 0), m.MaxHealth()))
				l.broadcastSound(packet.SoundHurt, m.X, m.Y, m.Z, int32(m.Type))
			}
			if m.Health <= 0 {

				if m.FireTicks == 0 {
					m.FireTicks = 1
				}
				l.removeMob(m, true)
				all[i].Removed = true
				continue
			}
		}
		if wasBurning != (m.FireTicks > 0) {
			l.broadcastInWorld(world.Default, packet.MobMetadataState(m.ID, m.Baby, m.Sheared, m.FireTicks > 0, m.WoolColor, m.Type == mobs.Sheep, m.LoveTicks > 0, m.FuseTicks > 0, m.Moving))
		}
		if m.Y < 0 {
			l.removeMob(m, false)
			all[i].Removed = true
			continue
		}
		var target *Session
		if def.Passive {
			if m.ScaredTicks == 0 {
				target = nearestMobTarget(sessions, m, true)
			}
		} else if m.Type == mobs.Spider {
			if spiderHunts(0, world.Time()) {
				target = nearestMobTarget(sessions, m, false)
			} else if m.AngryTicks > 0 {
				target = spiderRetaliationTarget(sessions, m)
			}
		} else {
			target = nearestMobTarget(sessions, m, false)
		}

		if m.Type == mobs.Creeper {
			if m.ManualFuse {

				if m.FuseTicks <= 2 {
					l.creeperBlast(m)
					all[i].Removed = true
					continue
				}
				l.broadcastVisibleMob(m.ID, packet.CreeperSwell(m.ID, 30-m.FuseTicks, 30))
			} else {
				inSight := false
				if target != nil {
					px, py, pz := target.Position()
					if m.FuseTicks == 0 {
						inSight = creeperCanIgnite(m, px, py, pz)
					} else {
						inSight = creeperKeepFuse(m, px, py, pz)
					}
				}
				if inSight {
					if m.FuseTicks == 0 {
						m.FuseTicks = 30
						l.broadcastVisibleMob(m.ID, packet.CreeperFuse(m.ID, true),
							packet.EntityEvent(int64(m.ID), packet.EntityEventCreeperPrime, 0))
						l.broadcastInWorld(world.Default,
							packet.LevelEvent(1005, m.X, m.Y, m.Z, 0),
							packet.PlaySound("random.fuse", m.X, m.Y+0.5, m.Z, 1.0, 0.5),
						)
						l.broadcastSound(packet.SoundFuse, m.X, m.Y, m.Z, int32(m.Type))
					} else if m.FuseTicks <= 2 {
						l.creeperBlast(m)
						all[i].Removed = true
						continue
					} else {
						l.broadcastVisibleMob(m.ID, packet.CreeperSwell(m.ID, 30-m.FuseTicks, 30))
					}
				} else if m.FuseTicks > 0 {
					m.FuseTicks = 0
					l.broadcastVisibleMob(m.ID, packet.CreeperFuse(m.ID, false))
				}
			}
		}
		tx, tz := float32(0), float32(0)
		if target != nil {
			tx, _, tz = target.Position()
			m.TargetID = target.EntityID
			_, ty, _ := target.Position()

			meleeRange := hostileMeleeRangeSq(m.Type)
			if meleeRange > 0 && m.AttackCooldown <= 0 &&
				mobHostileTargetDistanceSq(m, tx, ty, tz) <= meleeRange &&
				mobLineOfSight(m.X, m.Y+def.Height*.8, m.Z, tx, ty+1.0, tz) {
				amount := hostileMeleeDamage(m.Type, config.Properties.Difficulty)
				m.AttackCooldown = hostileMeleeCooldown
				m.AttackPoseTicks = 12
				m.Attacking = true
				if m.Type == mobs.Zombie {
					l.broadcastVisibleMob(m.ID,
						packet.MobTarget(m.ID, target.EntityID),
						packet.MobMetadataState(m.ID, m.Baby, m.Sheared, m.FireTicks > 0, m.WoolColor, false, false, false, m.Moving, true))
				}

				l.broadcastVisibleMob(m.ID, packet.EntityEvent(int64(m.ID), packet.EntityEventArmSwing, 0))
				deathCause := lang.T("death.mob.generic")
				if m.Type == mobs.Zombie {
					deathCause = lang.T("death.mob.zombie")
				} else if m.Type == mobs.Spider {
					deathCause = lang.T("death.mob.spider")
				}
				if l.damagePlayerSource(target, combat.Source{Cause: combat.CauseEntityAttack, Amount: amount, AttackerEID: int64(m.ID)}, deathCause) {
					l.mobKnockbackPlayer(target, m.X, m.Z, 0.35, 0.22)
					if m.Type == mobs.Zombie && m.FireTicks > 0 && !target.fireResistant() {
						l.ignitePlayer(target, zombieBurnDuration(config.Properties.Difficulty))
					}
				}
			}
			if m.Type == mobs.Skeleton {
				ds := mobHostileTargetDistanceSq(m, tx, ty, tz)
				if ds <= skeletonBowRangeSq {
					canSee := mobLineOfSight(m.X, m.Y+1.55, m.Z, tx, ty+1.0, tz)
					if canSee {
						m.Attacking = true
						if m.AttackCooldown <= 0 && mobFacingTarget(m.Yaw, m.X, m.Z, tx, tz, 18) &&
							skeletonMayShoot(m.AttackCooldown, ds, true, true, skeletonAttackRoll()) {
							l.broadcastVisibleMob(m.ID, packet.MobTarget(m.ID, target.EntityID))
							l.mobFireArrow(m, target)
							m.AttackCooldown = skeletonBowCooldown
						}
					}
				}
			}

		}
		if target != nil && def.Passive {
			px, _, pz := target.Position()
			ds := (m.X-px)*(m.X-px) + (m.Z-pz)*(m.Z-pz)
			if ds < 3.6 {
				tx, tz = m.X, m.Z
			}
		}
		if target != nil && m.Type == mobs.Zombie {

			m.Attacking = mobs.DistSq(m, tx, m.Y, tz) < 7*7 || m.AttackPoseTicks > 0
		}
		partner, hasMate := nearestMate(all, m)
		parent, hasParent := mobs.Mob{}, false
		if m.ScaredTicks > 0 && def.Passive {
			hasMate = false
			target = nil
			m.TargetID = 0
			tx, tz = mobPanicFleeTarget(m)
		} else if hasMate {

			target = nil
			m.TargetID = 0
			ds := (m.X-partner.X)*(m.X-partner.X) + (m.Z-partner.Z)*(m.Z-partner.Z)
			if ds < 5.3 {
				m.CourtshipTicks += 2
				tx, tz = m.X, m.Z
			} else {
				m.CourtshipTicks = 0
				tx, tz = partner.X, partner.Z
			}
		} else if target == nil && m.ScaredTicks <= 0 {
			m.CourtshipTicks = 0

			if m.Type != mobs.Spider || m.AngryTicks <= 0 || spiderHunts(0, world.Time()) {
				m.TargetID = 0
			}
			if def.Passive && m.Baby {
				parent, hasParent = nearestParent(all, m)
			}
			if hasParent {
				ds := (m.X-parent.X)*(m.X-parent.X) + (m.Z-parent.Z)*(m.Z-parent.Z)
				if ds > 2.4*2.4 {
					tx, tz = parent.X, parent.Z
				} else {
					tx, tz = m.X, m.Z
				}
			} else {
				if m.WanderTicks <= 0 && m.RestTicks <= 0 {
					m.WanderX = m.X + (rand.Float32()-.5)*10
					m.WanderZ = m.Z + (rand.Float32()-.5)*10
					m.WanderTicks = int32(40 + rand.Intn(80))
				}
				if m.RestTicks > 0 {
					m.RestTicks -= 2
					tx, tz = m.X, m.Z
				} else {
					tx, tz = m.WanderX, m.WanderZ
					m.WanderTicks -= 2
					dx, dz := tx-m.X, tz-m.Z
					if m.WanderTicks <= 0 || dx*dx+dz*dz < .16 {
						m.WanderTicks = 0
						m.RestTicks = 16 + int32(rand.Intn(50))
					}
				}
			}
		}
		if target != nil {
			m.CourtshipTicks = 0
		}
		if m.Type == mobs.Skeleton {

			if world.Time()%24000 < 12000 {
				if !mobSunExposed(m) {
					m.NavTicks = 0
					tx, tz = m.X, m.Z
				} else {
					if m.WanderTicks <= 0 {
						sx, sz, ok := skeletonShelter(m)
						if !ok {
							sx, sz = m.X, m.Z
						}
						m.WanderX, m.WanderZ, m.WanderTicks = sx, sz, 40
					}
					tx, tz = m.WanderX, m.WanderZ
					m.WanderTicks -= 2
				}
			} else if target != nil {
				px, py, pz := target.Position()
				ds := mobHostileTargetDistanceSq(m, px, py, pz)
				canSee := ds < skeletonBowRangeSq && mobLineOfSight(m.X, m.Y+1.55, m.Z, px, py+1, pz)
				if skeletonKeepDistance(ds, canSee) {
					m.NavTicks = 0
					tx, tz = m.X, m.Z
				}
			}
		}
		if m.Type == mobs.Creeper && m.FuseTicks > 0 {
			m.NavTicks = 0
			tx, tz = m.X, m.Z
		}
		if m.KnockbackTicks > 0 {
			tx, tz = m.X, m.Z
			m.NavTicks = 0
		}

		if m.NavTicks > 0 {
			gx, gz := tx-m.NavGoalX, tz-m.NavGoalZ
			if gx*gx+gz*gz > 4 || (gx*gx+gz*gz < .05 && (tx-m.X)*(tx-m.X)+(tz-m.Z)*(tz-m.Z) < .05) {
				m.NavTicks = 0
			}
		}

		if m.NavTicks > 0 {
			ndx, ndz := m.NavX-m.X, m.NavZ-m.Z
			if ndx*ndx+ndz*ndz < .15 || m.NavTicks <= 2 {
				m.NavTicks = 0
			} else {
				tx, tz = m.NavX, m.NavZ
				m.NavTicks -= 2
			}
		}
		dx, dz := tx-m.X, tz-m.Z
		oldX, oldZ := m.X, m.Z
		dist := float32(math.Hypot(float64(dx), float64(dz)))
		moved := false
		nearby := all
		if dist > .15 {
			speed := mobWalkingSpeed(def, m)
			if speed > dist {
				speed = dist
			}

			desired := yawTo(m.X, m.Z, tx, tz)
			turnStep := float32(22)
			faceTol := float32(45)
			if target != nil || m.ScaredTicks > 0 {
				turnStep = 40
				faceTol = 65
			}
			m.Yaw = smoothMobYaw(m.Yaw, desired, turnStep)
			facing := float32(math.Abs(float64(normalizeMobYawDelta(m.Yaw-desired)))) < faceTol
			nx, nz := m.X+dx/dist*speed, m.Z+dz/dist*speed
			moved = facing && mobActorClear(m, nx, m.Y, nz, nearby, sessions) && tryMobStep(&m, nx, nz)
			if !moved && facing && routesLeft > 0 && mobNeedsPath(m, tx, tz) {
				routesLeft--
				m.NavGoalX, m.NavGoalZ = tx, tz
				m.PathRetryTicks = 12
				if wx, wy, wz, ok := nextMobWaypoint3(m, tx, tz); ok {
					m.NavX, m.NavY, m.NavZ, m.NavTicks = wx, wy, wz, 32
					m.NavGoalX, m.NavGoalZ = tx, tz
					wdx, wdz := wx-m.X, wz-m.Z
					length := float32(math.Hypot(float64(wdx), float64(wdz)))
					if length > 0.01 {
						newX, newZ := m.X+wdx/length*speed, m.Z+wdz/length*speed

						wayYaw := yawTo(m.X, m.Z, wx, wz)
						m.Yaw = smoothMobYaw(m.Yaw, wayYaw, 16)
						if mobFacingTarget(m.Yaw, m.X, m.Z, wx, wz, 28) {
							moved = mobActorClear(m, newX, m.Y, newZ, nearby, sessions) && tryMobStep(&m, newX, newZ)
						}
					}
				}
			}
			if !moved && facing && target != nil && m.Type == mobs.Spider {
				moved = spiderTryWallClimb(&m, tx, tz)
			}
			if !moved && facing && target == nil && !hasMate && !hasParent {

				m.WanderTicks = 0
			}
			if moved {
				travelX, travelZ := m.X-oldX, m.Z-oldZ
				if travelX*travelX+travelZ*travelZ > 0.00001 {
					m.Yaw = smoothMobYaw(m.Yaw, yawTo(0, 0, travelX, travelZ), 5)
				}
			}
		}

		if !moved {
			if hasMate && m.ScaredTicks <= 0 {
				m.Yaw = smoothMobYaw(m.Yaw, yawTo(m.X, m.Z, partner.X, partner.Z), 9)
			} else if target != nil {
				targetX, _, targetZ := target.Position()
				m.Yaw = smoothMobYaw(m.Yaw, yawTo(m.X, m.Z, targetX, targetZ), 14)
			} else if m.IdleLookTicks > 0 {
				m.IdleLookTicks -= 2
			} else if rand.Intn(35) == 0 {
				m.IdleLookTicks = int32(15 + rand.Intn(30))
				m.IdleLookYaw = m.Yaw + float32(rand.Intn(65)-32)
			}
		}

		if m.KnockbackTicks > 0 || m.KnockbackY != 0 {
			moved = applyMobKnockbackStep(&m)
		}
		if !moved && m.KnockbackTicks <= 0 && !hasMate {
			moved = mobSeparate(&m, nearby, sessions)
		}
		if m.KnockbackY <= 0 && settleMobVertical(&m) {
			moved = true
		}
		if fallDmg := consumeMobFallDamage(&m); fallDmg > 0 {
			m.Health -= fallDmg
			l.broadcastVisibleMob(m.ID,
				packet.EntityEvent(int64(m.ID), packet.EntityEventHurt, 0),
				packet.MobHealth(m.ID, maxFloat(m.Health, 0), m.MaxHealth()))
			l.broadcastSound(packet.SoundHurt, m.X, m.Y, m.Z, int32(m.Type))
			if m.Health <= 0 {
				l.removeMob(m, true)
				all[i].Removed = true
				continue
			}
		}
		if m.Y <= 0 {
			l.removeMob(m, false)
			all[i].Removed = true
			continue
		}
		if m.AmbientTicks <= 0 {
			m.AmbientTicks = 120 + int32(rand.Intn(200))
		} else {
			m.AmbientTicks -= 2
			if m.AmbientTicks <= 0 {
				l.broadcastVisibleMob(m.ID, packet.EntityEvent(int64(m.ID), packet.EntityEventAmbient, 0))
				m.AmbientTicks = 140 + int32(rand.Intn(200))
			}
		}

		committed, stored := l.mobs.Update(m.ID, func(curr *mobs.Mob) {
			*curr = mergeMobTickState(*curr, initial, m)
		})
		if !stored {
			continue
		}
		m = committed
		all[i] = m
		if initial.TargetID != m.TargetID {
			l.broadcastVisibleMob(m.ID, packet.MobTarget(m.ID, m.TargetID))
		}
		if l.entities != nil {
			l.entities.Update(m.ID, func(e *entity.Entity) { e.Position = entity.Vec3{X: m.X, Y: m.Y, Z: m.Z} })
		}
		if initial.Moving != moved || initial.Attacking != m.Attacking {
			m.Moving = moved
			l.mobs.Update(m.ID, func(x *mobs.Mob) { x.Moving = moved; x.Attacking = m.Attacking })
			l.broadcastVisibleMob(m.ID, packet.MobMetadataState(m.ID, m.Baby, m.Sheared, m.FireTicks > 0, m.WoolColor, m.Type == mobs.Sheep, m.LoveTicks > 0, m.FuseTicks > 0, moved, m.Attacking))
		}

		if hasMate {
			m.HeadYaw = constrainedHeadYaw(m.Yaw, m.HeadYaw, yawTo(m.X, m.Z, partner.X, partner.Z))
		} else if target != nil {
			targetX, _, targetZ := target.Position()
			m.HeadYaw = constrainedHeadYaw(m.Yaw, m.HeadYaw, yawTo(m.X, m.Z, targetX, targetZ))
		} else if !moved && m.IdleLookTicks > 0 && m.ScaredTicks <= 0 {
			m.HeadYaw = constrainedHeadYaw(m.Yaw, m.HeadYaw, m.IdleLookYaw)
		} else {
			m.HeadYaw = constrainedHeadYaw(m.Yaw, m.HeadYaw, m.Yaw)
		}
		m.Pitch = 0
		l.mobs.Update(m.ID, func(curr *mobs.Mob) { curr.HeadYaw = m.HeadYaw; curr.Pitch = 0 })
		bodyTurned := float32(math.Abs(float64(normalizeMobYawDelta(m.Yaw-initial.Yaw)))) > 1.5
		headTurned := float32(math.Abs(float64(normalizeMobYawDelta(m.HeadYaw-initial.HeadYaw)))) > 1.5
		if moved || bodyTurned || headTurned {
			onGround := mobGround(m.X, m.Y, m.Z)
			l.broadcastVisibleMob(m.ID, packet.MoveMobOrientation(m.ID, m.X, m.Y, m.Z, m.Yaw, 0, m.HeadYaw, onGround))
		}
		if m.LoveTicks > 0 && m.AgeTicks%40 == 0 {
			l.broadcastInWorld(world.Default, packet.LevelEvent(packet.LevelEventParticleHeart, m.X, m.Y+1, m.Z, 0))
		}
		if m.LoveTicks > 0 && m.BreedCooldown == 0 && m.CourtshipTicks >= 40 && m.AgeTicks%20 == 0 {
			for _, other := range all {
				if other.ID == m.ID || other.Type != m.Type || other.LoveTicks <= 0 || other.CourtshipTicks < 36 || other.BreedCooldown > 0 || other.Baby || m.Baby || mobs.DistSq(m, other.X, other.Y, other.Z) > 5.3 || !mobFacingTarget(m.Yaw, m.X, m.Z, other.X, other.Z, 26) || !mobFacingTarget(other.Yaw, other.X, other.Z, m.X, m.Z, 26) {
					continue
				}
				if m.ID > other.ID {
					continue
				}
				childColor := m.WoolColor
				if m.Type == mobs.Sheep && rand.Intn(2) == 0 {
					childColor = other.WoolColor
				}
				if _, ok := l.spawnMob(m.Type, (m.X+other.X)*.5, m.Y, (m.Z+other.Z)*.5, true, childColor); ok {
					l.mobs.Update(m.ID, func(x *mobs.Mob) { x.LoveTicks = 0; x.BreedCooldown = 6000 })
					l.mobs.Update(other.ID, func(x *mobs.Mob) { x.LoveTicks = 0; x.BreedCooldown = 6000 })
					l.broadcastInWorld(world.Default, packet.LevelEvent(packet.LevelEventParticleHeart, m.X, m.Y+1, m.Z, 0))
				}
				break
			}
		}
	}
}

func (l *Engine) mobFireArrow(m mobs.Mob, target *Session) {
	x, y, z := target.Position()
	vx, vy, vz, ok := skeletonArrowVelocity(m.X, m.Y+1.4, m.Z, x, y+1.2, z)
	if !ok {
		return
	}
	if l.entities == nil {
		return
	}

	startX, startZ := m.X+vx*.45, m.Z+vz*.45
	e := l.entities.Spawn(entity.KindProjectile, entity.Vec3{X: startX, Y: m.Y + 1.4, Z: startZ})
	a := &entity.Arrow{Base: entity.Base{ID: e.ID, Kind: entity.KindProjectile, X: startX, Y: m.Y + 1.4, Z: startZ, VX: vx, VY: vy, VZ: vz, Alive: true}, OwnerEID: int64(m.ID), Damage: 2, Spawned: time.Now()}
	rt := l.rtState()
	rt.projectilesMu.Lock()
	rt.arrows[e.ID] = a
	rt.projectilesMu.Unlock()
	yaw, pitch := arrowRotation(vx, vy, vz)
	l.broadcastVisibleMob(m.ID, packet.EntityEvent(int64(m.ID), packet.EntityEventArmSwing, 0))
	l.broadcastInWorld(world.Default, packet.AddEntity(e.ID, arrowEntityType, a.X, a.Y, a.Z, vx, vy, vz, yaw, pitch))
	l.broadcastSound(packet.SoundBow, m.X, m.Y+1, m.Z, int32(m.Type))
}

func (l *Engine) creeperBlast(m mobs.Mob) {
	l.removeMob(m, false)
	explodePitch := float32(0.84 + rand.Float64()*0.72)
	l.broadcastNear(m.X, m.Z, 128,
		packet.PlaySound("random.explode", m.X, m.Y, m.Z, 4.0, explodePitch),
		packet.LevelEvent(2004, m.X, m.Y, m.Z, 0),
	)
	for _, s := range l.sessions.all() {
		if s.IsDead() || s.State() != StateSpawned || l.worldOf(s) != world.Default {
			continue
		}
		px, py, pz := s.Position()
		dSq := mobs.DistSq(m, px, py, pz)
		if dSq < 36 {
			dist := math.Sqrt(float64(dSq))
			dmg := creeperBlastDamage(config.Properties.Difficulty, dist)
			if dmg > 0 && l.damagePlayerSource(s, combat.Source{Cause: combat.CauseGeneric, Amount: dmg}, lang.T("death.mob.creeper")) {
				strength := float32(0.8 * (1.0 - dist/6.0))
				if strength < 0.2 {
					strength = 0.2
				}
				l.mobKnockbackPlayer(s, m.X, m.Z, strength, 0.38)
			}
		}
	}
	if l.mobs != nil && config.Properties.Difficulty > 0 {
		for _, other := range l.mobs.Snapshot() {
			if other.ID == m.ID || !other.Living() {
				continue
			}
			dSq := mobs.DistSq(m, other.X, other.Y, other.Z)
			if dSq >= 36 {
				continue
			}
			dmg := creeperBlastDamage(config.Properties.Difficulty, math.Sqrt(float64(dSq)))
			if dmg <= 0 {
				continue
			}
			updated, ok := l.mobs.Update(other.ID, func(x *mobs.Mob) {
				x.Health -= dmg
			})
			if !ok {
				continue
			}
			l.broadcastVisibleMob(other.ID,
				packet.EntityEvent(int64(other.ID), packet.EntityEventHurt, 0),
				packet.MobHealth(other.ID, maxFloat(updated.Health, 0), updated.MaxHealth()))
			l.broadcastSound(packet.SoundHurt, updated.X, updated.Y, updated.Z, int32(updated.Type))
			if updated.Health <= 0 {
				l.removeMob(updated, true)
			}
		}
	}

	breakBlocks := l.gameRuleBool("mobGriefing")
	if l.apiRuntime != nil {
		ev := &ccapi.EntityExplodeEvent{X: m.X, Y: m.Y, Z: m.Z, Radius: 3, BreakBlocks: breakBlocks}
		l.apiRuntime.Events.EmitEntityExplode(ev)
		if ev.Cancelled() {
			return
		}
		breakBlocks = ev.BreakBlocks
	}
	if !breakBlocks {
		return
	}
	const radius = 3
	n := 0
	dropsSpawned := 0
	cleared := make([][3]int32, 0, 64)
	allowDrops := l.gameRuleBool("doTileDrops")
	for dx := -radius; dx <= radius; dx++ {
		for dy := -radius; dy <= radius; dy++ {
			for dz := -radius; dz <= radius; dz++ {
				if dx*dx+dy*dy+dz*dz > radius*radius || n >= 100 {
					continue
				}
				x, y, z := int32(math.Floor(float64(m.X)))+int32(dx), int32(math.Floor(float64(m.Y)))+int32(dy), int32(math.Floor(float64(m.Z)))+int32(dz)
				if y <= 0 || y >= world.Height {
					continue
				}
				id := world.Default.GetBlock(x, y, z)
				if id == 0 || id == 7 || id == 49 || block.IsFluid(id) || id == 54 || id == 146 || id == 130 {
					continue
				}
				if id == blockTNT {
					l.igniteTNT(x, y, z, int32(10+rand.Intn(20)))
					cleared = append(cleared, [3]int32{x, y, z})
					n++
					continue
				}
				fragile := isGroundPlant(id) || block.IsAttachment(id)
				if !fragile && rand.Float32() > .60 {
					continue
				}
				meta := world.Default.GetMeta(x, y, z)
				l.applyBlock(nil, x, y, z, 0, 0)
				cleared = append(cleared, [3]int32{x, y, z})
				n++
				if allowDrops && dropsSpawned < 32 && rand.Float32() <= 0.33 {
					drop := item.DropForTool(id, meta, 278)
					if !drop.Empty() {
						vx := (rand.Float32() - 0.5) * 0.2
						vy := 0.18 + rand.Float32()*0.1
						vz := (rand.Float32() - 0.5) * 0.2
						l.spawnDroppedItem(drop, float32(x)+0.5, float32(y)+0.5, float32(z)+0.5, vx, vy, vz, PickupDelayBlock)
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

const levelDBEntitiesKey = "~cc_meta_entities"

func (l *Engine) saveMobs() error {
	if l.mobs == nil {
		return nil
	}
	data, err := json.Marshal(l.mobs.Snapshot())
	if err != nil {
		return err
	}
	return world.Default.PutMetaRecord(worldDirPath(), levelDBEntitiesKey, data)
}

func (l *Engine) loadMobs() error {
	dir := worldDirPath()
	data, ok, err := world.Default.GetMetaRecord(dir, levelDBEntitiesKey)
	if err != nil {
		return err
	}
	if !ok {

		legacy := filepath.Join(dir, "entities.json")
		if raw, rerr := os.ReadFile(legacy); rerr == nil {
			data = raw
			ok = true
			_ = world.Default.PutMetaRecord(dir, levelDBEntitiesKey, raw)
			_ = os.Remove(legacy)
		}
	}
	if !ok || len(data) == 0 {
		return nil
	}
	var list []mobs.Mob
	if err := json.Unmarshal(data, &list); err != nil {
		return err
	}
	l.mobs.Restore(list)
	for _, m := range l.mobs.Snapshot() {
		if !l.entities.RegisterFixed(entity.Entity{ID: m.ID, Kind: entity.KindMob, Position: entity.Vec3{X: m.X, Y: m.Y, Z: m.Z}, Alive: true}) {
			l.mobs.Remove(m.ID)
		}
	}
	return nil
}

type mobDeathPending struct {
	id      int32
	x, y, z float32
	at      time.Time
}

func (l *Engine) queueMobRemoval(id int32, x, y, z float32) {
	l.mobDeathsMu.Lock()
	l.mobDeaths = append(l.mobDeaths, mobDeathPending{id: id, x: x, y: y, z: z, at: time.Now().Add(1400 * time.Millisecond)})
	l.mobDeathsMu.Unlock()
}

func (l *Engine) flushMobRemovals(now time.Time) {
	l.mobDeathsMu.Lock()
	var expired []mobDeathPending
	remaining := l.mobDeaths[:0]
	for _, d := range l.mobDeaths {
		if now.Before(d.at) {
			remaining = append(remaining, d)
		} else {
			expired = append(expired, d)
		}
	}
	l.mobDeaths = remaining
	l.mobDeathsMu.Unlock()
	for _, d := range expired {

		for i := 0; i < 8; i++ {
			dx := float32((i%4)-1) * .18
			dz := float32((i/4)*2-1) * .18
			l.broadcastInWorldNear(world.Default, d.x, d.z, 64, packet.LevelEvent(packet.LevelEventParticleEvaporation, d.x+dx, d.y+.3+float32(i%3)*.20, d.z+dz, 0))
		}
		l.broadcastInWorld(world.Default, packet.RemoveEntity(d.id))
	}
}

func spiderHunts(angerTicks int32, worldTime int32) bool {
	if angerTicks > 0 {
		return true
	}
	clock := worldTime % 24000
	if clock < 0 {
		clock += 24000
	}
	return clock > 13184 && clock < 22800
}
