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
	"ControCarro/item"
	"ControCarro/logger"
	"ControCarro/packet"
	"ControCarro/world"
	"os"
)

func (s *Session) OpenExtra() (int32, int32, int32, int32, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.extraX, s.extraY, s.extraZ, s.extraID, s.extraOpen
}

func (s *Session) setOpenExtra(x, y, z, id int32) byte {
	s.mu.Lock()
	defer s.mu.Unlock()
	window := s.nextContainerWindowIDLocked()
	s.chestOpen = false
	s.furnaceOpen = false
	s.extraX, s.extraY, s.extraZ, s.extraID = x, y, z, id
	s.extraOpen = true
	s.containerEpoch++
	return window
}
func (s *Session) clearOpenExtra() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.extraOpen = false
	if !s.chestOpen && !s.furnaceOpen {
		s.containerWindowID = 0
	}
	s.containerEpoch++
}

func (s *Session) EnderSnapshot() []item.Stack {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]item.Stack, len(s.enderChest))
	copy(out, s.enderChest[:])
	return out
}
func (s *Session) EnderSlot(slot int32) item.Stack {
	if slot < 0 || slot >= 27 {
		return item.Stack{}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.enderChest[slot]
}
func (s *Session) setEnderSlot(slot int32, stack item.Stack) {
	if slot < 0 || slot >= 27 {
		return
	}
	s.mu.Lock()
	s.enderChest[slot] = stack
	s.mu.Unlock()
}

func extraWindowType(blockID int32) byte {
	switch blockID {
	case world.BlockHopper:
		return packet.ContainerTypeHopper
	case world.BlockDispenser:
		return packet.ContainerTypeDispenser
	case world.BlockDropper:

		if os.Getenv("CC_DROPPER_GUI") == "dispenser" {
			return packet.ContainerTypeDispenser
		}
		return packet.ContainerTypeDropper
	case world.BlockBrewingStand:
		return packet.ContainerTypeBrewingStand
	case world.BlockAnvil:
		return packet.ContainerTypeAnvil
	case blockEnchantingTable:
		return packet.ContainerTypeEnchantment
	default:
		return packet.ContainerTypeChest
	}
}

func (l *Engine) openExtra(sess *Session, x, y, z, id int32) {
	if ox, oy, oz, oid, ok := sess.OpenExtra(); ok && ox == x && oy == y && oz == z && oid == id {
		return
	}
	if id == world.BlockEnderChest && block.FullCubeCollision(world.Default.GetBlock(x, y+1, z), world.Default.GetMeta(x, y+1, z)) {
		return
	}
	l.closeOldContainerForChest(sess)
	window := sess.setOpenExtra(x, y, z, id)
	if world.ContainerSlots(id) > 0 {
		world.ContainerEnsure(x, y, z, id)
	}

	opening := make([][]byte, 0, 3)
	opening = append(opening,
		packet.ContainerOpen(window, extraWindowType(id), x, y, z),
		packet.ContainerContent(window, sess.EntityID, l.extraContents(sess, x, y, z, id)))
	l.sendPackets(sess, opening...)
	if id == world.BlockBrewingStand {
		l.sendBrewingProgress(sess, x, y, z)
	}
	if id == world.BlockEnderChest && l.enderViewers(x, y, z, nil) == 1 {
		l.broadcast(enderChestLidPacket(x, y, z, true), enderChestSoundPacket(x, y, z, true))
	}
	logger.Debug("%s opened container block=%d at %d %d %d", sess.Name(), id, x, y, z)
}

func (l *Engine) extraContents(sess *Session, x, y, z, id int32) []item.Stack {
	switch id {
	case world.BlockEnderChest:
		return sess.EnderSnapshot()
	case world.BlockAnvil:
		return sess.anvilSnapshot()
	case blockEnchantingTable:
		return sess.enchantSnapshot()
	default:
		return world.ContainerContents(x, y, z, id)
	}
}
func (s *Session) anvilSnapshot() []item.Stack {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]item.Stack(nil), s.anvilItems[:]...)
}
func (s *Session) anvilSlot(slot int32) item.Stack {
	if slot < 0 || slot >= 3 {
		return item.Stack{}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.anvilItems[slot]
}
func (s *Session) setAnvilSlot(slot int32, stack item.Stack) {
	if slot < 0 || slot >= 2 {
		return
	}
	s.mu.Lock()
	s.anvilItems[slot] = stack
	s.mu.Unlock()
}

func (l *Engine) sendExtraContents(sess *Session, x, y, z, id int32) {
	window, ok := sess.ContainerWindowID()
	if !ok || sess.Conn == nil {
		return
	}
	l.sendPackets(sess, packet.ContainerContent(window, sess.EntityID, l.extraContents(sess, x, y, z, id)))
}
func (l *Engine) sendBrewingProgress(sess *Session, x, y, z int32) {
	window, ok := sess.ContainerWindowID()
	if !ok || sess.Conn == nil {
		return
	}
	state, ok := world.ContainerSnapshot(x, y, z)
	if !ok {
		return
	}
	l.sendPackets(sess, packet.ContainerSetData(window, 0, state.BrewTime))
}
func (l *Engine) handleExtraSlot(sess *Session, slot int32, stack item.Stack) {
	x, y, z, id, ok := sess.OpenExtra()
	if !ok {
		return
	}
	if world.Default.GetBlock(x, y, z) != id {
		l.sendExtraContents(sess, x, y, z, id)
		return
	}
	if slot < 0 || int(slot) >= len(l.extraContents(sess, x, y, z, id)) || !validClientInventoryStack(stack) {
		l.sendExtraContents(sess, x, y, z, id)
		return
	}
	if id == world.BlockAnvil && slot == 2 {

		return
	}

	if id == world.BlockBrewingStand && !stack.Empty() {
		if slot == 0 && !world.IsBrewingIngredient(stack.ID) {
			l.sendExtraContents(sess, x, y, z, id)
			return
		}
		if slot != 0 && stack.ID != 373 && stack.ID != 438 {
			l.sendExtraContents(sess, x, y, z, id)
			return
		}
	}
	if l.applySlotChange(sess, changeTarget{extra: true, x: x, y: y, z: z, blockID: id, slot: slot}, stack) == transactionRejected {
		l.sendExtraContents(sess, x, y, z, id)
		l.sendInventoryContent(sess)
	}
}

func (l *Engine) notifyExtraViewers(x, y, z int32) {
	if l.sessions == nil {
		return
	}
	for _, sess := range l.sessions.all() {
		if sess.isClosed() || sess.Conn == nil {
			continue
		}
		ox, oy, oz, id, ok := sess.OpenExtra()
		if ok && x == ox && y == oy && z == oz {
			l.sendExtraContents(sess, x, y, z, id)
			if id == world.BlockBrewingStand {
				l.sendBrewingProgress(sess, x, y, z)
			}
		}
	}
}

func (l *Engine) spillExtra(x, y, z int32) {
	if l.sessions != nil {
		for _, sess := range l.sessions.all() {
			ax, ay, az, _, open := sess.OpenExtra()
			if open && ax == x && ay == y && az == z {
				window, _ := sess.ContainerWindowID()
				l.returnAnvilInputs(sess)
				l.returnEnchantInputs(sess)
				sess.clearOpenExtra()
				l.returnFloating(sess)
				if window != 0 {
					l.sendPackets(sess, packet.ContainerClose(window))
				}
			}
		}
	}
	l.containerTxMu.Lock()
	contents := world.TakeContainer(x, y, z)
	l.containerTxMu.Unlock()
	for _, stack := range contents {
		l.spawnDroppedItem(stack, float32(x)+.5, float32(y)+.8, float32(z)+.5, 0, .15, 0, PickupDelayBlock)
	}
}

func (l *Engine) enderViewers(x, y, z int32, except *Session) int {
	if l.sessions == nil {
		return 0
	}
	count := 0
	for _, s := range l.sessions.all() {
		if s == nil || s == except {
			continue
		}
		ax, ay, az, id, ok := s.OpenExtra()
		if ok && id == world.BlockEnderChest && ax == x && ay == y && az == z {
			count++
		}
	}
	return count
}

func enderChestLidPacket(x, y, z int32, open bool) []byte {
	if open {
		return packet.BlockEvent(x, y, z, 1, 1)
	}
	return packet.BlockEvent(x, y, z, 1, 0)
}

func enderChestSoundPacket(x, y, z int32, open bool) []byte {
	sound := byte(packet.SoundChestClosed)
	if open {
		sound = packet.SoundChestOpen
	}
	return packet.LevelSoundEvent(sound, float32(x)+0.5, float32(y)+0.5, float32(z)+0.5, -1, 1)
}

func playerOverlapsDispenseTarget(s *Session, x, y, z int32) bool {
	px, py, pz := s.Position()
	const radius float32 = 0.3
	const height float32 = 1.8
	return px+radius > float32(x) && px-radius < float32(x+1) &&
		pz+radius > float32(z) && pz-radius < float32(z+1) &&
		py+height > float32(y) && py < float32(y+1)
}

func (l *Engine) tryEquipDispensedArmor(st item.Stack, x, y, z int32) bool {
	if _, ok := item.ArmorInfoOf(st.ID); !ok || st.Empty() || l.sessions == nil {
		return false
	}
	for _, s := range l.sessions.all() {
		if s == nil || s.isClosed() || s.IsDead() || s.State() != StateSpawned || s.GameMode() == 3 ||
			!playerOverlapsDispenseTarget(s, x, y, z) {
			continue
		}
		if s.inventoryStore().EquipIfEmpty(st) {
			l.sendArmorContent(s)
			return true
		}
	}
	return false
}
