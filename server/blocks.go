//   _____            _             _____
//  / ____|          | |           / ____|
// | |     ___  _ __ | |_ _ __ ___| |     __ _ _ __ _ __ ___
// | |    / _ \| '_ \| __| '__/ _ \ |    / _` | '__| '__/ _ \
// | |___| (_) | | | | |_| | | (_) | |___| (_| | |  | | | (_) |
//  \_____\___/|_| |_|\__|_|  \___/ \_____\__,_|_|  |_|  \___/
// author: vk.com/kamacyta

package server

import (
	"fmt"
	"time"

	ccapi "ControCarro/api"
	"ControCarro/block"
	"ControCarro/config"
	"ControCarro/farming"
	"ControCarro/item"
	"ControCarro/lang"
	"ControCarro/logger"
	"ControCarro/packet"
	"ControCarro/protocol"
	"ControCarro/world"
)

const BroadcastBlockUpdates = true

const (
	ActionStartBreak  = 0
	ActionAbortBreak  = 1
	ActionStopBreak   = 2
	ActionReleaseItem = 5

	ActionSpawnSameDimension = 7
	ActionSpawnOverworld     = 13
	ActionSpawnNether        = 14

	ActionJump          = 8
	ActionStartSprint   = 9
	ActionStopSprint    = 10
	ActionStartSneak    = 11
	ActionStopSneak     = 12
	ActionStartGlide    = 15
	ActionStopGlide     = 16
	ActionContinueBreak = 18
)

func isRespawnAction(action int32) bool {
	return action == ActionSpawnSameDimension ||
		action == ActionSpawnOverworld ||
		action == ActionSpawnNether
}

func (l *Engine) canPlayBlockSound(x, y, z int32) bool {
	key := [3]int32{x, y, z}
	now := time.Now().UnixNano() / int64(time.Millisecond)
	rt := l.rtState()

	rt.soundMu.Lock()
	defer rt.soundMu.Unlock()

	if now-rt.blockSound[key] < 120 {
		return false
	}

	rt.blockSound[key] = now

	return true
}

func (l *Engine) canPlayHitSound(x, y, z int32) bool {
	key := [3]int32{x, y, z}
	now := time.Now().UnixNano() / int64(time.Millisecond)
	rt := l.rtState()

	rt.soundMu.Lock()
	defer rt.soundMu.Unlock()

	if now-rt.hitSound[key] < 220 {
		return false
	}

	rt.hitSound[key] = now

	return true
}

func (l *Engine) gcSoundCooldowns() {
	now := time.Now().UnixNano() / int64(time.Millisecond)
	rt := l.rtState()

	rt.soundMu.Lock()
	defer rt.soundMu.Unlock()

	for k, v := range rt.blockSound {
		if now-v > 60000 {
			delete(rt.blockSound, k)
		}
	}

	for k, v := range rt.hitSound {
		if now-v > 60000 {
			delete(rt.hitSound, k)
		}
	}
}

const (
	reachSurvival = 7.5
	reachCreative = 14.0
)

func withinReach(sess *Session, x, y, z int32) bool {
	px, py, pz := sess.Position()

	reach := float32(reachSurvival)
	if sess.GameMode() == 1 || sess.GameMode() == 3 {
		reach = reachCreative
	}

	dx := px - (float32(x) + 0.5)
	dy := (py + packet.EyeHeight) - (float32(y) + 0.5)
	dz := pz - (float32(z) + 0.5)

	distSq := dx*dx + dy*dy + dz*dz

	return distSq <= reach*reach
}

func blockEventData(blockID int32, damage int32, face int32) int32 {
	return blockID | (damage << 8) | (face << 16)
}

func faceOffset(face int32) (int32, int32, int32) {
	switch face {
	case 0:
		return 0, -1, 0
	case 1:
		return 0, 1, 0
	case 2:
		return 0, 0, -1
	case 3:
		return 0, 0, 1
	case 4:
		return -1, 0, 0
	case 5:
		return 1, 0, 0
	default:
		return 0, 0, 0
	}
}

func (l *Engine) broadcastSound(soundID byte, x, y, z float32, extraData int32) {
	l.broadcastWorldSound(world.Default, soundID, x, y, z, extraData)
}

