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
	"time"

	ccapi "ControCarro/api"
	"ControCarro/item"
	"ControCarro/logger"
	"ControCarro/packet"
	"ControCarro/protocol"
)

func validClientInventoryStack(stack item.Stack) bool {
	if stack.Empty() {
		return true
	}
	if stack.Damage < 0 || stack.Count <= 0 || len(stack.Tag) > 8192 {
		return false
	}
	return stack.Count <= item.MaxStackForDamage(stack.ID, stack.Damage)
}

func (l *Engine) handleMobEquipment(sess *Session, packetData []byte) {
	if sess.IsDead() {
		return
	}
	if len(packetData) < 2 {
		return
	}

	stream := protocol.NewReader(packetData[1:])

	_ = stream.SignedVarInt()
	packetItem := readSlot(stream)
	rawSlot := stream.Byte()
	selected := stream.Byte()
	windowID := stream.Byte()
	if stream.Err() != nil {
		return
	}

	if windowID == 119 {

		if !validClientInventoryStack(packetItem) {
			l.sendOffhandContent(sess)
			return
		}
		if !sameStack(sess.OffhandItem(), packetItem) {
			if l.applySlotChange(sess, changeTarget{offhand: true, slot: 0}, packetItem) == transactionRejected {
				l.sendOffhandContent(sess)
			}
		}
		return
	}

	sess.selectHotbar(int32(selected), rawSlot)

	serverHeld := sess.HeldItem()
	if !packetItem.Empty() && (serverHeld.ID != packetItem.ID || serverHeld.Damage != packetItem.Damage) {
		logger.Debug("%s hotbar mapping item mismatch: client %d:%d server %d:%d slot=%d", sess.Name(), packetItem.ID, packetItem.Damage, serverHeld.ID, serverHeld.Damage, sess.HeldSlot())
	}

	l.broadcastExcept(sess, packet.MobEquipment(sess.EntityID, serverHeld, rawSlot, selected))
}

func (l *Engine) handleContainerSetSlot(sess *Session, packetData []byte) {
	if sess.IsDead() {

		l.sendInventoryContent(sess)
		return
	}
	sess.suppressSwingSound(450 * time.Millisecond)
	if len(packetData) < 2 {
		return
	}

	stream := protocol.NewReader(packetData[1:])

	windowID := stream.Byte()
	if stream.Err() != nil {
		return
	}

	if windowID == 119 {
		if sess.hasVirtualChest() && !sess.virtualChestAllowTake() {
			l.sendOffhandContent(sess)
			return
		}
		slot := stream.SignedVarInt()
		_ = stream.SignedVarInt()
		stack := readSlot(stream)
		if stream.Err() != nil {
			return
		}
		if slot != 0 {
			l.sendOffhandContent(sess)
			return
		}
		if !validClientInventoryStack(stack) {
			l.sendOffhandContent(sess)
			return
		}
		state := l.applySlotChange(sess, changeTarget{offhand: true, slot: 0}, stack)
		if state == transactionRejected {
			l.sendOffhandContent(sess)
		}
		return
	}

	if windowID == 0x78 {
		if sess.hasVirtualChest() && !sess.virtualChestAllowTake() {
			l.sendArmorContent(sess)
			return
		}
		slot := stream.SignedVarInt()
		_ = stream.SignedVarInt()
		stack := readSlot(stream)
		if stream.Err() != nil {
			return
		}
		if slot < 0 || slot >= 4 {
			return
		}
		if !stack.Empty() && stack.Damage == -1 && stack.Count == 1 && item.ArmorDurability(stack.ID) > 0 {
			stack.Damage = 0
		}
		if !validClientInventoryStack(stack) {
			l.sendArmorContent(sess)
			return
		}
		if !stack.Empty() {
			info, ok := item.ArmorInfoOf(stack.ID)
			if !ok || info.Slot != slot {
				l.sendArmorContent(sess)
				return
			}
			stack.Count = 1
		}
		state := l.applySlotChange(sess, changeTarget{armor: true, slot: slot}, stack)
		if state == transactionRejected {
			l.sendArmorContent(sess)
		}
		return
	}

	currentWindowID, hasContainer := sess.ContainerWindowID()
	if hasContainer && windowID == currentWindowID {
		if l.handleVirtualChestSlot(sess, windowID, stream) {
			return
		}
		if _, _, _, _, ok := sess.OpenExtra(); ok {
			slot := stream.SignedVarInt()
			_ = stream.SignedVarInt()
			stack := readSlot(stream)
			if stream.Err() != nil {
				return
			}
			l.handleExtraSlot(sess, slot, stack)
			return
		}
		if _, _, _, ok := sess.OpenFurnace(); ok {
			slot := stream.SignedVarInt()
			_ = stream.SignedVarInt()
			stack := readSlot(stream)
			if stream.Err() != nil {
				return
			}

			l.handleFurnaceSlot(sess, slot, stack)

			return
		}
		if _, _, _, ok := sess.OpenChest(); ok {
			l.handleChestSlot(sess, stream)
			return
		}
	}
	if windowID != 0 {
		return
	}
	if sess.hasVirtualChest() && !sess.virtualChestAllowTake() {
		l.sendInventoryContent(sess)
		return
	}

	slot := stream.SignedVarInt()
	_ = stream.SignedVarInt()

	stack := readSlot(stream)
	if stream.Err() != nil {
		return
	}

	if slot < 0 || int(slot) >= sess.inventoryStore().Len() {
		return
	}

	if !stack.Empty() && stack.Damage == -1 && stack.Count == 1 &&
		(item.ArmorDurability(stack.ID) > 0 || item.MaxDurability(stack.ID) > 0) {
		stack.Damage = 0
	}
	if !validClientInventoryStack(stack) {
		l.sendInventoryContent(sess)
		return
	}

	if l.applySlotChange(sess, changeTarget{slot: slot}, stack) == transactionRejected {
		l.sendInventoryContent(sess)
	}
}

