//   _____            _             _____
//  / ____|          | |           / ____|
// | |     ___  _ __ | |_ _ __ ___| |     __ _ _ __ _ __ ___
// | |    / _ \| '_ \| __| '__/ _ \ |    / _` | '__| '__/ _ \
// | |___| (_) | | | | |_| | | (_) | |___| (_| | |  | | | (_) |
//  \_____\___/|_| |_|\__|_|  \___/ \_____\__,_|_|  |_|  \___/
// author: vk.com/kamacyta

package server

import (
	"bytes"
	"math"
	"math/rand"
	"strings"
	"time"

	ccapi "ControCarro/api"
	"ControCarro/block"
	"ControCarro/combat"
	"ControCarro/config"
	"ControCarro/entity"
	"ControCarro/lang"
	"ControCarro/logger"
	"ControCarro/mobs"
	"ControCarro/packet"
	"ControCarro/protocol"
	"ControCarro/world"
)

var (
	SpawnX float32
	SpawnY float32
	SpawnZ float32
)

func resolveWorldSpawn() {
	if x, y, z, ok := world.Default.Spawn(); ok {
		if y >= 0 && y < world.Height {
			SpawnX, SpawnY, SpawnZ = float32(x)+0.5, float32(y), float32(z)+0.5
			logger.Info("World spawn loaded at %.1f %.1f %.1f", SpawnX, SpawnY, SpawnZ)
			return
		}

		sx, sy, sz := world.Default.FindSafeSpawn(x, z, 24)
		SpawnX, SpawnY, SpawnZ = float32(sx)+0.5, float32(sy), float32(sz)+0.5
		world.Default.SetSpawn(sx, sy, sz)
		logger.Debug("World spawn sentinel resolved at %.1f %.1f %.1f", SpawnX, SpawnY, SpawnZ)
		return
	}
	x, y, z := world.Default.FindSafeSpawn(0, 0, 24)
	SpawnX, SpawnY, SpawnZ = float32(x)+0.5, float32(y), float32(z)+0.5
	world.Default.SetSpawn(x, y, z)
	logger.Debug("World spawn resolved at %.1f %.1f %.1f", SpawnX, SpawnY, SpawnZ)
}

func spawnY() float32 { return SpawnY }

func ensureNotStuck(sess *Session) bool {
	x, y, z := sess.Position()
	w := world.Default
	isNether := false
	if mw, ok := world.Worlds.Get(sess.WorldName()); ok && mw != nil && mw.World != nil {
		w = mw.World
		isNether = mw.Dimension == world.DimensionNether
	}

	bx := int32(math.Floor(float64(x)))
	bz := int32(math.Floor(float64(z)))

	body := block.Box(float64(x)-0.3, float64(y), float64(z)-0.3, float64(x)+0.3, float64(y)+1.8, float64(z)+0.3)
	if !w.Collides(body) {
		return false
	}

	if isNether {
		sx, sy, sz := w.FindSafeNetherSpawn(bx, bz, 8)
		nx, ny, nz := float32(sx)+0.5, float32(sy), float32(sz)+0.5
		sess.setPosition(nx, ny, nz, 0, 0)
		sess.setMotion(0, 0, 0)
		sess.resetFall(ny)
		return true
	}

	surface := float32(w.HighestBlock(bx, bz) + 1)

	sess.setPosition(x, surface, z, 0, 0)
	sess.setMotion(0, 0, 0)
	sess.resetFall(surface)

	return true
}

func (l *Engine) damagePlayer(sess *Session, amount float32, cause string) {
	src := combat.New(combat.CauseGeneric, amount)
	l.damagePlayerSource(sess, src, cause)
}