func (l *Engine) applyBlock(actor *Session, x, y, z, id, meta int32) {
	w := l.worldOf(actor)
	oldID := w.GetBlock(x, y, z)
	oldMeta := w.GetMeta(x, y, z)
	w.SetBlock(x, y, z, id, meta)

	if oldID != id || oldMeta != (meta&0x0f) {
		if w == world.Default {
			scheduleFluidAround(x, y, z)
			if id == fireBlockID {
				world.Default.ScheduleTick(world.ScheduledFire, [3]int32{x, y, z}, 0, 30)
			} else if oldID == fireBlockID {
				world.Default.CancelTick(world.ScheduledFire, [3]int32{x, y, z})
			}
			if id != fireBlockID || oldID != id {
				l.scheduleFireAround(x, y, z)
			}
		}
	}

	if BroadcastBlockUpdates {
		l.broadcastBlockUpdate(w, x, y, z, id, meta)
	}
	if w == world.Default && (oldID != id || oldMeta != (meta&0x0f)) {
		l.settleFarmingAround(x, y, z)
		if config.Core.World.Redstone {
			l.propagateRedstone(x, y, z)
		}
	}
}

func (l *Engine) handlePlayerAction(sess *Session, packetData []byte) {
	if len(packetData) < 2 {
		return
	}

	stream := protocol.NewReader(packetData[1:])

	_ = stream.SignedVarInt()
	action := stream.SignedVarInt()
	x := stream.SignedVarInt()
	y := int32(stream.VarInt())
	z := stream.SignedVarInt()
	face := stream.SignedVarInt()
	if stream.Err() != nil {
		return
	}

	if sess.IsDead() {
		if isRespawnAction(action) {
			l.respawnPlayer(sess)
			return
		}

		logger.Debug("%s sent action=%d while dead", sess.Name(), action)

		return
	}

	if isRespawnAction(action) {
		sess.mu.Lock()
		changing := !sess.dimChangingUntil.IsZero() && time.Now().Before(sess.dimChangingUntil)
		if changing {
			sess.dimChangingUntil = time.Time{}
		}
		sess.mu.Unlock()
		if changing {
			px, py, pz := sess.Position()
			yaw, pitch := sess.Rotation()
			l.sendPackets(sess,
				packet.PlayStatus(3),
				packet.MovePlayerWithState(sess.EntityID, px, py, pz, yaw, pitch, packet.MovePlayerModeTeleport, false),
			)
		}
		return
	}
	if action == ActionReleaseItem {
		sess.suppressSwingSound(350 * time.Millisecond)
		sess.cancelFoodUse()
		l.releaseBow(sess)
		return
	}

	switch action {
	case ActionStartSneak:
		sess.setSneaking(true)
		l.broadcastPlayerActionFlags(sess)
		return
	case ActionStopSneak:
		sess.setSneaking(false)
		l.broadcastPlayerActionFlags(sess)
		return
	case ActionJump:
		amount := float32(exhaustionJump)
		if sess.Sprinting() {
			amount = exhaustionSprintJump
		}
		l.applyExhaustion(sess, amount)
		return
	case ActionStartSprint:
		if sess.CanSprint() {
			sess.setSprinting(true)
			l.broadcastPlayerActionFlags(sess)
		}
		return
	case ActionStopSprint:
		sess.setSprinting(false)
		l.broadcastPlayerActionFlags(sess)
		return
	case ActionStartGlide:
		chest := sess.inventoryStore().ArmorSlot(1)
		if chest.ID == 444 && (chest.Damage < 431 || sess.GameMode() == 1) {
			sess.setGliding(true)
			sess.resetFallCurrent()
			l.broadcastPlayerActionFlags(sess)
		} else {
			sess.setGliding(false)
			l.sendPackets(sess, packet.SetEntityFlags(sess.EntityID, sess.playerFlags()))
		}
		return
	case ActionStopGlide:
		sess.setGliding(false)
		l.broadcastPlayerActionFlags(sess)
		return
	}

	if y < 0 || y >= world.Height {
		return
	}

	if action == ActionStartBreak || action == ActionContinueBreak {
		if !withinReach(sess, x, y, z) {
			logger.Debug("%s tried to break a block out of reach: %d %d %d", sess.Name(), x, y, z)
			return
		}
	}

	w := l.worldOf(sess)
	blockID := w.GetBlock(x, y, z)

	if action == ActionStartBreak || action == ActionContinueBreak {
		if blockID == fireBlockID {
			l.extinguishFireAt(sess, x, y, z)
			return
		}
		if face >= 0 && face <= 5 {
			dx, dy, dz := faceOffset(face)
			fx, fy, fz := x+dx, y+dy, z+dz
			if w.GetBlock(fx, fy, fz) == fireBlockID {

				l.extinguishFireAt(sess, fx, fy, fz)
				return
			}
		}
	}
	if blockID <= 0 {
		return
	}
	if action == ActionStartBreak || action == ActionContinueBreak {
		l.broadcastBlockSwing(sess)
	}

	switch action {
	case ActionStartBreak:
		held := sess.HeldItem()

		breakTicks := l.playerBreakTicks(sess, blockID, held)
		if breakTicks <= 0 {
			breakTicks = 1
		}
		sess.beginBreak(x, y, z, blockID, held.ID, breakTicks, time.Now())

		l.broadcastWorldLevelEvent(w,
			packet.LevelEventBlockStartBreak,
			float32(x), float32(y), float32(z),
			65535/breakTicks,
		)

		l.broadcastWorldLevelEvent(w,
			packet.LevelEventParticlePunchBlock,
			float32(x), float32(y), float32(z),
			blockEventData(blockID, 0, face),
		)

		if breakTicks > 1 {
			l.broadcastWorldSound(w, packet.SoundHit,
				float32(x)+0.5, float32(y)+0.5, float32(z)+0.5, blockID)
		}

	case ActionContinueBreak:

		held := sess.HeldItem()
		sess.mu.Lock()
		active := sess.breakActive && sess.breakX == x && sess.breakY == y && sess.breakZ == z && sess.breakBlockID == blockID
		sess.mu.Unlock()
		if !active {
			breakTicks := l.playerBreakTicks(sess, blockID, held)
			if breakTicks < 1 {
				breakTicks = 1
			}
			sess.beginBreak(x, y, z, blockID, held.ID, breakTicks, time.Now())
		}

		l.broadcastWorldLevelEvent(w,
			packet.LevelEventParticlePunchBlock,
			float32(x), float32(y), float32(z),
			blockEventData(blockID, 0, face),
		)

		if l.playerBreakTicks(sess, blockID, held) > 1 && l.canPlayHitSound(x, y, z) {
			l.broadcastWorldSound(w,
				packet.SoundHit,
				float32(x)+0.5, float32(y)+0.5, float32(z)+0.5,
				blockID,
			)
		}

	case ActionAbortBreak, ActionStopBreak:
		if action == ActionAbortBreak {
			sess.cancelBreak()
		}
		l.broadcastWorldLevelEvent(w,
			packet.LevelEventBlockStopBreak,
			float32(x), float32(y), float32(z),
			0,
		)
	}
}