func (l *Engine) handleDropItem(sess *Session, packetData []byte) {
	if len(packetData) < 2 {
		return
	}

	if sess.IsDead() {
		return
	}
	sess.suppressSwingSound(500 * time.Millisecond)
	if sess.hasVirtualChest() && !sess.virtualChestAllowTake() {
		l.sendInventoryContentSafe(sess)
		return
	}

	stream := protocol.NewReader(packetData[1:])

	_ = stream.Byte()

	stack := readSlot(stream)
	if stream.Err() != nil {
		return
	}

	if stack.Empty() {
		return
	}

	if !validClientInventoryStack(stack) {
		l.sendInventoryContentSafe(sess)
		return
	}
	if l.apiRuntime != nil {
		ev := &ccapi.PlayerDropItemEvent{
			Player: apiPlayer{listener: l, sess: sess},
			Item:   ccapi.ItemSnapshot{ID: stack.ID, Damage: stack.Damage, Count: stack.Count},
		}
		l.apiRuntime.Events.EmitPlayerDropItem(ev)
		if ev.Cancelled() {
			l.sendInventoryContentSafe(sess)
			return
		}
	}

	state := l.queueDropTransaction(sess, stack)
	if state == transactionRejected {
		logger.Debug("%s tried to drop %dx%d without a valid inventory source", sess.Name(), stack.Count, stack.ID)
	}
}

func (l *Engine) throwItem(sess *Session, stack item.Stack, x, y, z float32) {
	yaw, pitch := sess.Rotation()
	yawRad := float64(yaw) * math.Pi / 180
	pitchRad := float64(pitch) * math.Pi / 180
	xz := math.Cos(pitchRad)

	velX := float32(-xz * math.Sin(yawRad) * 0.4)
	velY := float32(-math.Sin(pitchRad) * 0.4)
	velZ := float32(xz * math.Cos(yawRad) * 0.4)

	l.spawnDroppedItemInWorld(sess.WorldName(), stack, x, y+1.3, z, velX, velY, velZ, PickupDelayThrown)

	logger.Debug("%s dropped id=%d count=%d", sess.Name(), stack.ID, stack.Count)
}