func (l *Engine) damagePlayerSource(sess *Session, src combat.Source, deathMessage string) bool {
	if src.Amount <= 0 || sess.IsDead() {
		return false
	}
	if gm := sess.GameMode(); gm == 1 || gm == 3 {
		return false
	}
	if src.Cause == combat.CauseFall && !l.gameRuleBool("fallDamage") {
		return false
	}

	if (src.Cause == combat.CauseEntityAttack || src.Cause == combat.CauseProjectile) && !sess.canTakeHit(time.Now()) {
		return false
	}

	amount := src.Amount
	if src.Cause != combat.CauseDrowning && src.Cause != combat.CauseSuffocation && src.Cause != combat.CauseVoid &&
		src.Cause != combat.CauseFall && src.Cause != combat.CauseStarvation && src.Cause != combat.CauseSuicide &&
		src.Cause != combat.CauseFireTick {
		points := sess.armorPoints(combat.ArmorPoints)
		amount = combat.ReduceByArmor(amount, points)
		if points > 0 && amount > 0 {
			l.damageArmorWithUnbreaking(sess, 1)
		}
	}
	if enchRed := armorEnchantReduction(sess, src.Cause); enchRed > 0 {
		amount *= (1.0 - enchRed)
	}

	if amount <= 0 {
		return false
	}
	if l.apiRuntime != nil {
		ev := &ccapi.PlayerDamageEvent{
			Player: apiPlayer{listener: l, sess: sess},
			Cause:  deathMessage,
			Amount: amount,
		}
		l.apiRuntime.Events.EmitPlayerDamage(ev)
		if ev.Cancelled() || ev.Amount <= 0 {
			return false
		}
		amount = ev.Amount
	}
	if src.Cause != combat.CauseVoid && src.Cause != combat.CauseSuicide {
		if amp, ok := sess.effectAmplifier(effectResistance); ok {
			reduction := float32(amp+1) * 0.20
			if reduction > 0.80 {
				reduction = 0.80
			}
			amount *= (1.0 - reduction)
			if amount <= 0 {
				return false
			}
		}
	}

	amount = sess.absorbDamage(amount)
	if amount <= 0 {
		l.broadcast(packet.EntityEvent(sess.EntityID, packet.EntityEventHurt, 0))
		return true
	}
	if l.tryTotemRescue(sess, src.Cause, amount) {
		return true
	}
	health := sess.applyDamage(amount)
	l.sendPackets(sess, packet.HealthUpdate(sess.EntityID, health))
	l.broadcast(packet.EntityEvent(sess.EntityID, packet.EntityEventHurt, 0))
	logger.Debug("%s took %.2f damage, %.2f health left", sess.Name(), amount, health)

	if health <= 0 {
		l.killPlayer(sess, deathMessage)
	} else if src.Cause == combat.CauseEntityAttack && src.AttackerEID != 0 && src.AttackerEID != sess.EntityID {
		if reflectDmg := thornsReflectDamage(sess); reflectDmg > 0 {
			if attacker := l.sessions.byEntityID(src.AttackerEID); attacker != nil {
				l.damagePlayerSource(attacker, combat.Source{Cause: combat.CauseCactus, Amount: reflectDmg}, lang.T("death.thorns", sess.Name()))
			} else if l.mobs != nil {
				if updated, ok := l.mobs.Update(int32(src.AttackerEID), func(curr *mobs.Mob) { curr.Health -= reflectDmg }); ok {
					l.broadcastVisibleMob(updated.ID,
						packet.EntityEvent(int64(updated.ID), packet.EntityEventHurt, 0),
						packet.MobHealth(updated.ID, maxFloat(updated.Health, 0), updated.MaxHealth()))
					if updated.Health <= 0 {
						l.removeMob(updated, true)
					}
				}
			}
		}
	}
	return true
}

func (l *Engine) damageArmor(sess *Session, amount int32) {
	if sess.inventoryStore().DamageArmor(amount) {
		l.sendArmorContent(sess)
	}
}

func (l *Engine) applyDamageEvent(sess *Session, dmg combat.Damage, deathMessage string) bool {
	return l.damagePlayerSource(sess, dmg, deathMessage)
}