func inSpawnProtection(sess *Session, x, z int32) bool {
	radius := config.Properties.SpawnProtection
	if radius <= 0 || isAdmin(sess) {
		return false
	}
	if sess != nil {
		if mw, ok := world.Worlds.Get(sess.WorldName()); ok && mw != nil && mw.World != world.Default {
			return false
		}
	}
	return abs32(x-int32(SpawnX)) <= radius && abs32(z-int32(SpawnZ)) <= radius
}

func (l *Engine) handleRemoveBlock(sess *Session, packetData []byte) {
	if len(packetData) < 2 {
		return
	}

	stream := protocol.NewReader(packetData[1:])

	x := stream.SignedVarInt()
	y := int32(stream.VarInt())
	z := stream.SignedVarInt()
	if stream.Err() != nil {
		return
	}

	if sess.IsDead() {
		return
	}

	if y <= 0 || y >= world.Height {
		return
	}

	w := l.worldOf(sess)

	if gm := sess.GameMode(); gm == 2 || gm == 3 {
		l.sendPackets(sess, packet.UpdateBlock(x, y, z, w.GetBlock(x, y, z), w.GetMeta(x, y, z)))
		return
	}

	if !withinReach(sess, x, y, z) {
		logger.Debug("%s tried to remove a block out of reach: %d %d %d", sess.Name(), x, y, z)

		l.sendPackets(sess, packet.UpdateBlock(x, y, z, w.GetBlock(x, y, z), w.GetMeta(x, y, z)))

		return
	}

	if inSpawnProtection(sess, x, z) {
		l.sendPackets(sess, packet.UpdateBlock(x, y, z, w.GetBlock(x, y, z), w.GetMeta(x, y, z)))
		l.sendMessage(sess, lang.T("world.spawn_protected"))
		return
	}

	blockID := w.GetBlock(x, y, z)
	if blockID <= 0 {
		return
	}
	l.broadcastBlockSwing(sess)

	if blockID == fireBlockID {
		l.extinguishFireAt(sess, x, y, z)
		return
	}

	if item.Unbreakable(blockID) {

		l.sendPackets(sess, packet.UpdateBlock(x, y, z, blockID, w.GetMeta(x, y, z)))
		return
	}

	blockMeta := w.GetMeta(x, y, z)

	if sess.GameMode() != 1 {
		held := sess.HeldItem()
		expected := l.playerBreakTicks(sess, blockID, held)
		if expected > 2 && !sess.breakReady(x, y, z, blockID, held.ID, time.Now()) {
			l.sendPackets(sess, packet.UpdateBlock(x, y, z, blockID, blockMeta))
			l.broadcastWorldLevelEvent(w, packet.LevelEventBlockStopBreak, float32(x), float32(y), float32(z), 0)
			return
		}
	}

	if !l.canPlayBlockSound(x, y, z) {
		return
	}

	if l.apiRuntime != nil {
		event := &ccapi.BlockBreakEvent{
			Player: apiPlayer{listener: l, sess: sess},
			Block:  ccapi.BlockSnapshot{X: x, Y: y, Z: z, ID: blockID, Meta: blockMeta},
		}
		l.apiRuntime.Events.EmitBlockBreak(event)
		if event.Cancelled() {
			sess.cancelBreak()
			l.sendPackets(sess, packet.UpdateBlock(x, y, z, blockID, blockMeta))
			l.broadcastWorldLevelEvent(w, packet.LevelEventBlockStopBreak, float32(x), float32(y), float32(z), 0)
			return
		}
	}

	l.broadcastWorldLevelEvent(w, packet.LevelEventBlockStopBreak, float32(x), float32(y), float32(z), 0)
	l.broadcastWorldLevelEvent(w, packet.LevelEventParticleDestroy, float32(x), float32(y), float32(z), blockID|(blockMeta<<8))

	chestPrimaryX, chestPrimaryY, chestPrimaryZ := x, y, z
	if blockID == blockItemFrame {
		l.popItemFrameContents(sess, x, y, z, true)
	}

	if isChestID(blockID) {
		chestPrimaryX, chestPrimaryY, chestPrimaryZ = world.ChestPrimary(x, y, z)
	}
	l.applyBlock(sess, x, y, z, world.BlockAir, 0)

	if blockID == block.SignPost || blockID == block.WallSign {
		world.ClearSignText(x, y, z)
	}

	if isChestID(blockID) {
		l.spillChest(x, y, z, chestPrimaryX, chestPrimaryY, chestPrimaryZ)
	}

	if blockID == IDFurnaceBlock || blockID == IDFurnaceLitBlock {
		l.spillFurnace(x, y, z)
	}
	if world.ContainerSlots(blockID) > 0 || blockID == world.BlockEnderChest || blockID == world.BlockAnvil || blockID == blockEnchantingTable {
		l.spillExtra(x, y, z)
	}

	if blockID == IDBedBlock {
		colour := world.BedColour(x, y, z)

		l.breakBedHalf(sess, x, y, z, blockMeta)

		if blockMeta&bedHeadFlag != 0 {
			l.spawnBlockDrop(sess, item.IDBed, colour, x, y, z)
		}

		world.ClearBedColour(x, y, z)
	} else if !l.breakDoor(sess, x, y, z, blockID, blockMeta) {
		if !l.spawnFarmingHarvest(sess, blockID, blockMeta, x, y, z) {
			l.spawnBlockDrop(sess, blockID, blockMeta, x, y, z)
		}
	}

	if blockID == world.BlockMobSpawner {
		w.ClearSpawnerState(x, y, z)
	}
	if sess.GameMode() == 0 {
		if xp := blockExperience(blockID); xp > 0 {
			l.spawnXPOrbInWorld(sess.WorldName(), float32(x)+0.5, float32(y)+1, float32(z)+0.5, xp)
		}
	}

	if sess.GameMode() != 1 {
		held := sess.HeldItem()
		if cost := item.MiningDurabilityCostForBlock(held.ID, blockID); cost > 0 && item.UnbreakingConsumesDurability(held, false, nil) {
			after, changed, _ := sess.damageHeld(cost)
			if changed {
				l.sendInventorySlot(sess, sess.HeldSlot(), after)
			}
		}
	}

	if isChestID(blockID) {

		l.resyncChestNeighbours(x, y, z)
	}
	if blockID == world.BlockObsidian || blockID == world.BlockPortal {
		l.breakConnectedPortal(sess, x, y, z)
	}

	if w == world.Default {
		l.settleAround(x, y, z)
	} else {
		l.settleAttachmentsAroundInWorld(w, x, y, z)
	}

	logger.Debug("%s broke %d:%d at %d %d %d", sess.Name(), blockID, blockMeta, x, y, z)
}

const (
	playerHalfWidth = 0.3
	playerHeight    = 1.8
)

func (l *Engine) blockBlockedByPlayer(bx, by, bz int32) bool {
	return l.blockBlockedByPlayerInWorld(world.Default, bx, by, bz)
}

func (l *Engine) blockBlockedByPlayerInWorld(w *world.World, bx, by, bz int32) bool {
	minX := float32(bx)
	maxX := float32(bx) + 1
	minY := float32(by)
	maxY := float32(by) + 1
	minZ := float32(bz)
	maxZ := float32(bz) + 1

	for _, s := range l.sessions.all() {
		if s.isClosed() || s.State() != StateSpawned {
			continue
		}

		if s.GameMode() == 3 {
			continue
		}
		if w != nil && l.worldOf(s) != w {
			continue
		}

		px, py, pz := s.Position()

		if px+playerHalfWidth <= minX || px-playerHalfWidth >= maxX {
			continue
		}

		if pz+playerHalfWidth <= minZ || pz-playerHalfWidth >= maxZ {
			continue
		}

		if py+playerHeight <= minY || py >= maxY {
			continue
		}

		return true
	}

	return false
}

func placementTarget(x, y, z, face, clicked int32) (int32, int32, int32) {
	if clicked != block.Air && !block.IsFluid(clicked) && block.Replaceable(clicked) {
		return x, y, z
	}
	dx, dy, dz := faceOffset(face)
	return x + dx, y + dy, z + dz
}