func (l *Engine) killPlayer(sess *Session, cause string) {
	if !sess.markDead() {
		return
	}

	l.dismountSessionVehicle(sess, false)
	l.returnAnvilInputs(sess)
	l.returnEnchantInputs(sess)
	if windowID, hasWin := sess.ContainerWindowID(); hasWin {
		if cx, cy, cz, open := sess.OpenChest(); open {
			sess.clearOpenChest()
			if l.chestViewerCount(cx, cy, cz, nil) == 0 {
				l.broadcastChestLid(cx, cy, cz, false)
			}
		}
		sess.clearOpenFurnace()
		if ax, ay, az, aid, open := sess.OpenExtra(); open {
			if aid == world.BlockEnderChest && l.enderViewers(ax, ay, az, sess) == 0 {
				l.broadcast(enderChestLidPacket(ax, ay, az, false), enderChestSoundPacket(ax, ay, az, false))
			}
			sess.clearOpenExtra()
		}
		l.closeVirtualChest(sess, false)
		l.sendPackets(sess, packet.ContainerClose(windowID))
	}
	sess.setGliding(false)
	sess.setSneaking(false)
	sess.setSprinting(false)
	if sess.burning() {
		sess.extinguish()
	}

	keepInv := l.gameRuleBool("keepInventory")
	message := "§e" + sess.Name() + " §7" + cause
	if l.apiRuntime != nil {
		ev := &ccapi.PlayerDeathEvent{
			Player:        apiPlayer{listener: l, sess: sess},
			Message:       message,
			KeepInventory: keepInv,
		}
		l.apiRuntime.Events.EmitPlayerDeath(ev)
		keepInv = ev.KeepInventory
		message = ev.Message
	}
	if !keepInv {
		l.dropInventoryOnDeath(sess)
	}

	x, y, z := sess.Position()
	xp := sess.resetXP()
	if xp > 91 {
		xp = 91
	}
	if xp > 0 {
		l.spawnXPOrbInWorld(sess.WorldName(), x, y+0.2, z, xp)
	}

	l.savePlayer(sess)

	w := l.worldOf(sess)
	flagsPkt := packet.SetEntityFlags(sess.EntityID, sess.playerFlags())
	l.sendPackets(sess,
		packet.HealthUpdate(sess.EntityID, 0),
		flagsPkt,
	)
	l.broadcastInWorld(w,
		flagsPkt,
		packet.EntityEvent(sess.EntityID, packet.EntityEventDeath, 0),
	)

	rx, ry, rz := float32(SpawnX), spawnY(), float32(SpawnZ)
	l.sendPackets(sess, packet.Respawn(rx, ry, rz))

	if message != "" {
		l.broadcastMessage(message)
	}

	logger.Info("%s died: %s", sess.Name(), cause)
}