func (l *Engine) handleUseItem(sess *Session, packetData []byte) {
	if sess.IsDead() || sess.GameMode() == 3 {
		return
	}
	if len(packetData) < 2 {
		return
	}

	stream := protocol.NewReader(packetData[1:])

	x := stream.SignedVarInt()
	y := int32(stream.VarInt())
	z := stream.SignedVarInt()

	_ = stream.VarInt()
	face := stream.SignedVarInt()
	_ = stream.LFloat()
	hitY := stream.LFloat()
	_ = stream.LFloat()
	_ = stream.LFloat()
	_ = stream.LFloat()
	_ = stream.LFloat()
	_ = stream.SignedVarInt()
	held := readSlot(stream)
	if stream.Err() != nil {
		return
	}

	itemID := held.ID
	itemMeta := held.Damage

	sess.suppressSwingSound(350 * time.Millisecond)

	if face < 0 {
		serverHeld := sess.HeldItem()
		if itemID == 384 && (serverHeld.ID == 384 || sess.GameMode() == 1) {
			l.throwExperienceBottle(sess)
			return
		}
		if itemID == itemSplashPotion && (serverHeld.ID == itemSplashPotion || sess.GameMode() == 1) {
			l.throwSplashPotion(sess)
			return
		}
		if itemID == 332 && (serverHeld.ID == 332 || sess.GameMode() == 1) {
			l.throwSnowball(sess)
			return
		}
		if itemID == 344 && (serverHeld.ID == 344 || sess.GameMode() == 1) {
			l.throwEgg(sess)
			return
		}
		if itemID == 368 && (serverHeld.ID == 368 || sess.GameMode() == 1) {
			l.throwEnderPearl(sess)
			return
		}
		if itemID == 261 && serverHeld.ID == 261 {
			sess.startBowUse(time.Now())
			return
		}
		if item.IsFood(serverHeld.ID, serverHeld.Damage) || isDrinkableItem(serverHeld.ID, serverHeld.Damage) {
			sess.startFoodUse(serverHeld, sess.HeldSlot(), time.Now())
			return
		}
		return
	}
	if face > 5 {
		return
	}
	if withinReach(sess, x, y, z) {

		l.broadcastBlockSwing(sess)
	}

	w := l.worldOf(sess)
	clicked := w.GetBlock(x, y, z)
	if l.apiRuntime != nil {
		ev := &ccapi.PlayerInteractEvent{
			Player: apiPlayer{listener: l, sess: sess},
			Block:  ccapi.BlockSnapshot{X: x, Y: y, Z: z, ID: clicked, Meta: w.GetMeta(x, y, z)},
			Face:   face,
			Item:   ccapi.ItemSnapshot{ID: itemID, Damage: itemMeta, Count: held.Count},
		}
		l.apiRuntime.Events.EmitPlayerInteract(ev)
		if ev.Cancelled() {
			return
		}
	}
	if clicked == blockItemFrame && !sess.Sneaking() {
		if withinReach(sess, x, y, z) {
			l.interactItemFrame(sess, x, y, z)
		}
		return
	}
	if block.Interactive(clicked) && !sess.Sneaking() {
		if !withinReach(sess, x, y, z) {
			return
		}
		switch clicked {
		case IDChestBlock, IDTrappedChestBlock:
			l.openChest(sess, x, y, z)
		case IDFurnaceBlock, IDFurnaceLitBlock:
			l.openFurnace(sess, x, y, z)
		case world.BlockHopper, world.BlockDispenser, world.BlockDropper, world.BlockBrewingStand, world.BlockEnderChest, world.BlockAnvil:
			l.openExtra(sess, x, y, z, clicked)
		case blockEnchantingTable:
			l.openEnchantingTable(sess, x, y, z)
		case blockCauldron:
			l.interactCauldron(sess, x, y, z)
		case blockNoteBlock:
			l.interactNoteBlock(sess, x, y, z)
		case blockRepeaterOff, blockRepeaterOn:
			l.interactRepeater(sess, x, y, z)
		case IDBedBlock:

			return
		default:
			l.activateInteractiveBlock(sess, x, y, z, clicked)
		}
		return
	}

	if itemID == 384 && (sess.HeldItem().ID == 384 || sess.GameMode() == 1) {
		l.throwExperienceBottle(sess)
		return
	}
	if itemID == itemSplashPotion && (sess.HeldItem().ID == itemSplashPotion || sess.GameMode() == 1) {
		l.throwSplashPotion(sess)
		return
	}
	if itemID == 332 && (sess.HeldItem().ID == 332 || sess.GameMode() == 1) {
		l.throwSnowball(sess)
		return
	}
	if itemID == 344 && (sess.HeldItem().ID == 344 || sess.GameMode() == 1) {
		l.throwEgg(sess)
		return
	}
	if itemID == 368 && (sess.HeldItem().ID == 368 || sess.GameMode() == 1) {
		l.throwEnderPearl(sess)
		return
	}

	if itemID == 259 && sess.HeldItem().ID == 259 && clicked == blockTNT && withinReach(sess, x, y, z) {
		if sess.GameMode() != 1 {
			if after, changed, _ := sess.damageHeld(1); changed {
				l.sendInventorySlot(sess, sess.HeldSlot(), after)
			}
		}
		l.igniteTNT(x, y, z, tntFuseTicks)
		return
	}

	if itemID == 259 && sess.HeldItem().ID == 259 {
		if !l.handleFlintAndSteel(sess, x, y, z, face) {
			dx, dy, dz := faceOffset(face)
			px, py, pz := x+dx, y+dy, z+dz
			if py >= 0 && py < world.Height {
				l.sendPackets(sess, packet.UpdateBlock(px, py, pz, w.GetBlock(px, py, pz), w.GetMeta(px, py, pz)))
			}
		}
		return
	}

	if itemID == itemItemFrame && (sess.HeldItem().ID == itemItemFrame || sess.GameMode() == 1) {
		if l.handlePlaceItemFrame(sess, x, y, z, face) {
			return
		}
	}

	if itemID == itemBoat && (sess.HeldItem().ID == itemBoat || sess.GameMode() == 1) {
		if l.handlePlaceVehicle(sess, itemID, itemMeta, x, y, z, face) {
			return
		}
	}

	if itemID == spawnEggItemID {
		l.spawnEggUse(sess, held, x, y, z, face)
		return
	}

	if l.handleFarmingActivation(sess, itemID, itemMeta, x, y, z, face) {
		return
	}

	if itemID == block.ItemBucket {
		l.handleBucketUse(sess, x, y, z, face, itemID, itemMeta)
		return
	}

	placedID, ok := farming.PlantBlockForItem(itemID)
	if !ok {
		placedID, ok = block.ItemBlockID(itemID, face)
	}
	if !ok || placedID <= 0 {
		return
	}
	placedMeta := itemMeta

	px, py, pz := placementTarget(x, y, z, face, clicked)

	if py <= 0 || py >= world.Height {
		return
	}

	consumed := false

	rollback := func() {
		sync := [][]byte{packet.UpdateBlock(px, py, pz,
			w.GetBlock(px, py, pz), w.GetMeta(px, py, pz))}

		if px == x && py == y && pz == z {
			dx, dy, dz := faceOffset(face)
			ax, ay, az := x+dx, y+dy, z+dz
			if ay >= 0 && ay < world.Height {
				sync = append(sync, packet.UpdateBlock(ax, ay, az,
					w.GetBlock(ax, ay, az), w.GetMeta(ax, ay, az)))
			}
		}
		l.sendPackets(sess, sync...)

		if consumed {
			l.addItemToInventory(sess, item.Stack{ID: itemID, Damage: itemMeta, Count: 1})
			l.sendInventoryContent(sess)
		}
	}

	if !withinReach(sess, x, y, z) {
		logger.Debug("%s tried to place a block out of reach: %d %d %d", sess.Name(), px, py, pz)
		rollback()

		return
	}

	if inSpawnProtection(sess, px, pz) {
		rollback()
		l.sendMessage(sess, lang.T("world.spawn_protected"))
		return
	}

	if !block.Replaceable(w.GetBlock(px, py, pz)) {
		rollback()
		return
	}

	if l.blockBlockedByPlayerInWorld(w, px, py, pz) {
		rollback()
		return
	}

	if farming.IsCrop(placedID) || placedID == farming.Sapling || placedID == farming.Cactus || placedID == farming.SugarCane {
		engine := farming.NewEngine(w, nil)
		if (face != 1 && placedID != farming.Cactus && placedID != farming.SugarCane) || !engine.CanPlace(placedID, px, py, pz) {
			rollback()
			return
		}
	}
	if block.IsAttachment(placedID) || placedID == block.WoodenTrapdoor || placedID == block.IronTrapdoor {
		supportID := clicked
		if px == x && py == y && pz == z {
			dx, dy, dz := faceOffset(face)
			supportID = w.GetBlock(x-dx, y-dy, z-dz)
		}
		if !block.SolidSupport(supportID) {
			rollback()
			return
		}
	}
	if block.IsPressurePlate(placedID) && face != 1 {
		rollback()
		return
	}
	if placedID == IDBedBlock {
		if face != 1 || !block.SolidSupport(w.GetBlock(px, py-1, pz)) {
			rollback()
			return
		}
	}
	if l.apiRuntime != nil {
		ev := &ccapi.BlockPlaceEvent{
			Player: apiPlayer{listener: l, sess: sess},
			Block:  ccapi.BlockSnapshot{X: px, Y: py, Z: pz, ID: placedID, Meta: placedMeta},
		}
		l.apiRuntime.Events.EmitBlockPlace(ev)
		if ev.Cancelled() {
			rollback()
			return
		}
	}

	if block.IsDoor(placedID) {
		if face != 1 || py+1 >= world.Height || !block.Replaceable(w.GetBlock(px, py+1, pz)) || !block.SolidSupport(w.GetBlock(px, py-1, pz)) || l.blockBlockedByPlayerInWorld(w, px, py+1, pz) {
			rollback()
			return
		}
	}

	if sess.GameMode() != 1 {

		if !l.consumeHeldItem(sess, itemID, itemMeta, 1) {
			rollback()
			return
		}

		consumed = true
	}

	yaw, pitch := sess.Rotation()

	var metaOK bool
	placedMeta, metaOK = block.PlacementMeta(placedID, placedMeta, face, hitY, yaw)
	if !metaOK {
		rollback()
		return
	}
	if placedID == world.BlockDispenser || placedID == world.BlockDropper {
		placedMeta = block.DispenserFacing(yaw, pitch)
	}

	if farming.IsCrop(placedID) || placedID == farming.Cactus || placedID == farming.SugarCane {
		placedMeta = 0
	}
	if placedID == farming.Sapling {
		placedMeta &= 7
		if placedMeta > 5 {
			rollback()
			return
		}
	}

	if isChestID(placedID) {
		var canPlace bool

		world.PinNearbyChestPairs(px, py, pz)
		placedMeta, canPlace = world.ChestPlacementMetaFor(px, py, pz, placedMeta, placedID)
		if !canPlace {
			rollback()
			return
		}
	}

	if l.apiRuntime != nil {
		ev := &ccapi.BlockPlaceEvent{
			Player: apiPlayer{listener: l, sess: sess},
			Block:  ccapi.BlockSnapshot{X: px, Y: py, Z: pz, ID: placedID, Meta: placedMeta},
		}
		l.apiRuntime.Events.EmitBlockPlace(ev)
		if ev.Cancelled() {
			rollback()
			return
		}
	}

	if block.IsDoor(placedID) {
		if !l.placeDoor(sess, px, py, pz, placedID) {
			rollback()
			l.sendPackets(sess, packet.UpdateBlock(px, py+1, pz, w.GetBlock(px, py+1, pz), w.GetMeta(px, py+1, pz)))
			return
		}
		logger.Debug("%s placed door %d at %d %d %d", sess.Name(), placedID, px, py, pz)
		return
	}

	if placedID == IDBedBlock {
		if !l.placeBed(sess, px, py, pz, placedMeta) {

			rollback()

			_, hx, hz := bedSecondHalf(sess, px, pz)

			l.sendPackets(sess, packet.UpdateBlock(
				hx, py, hz,
				w.GetBlock(hx, py, hz),
				w.GetMeta(hx, py, hz),
			))

			return
		}

		logger.Debug("%s placed bed at %d %d %d", sess.Name(), px, py, pz)

		return
	}

	l.applyBlock(sess, px, py, pz, placedID, placedMeta)
	if isChestID(placedID) {
		world.ChestAt(px, py, pz)
		world.PinChestPair(px, py, pz)
	}

	if placedID == block.SignPost || placedID == block.WallSign {
		world.SetSignText(px, py, pz, world.SignText{})
		l.authorizeSignEdit(sess, px, py, pz)
		l.broadcastInWorld(w, packet.BlockEntityData(px, py, pz, world.SignTileNBT(px, py, pz)))
	}

	if isChestID(placedID) {
		l.syncChestTiles(px, py, pz)
	}
	if world.ContainerSlots(placedID) > 0 || placedID == world.BlockEnderChest {
		world.ContainerEnsure(px, py, pz, placedID)
		l.broadcastInWorld(w, packet.BlockEntityData(px, py, pz, world.ContainerTileNBT(px, py, pz, placedID)))
	}
	if placedID == world.BlockMobSpawner {
		w.SetSpawnerState(px, py, pz, world.DefaultSpawnerState(0))
		l.broadcastInWorld(w, packet.BlockEntityData(px, py, pz, w.SpawnerTileNBT(px, py, pz)))
	}

	if w == world.Default {
		l.settleGravity(px, py, pz)
	}

	l.broadcastWorldSound(w,
		packet.SoundPlace,
		float32(px)+0.5, float32(py)+0.5, float32(pz)+0.5,
		placedID,
	)

	logger.Debug("%s placed %d at %d %d %d", sess.Name(), placedID, px, py, pz)
}