func (l *Engine) respawnPlayer(sess *Session) {
	if !sess.IsDead() {
		return
	}

	rx, ry, rz := float32(SpawnX), spawnY(), float32(SpawnZ)
	if l.apiRuntime != nil {
		ev := &ccapi.PlayerRespawnEvent{
			Player:   apiPlayer{listener: l, sess: sess},
			Position: ccapi.Vec3{X: rx, Y: ry, Z: rz},
		}
		l.apiRuntime.Events.EmitPlayerRespawn(ev)
		rx, ry, rz = ev.Position.X, ev.Position.Y, ev.Position.Z
	}

	primary := world.Worlds.Primary()
	targetWorld := config.Properties.LevelName
	targetDim := int32(world.DimensionOverworld)
	if primary != nil {
		targetWorld = primary.Name
		targetDim = int32(primary.Dimension)
	}
	oldWorld := sess.WorldName()
	oldDim := sess.Dimension()
	crossDim := oldDim != targetDim
	crossWorld := oldWorld != "" && targetWorld != "" && !strings.EqualFold(oldWorld, targetWorld)

	l.clearEffects(sess)
	sess.reviveAt(rx, ry, rz)
	if l.entities != nil {
		l.entities.Update(int32(sess.EntityID), func(e *entity.Entity) {
			e.Position = entity.Vec3{X: rx, Y: ry, Z: rz}
		})
	}
	sess.lockMovementTo(rx, ry, rz)
	sess.protectAfterRespawn(time.Now().Add(3 * time.Second))

	yaw, pitch := sess.Rotation()
	level, _, progress := sess.XPState()

	if crossDim || crossWorld {
		sess.grantMotionGrace(2 * time.Second)
		l.despawnVisibleMobsFor(sess)
		l.clearHologramsFor(sess, oldWorld)
		l.clearNPCsFor(sess, oldWorld)
		if l.sessions != nil {
			for _, other := range l.sessions.all() {
				if other == sess || other == nil || other.isClosed() || other.State() != StateSpawned {
					continue
				}
				if strings.EqualFold(other.WorldName(), oldWorld) {
					l.sendPackets(other, packet.RemoveEntity(int32(sess.EntityID)))
					l.sendPackets(sess, packet.RemoveEntity(int32(other.EntityID)))
				}
			}
		}

		sess.mu.Lock()
		oldSent := make([][2]int32, 0, len(sess.sentChunks))
		for c := range sess.sentChunks {
			oldSent = append(oldSent, c)
		}
		sess.sentChunks = make(map[[2]int32]bool)
		sess.queuedChunks = make(map[[2]int32]bool)
		sess.chunkQueue = nil
		sess.lastChunkX = chunkCoord(rx)
		sess.lastChunkZ = chunkCoord(rz)
		sess.mu.Unlock()

		sess.setWorld(targetWorld, targetDim)

		radius := sess.ViewDistance()
		if radius < 2 {
			radius = 4
		}
		clientRadius := radius + 2
		if clientRadius > 12 {
			clientRadius = 12
		}
		makeChunkRadiusPkt := func(r int32) []byte {
			b := new(bytes.Buffer)
			b.WriteByte(0x46)
			protocol.WriteSignedVarInt(b, r)
			return b.Bytes()
		}

		if crossDim {
			sess.mu.Lock()
			sess.dimChangingUntil = time.Now().Add(3 * time.Second)
			sess.mu.Unlock()
			l.sendPackets(sess, packet.ChangeDimension(targetDim, rx, ry, rz, true))
			l.sendPackets(sess,
				makeChunkRadiusPkt(clientRadius),
				packet.SetTime(world.Time()),
			)
		} else {
			l.sendPackets(sess, makeChunkRadiusPkt(0))
			newCX, newCZ := chunkCoord(rx), chunkCoord(rz)
			var clears [][]byte
			for _, c := range oldSent {
				dx, dz := abs32(c[0]-newCX), abs32(c[1]-newCZ)
				if dx > radius || dz > radius {
					clears = append(clears, emptyChunkPacket(c[0], c[1]))
					if len(clears) >= 16 {
						l.sendPackets(sess, clears...)
						clears = clears[:0]
					}
				}
			}
			if len(clears) > 0 {
				l.sendPackets(sess, clears...)
			}
			l.sendPackets(sess, makeChunkRadiusPkt(clientRadius), packet.SetTime(world.Time()))
		}
		l.syncWeatherTo(sess)
		l.queueChunks(sess, chunkCoord(rx), chunkCoord(rz), radius)
		l.flushChunkQueue(sess, chunkBytesPerFlush*8)
		if crossDim {
			l.sendPackets(sess, packet.PlayStatus(3))
		}
	}

	l.sendPackets(
		sess,
		packet.Respawn(rx, ry, rz),
		packet.MovePlayerWithState(sess.EntityID, rx, ry, rz, yaw, pitch, packet.MovePlayerModeTeleport, false),
		packet.HealthUpdate(sess.EntityID, packet.MaxHealth),
		packet.UpdateExperience(sess.EntityID, level, progress),
		packet.SetEntityFlags(sess.EntityID, sess.playerFlags()),
	)

	l.sendInventoryContent(sess)
	l.sendPackets(sess, l.heldEquipmentPacket(sess))
	l.broadcastArmor(sess)
	if EnablePlayerEntities {
		l.respawnPlayerForViewers(sess)
		if (crossDim || crossWorld) && l.sessions != nil {
			for _, other := range l.sessions.all() {
				if other == sess || other == nil || other.isClosed() || other.State() != StateSpawned {
					continue
				}
				if strings.EqualFold(other.WorldName(), targetWorld) {
					oUUID, _, _ := other.Profile()
					ox, oy, oz := other.Position()
					oyaw, opitch := other.Rotation()
					l.sendPackets(sess,
						packet.AddPlayer(other.EntityID, oUUID, other.Name(), ox, oy, oz, oyaw, opitch),
						packet.SetEntityFlags(other.EntityID, other.playerFlags()),
						packet.MobArmorEquipment(other.EntityID, other.ArmorSnapshot()),
						l.heldEquipmentPacket(other),
						l.offhandEquipmentPacket(other),
					)
				}
			}
		}
	}

	if SendEntityData {
		l.sendPackets(sess, packet.SetEntityDataWithName(sess.EntityID, sess.NameTag()))
	}
	l.syncPlayerFlags(sess)

	if crossDim || crossWorld {
		l.sendExistingDrops(sess)
		l.sendExistingXPOrbs(sess)
		l.sendExistingHolograms(sess)
		l.sendExistingNPCs(sess)
		l.sendExistingVehicles(sess)
	} else {
		l.queueChunks(sess, chunkCoord(rx), chunkCoord(rz), sess.ViewDistance())
		l.flushChunkQueue(sess, chunkBytesPerFlush*4)
	}

	logger.Info("%s respawned", sess.Name())
}