func readSlot(buf *protocol.Reader) item.Stack {
	id := buf.SignedVarInt()
	if buf.Err() != nil {
		return item.Stack{}
	}
	if id <= 0 {
		return item.Stack{}
	}

	aux := buf.SignedVarInt()
	if buf.Err() != nil {
		return item.Stack{}
	}

	damage := (aux >> 8) & 0x7fff
	count := aux & 0xff

	if damage == 0x7fff {
		damage = -1
	}

	nbtLen := buf.LShort()
	var rawTag string
	if nbtLen > 0 {
		rawTag = string(buf.Bytes(int(nbtLen)))
	}
	if buf.Err() != nil {
		return item.Stack{}
	}

	if buf.Remaining() > 0 {
		canPlaceOn := buf.SignedVarInt()
		if canPlaceOn < 0 || canPlaceOn > 256 {
			buf.Reject(fmt.Errorf("invalid canPlaceOn count %d", canPlaceOn))
			return item.Stack{}
		}
		for i := int32(0); i < canPlaceOn; i++ {
			_ = buf.StringLimit(4096)
		}
	}

	if buf.Remaining() > 0 {
		canDestroy := buf.SignedVarInt()
		if canDestroy < 0 || canDestroy > 256 {
			buf.Reject(fmt.Errorf("invalid canDestroy count %d", canDestroy))
			return item.Stack{}
		}
		for i := int32(0); i < canDestroy; i++ {
			_ = buf.StringLimit(4096)
		}
	}
	if buf.Err() != nil {
		return item.Stack{}
	}

	return item.Stack{ID: id, Damage: damage, Count: count, Tag: rawTag}
}

func (l *Engine) broadcastLevelEvent(eventID int32, x, y, z float32, data int32) {
	l.broadcastInWorldNear(world.Default, x, z, 128, packet.LevelEvent(eventID, x, y, z, data))
}