func (l *Engine) checkBreathing(sess *Session) {
	if sess.IsDead() {
		return
	}

	if gm := sess.GameMode(); gm == 1 || gm == 3 {
		return
	}

	x, y, z := sess.Position()

	eyeX := float64(x)
	eyeY := float64(y) + packet.EyeHeight
	eyeZ := float64(z)
	w := l.worldOf(sess)
	headBlock := w.GetBlock(
		int32(math.Floor(eyeX)),
		int32(math.Floor(eyeY)),
		int32(math.Floor(eyeZ)),
	)
	inWater := headBlock == world.BlockWater || headBlock == 8
	sess.setUnderwater(inWater)
	if inWater {
		sess.extinguish()
	}

	playerBox := block.Box(
		float64(x)-0.3, float64(y), float64(z)-0.3,
		float64(x)+0.3, float64(y)+1.8, float64(z)+0.3,
	)
	if w.SuffocatesAtEye(eyeX, eyeY, eyeZ, playerBox) {
		l.applyDamageEvent(sess, combat.Damage{Cause: combat.CauseSuffocation, Amount: 1}, "задохнулся в блоках")
		return
	}

	if inWater && sess.hasEffect(effectWaterBreathing) {
		air, changed, _ := sess.updateAir(false)
		if changed {
			sess.setUnderwater(false)
			l.sendPackets(sess, packet.SetEntityAirWithFlags(sess.EntityID, air, sess.playerFlags()))
		}
		return
	}

	if inWater {
		if resp := armorRespirationLevel(sess); resp > 0 && rand.Intn(int(resp)+1) != 0 {
			return
		}
	}
	air, changed, drowning := sess.updateAir(inWater)

	if changed {
		l.sendPackets(sess, packet.SetEntityAirWithFlags(sess.EntityID, air, sess.playerFlags()))
	}

	if drowning {
		l.applyDamageEvent(sess, combat.Damage{Cause: combat.CauseDrowning, Amount: 2}, "утонул")
	}
}

func (l *Engine) checkEnvironmentalHazards(sess *Session) {
	if sess.IsDead() || sess.State() != StateSpawned {
		return
	}
	if gm := sess.GameMode(); gm == 1 || gm == 3 {
		return
	}
	w := l.worldOf(sess)
	x, y, z := sess.Position()
	bx, by, bz := int32(math.Floor(float64(x))), int32(math.Floor(float64(y))), int32(math.Floor(float64(z)))
	water, fire, lava := world.EnvironmentalContactsInWorld(w, x, y, z, playerHalfWidth*2, playerHeight)
	if water {
		if sess.burning() {
			sess.extinguish()
			l.broadcastWorld(sess.WorldName(), packet.SetEntityFlags(sess.EntityID, sess.playerFlags()))
		}
	}
	switch {
	case water:
		return
	case lava && !sess.fireResistant():
		l.ignitePlayer(sess, 15)
		sess.resetFallCurrent()
		l.applyDamageEvent(sess, combat.Damage{Cause: combat.CauseLava, Amount: 4}, "сгорел в лаве")
	case fire && !sess.fireResistant():
		l.ignitePlayer(sess, 8)
		l.applyDamageEvent(sess, combat.Damage{Cause: combat.CauseFire, Amount: 1}, "сгорел")
	case touchesCactusInWorld(w, bx, by, bz):
		l.applyDamageEvent(sess, combat.Damage{Cause: combat.CauseCactus, Amount: 1}, "укололся о кактус")
	}
}

func touchesCactus(x, y, z int32) bool {
	return touchesCactusInWorld(world.Default, x, y, z)
}

func touchesCactusInWorld(w *world.World, x, y, z int32) bool {
	if w == nil {
		w = world.Default
	}
	for _, p := range [][3]int32{{x, y, z}, {x + 1, y, z}, {x - 1, y, z}, {x, y, z + 1}, {x, y, z - 1}} {
		if w.GetBlock(p[0], p[1], p[2]) == 81 {
			return true
		}
	}
	return false
}
