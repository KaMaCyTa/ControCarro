//   _____            _             _____
//  / ____|          | |           / ____|
// | |     ___  _ __ | |_ _ __ ___| |     __ _ _ __ _ __ ___
// | |    / _ \| '_ \| __| '__/ _ \ |    / _` | '__| '__/ _ \
// | |___| (_) | | | | |_| | | (_) | |___| (_| | |  | | | (_) |
//  \_____\___/|_| |_|\__|_|  \___/ \_____\__,_|_|  |_|  \___/
// author: vk.com/kamacyta

package server

import (
	"ControCarro/item"
	"ControCarro/packet"
)

func (l *Engine) sendInventoryContent(sess *Session) {
	sess.reconcileHotbarLinks()
	inv := sess.InventorySnapshot()
	l.sendPackets(sess, packet.ContainerSetContent(sess.EntityID, inv, sess.HotbarMapping()))
	l.sendArmorContent(sess)
}

func (l *Engine) sendInventorySlot(sess *Session, slot int32, stack item.Stack) {
	l.sendPackets(sess, packet.ContainerSetSlot(slot, stack))
}

func (l *Engine) addItemToInventory(sess *Session, stack item.Stack) int32 {
	remaining := sess.inventoryStore().Add(stack)
	sess.reconcileHotbarLinks()
	l.sendPackets(sess, packet.ContainerSetContent(sess.EntityID, sess.InventorySnapshot(), sess.HotbarMapping()))
	return remaining
}

func (l *Engine) consumeItemFromInventory(sess *Session, itemID int32, damage int32, count int32) bool {
	if !sess.inventoryStore().Consume(itemID, damage, count) {
		return false
	}
	sess.reconcileHotbarLinks()
	l.sendPackets(sess, packet.ContainerSetContent(sess.EntityID, sess.InventorySnapshot(), sess.HotbarMapping()))
	return true
}

func (l *Engine) consumeHeldItem(sess *Session, itemID, damage, count int32) bool {
	slot := sess.HeldSlot()
	if !sess.inventoryStore().ConsumeSlot(slot, itemID, damage, count) {
		l.sendInventoryContent(sess)
		return false
	}
	l.sendInventoryContent(sess)
	return true
}

func (l *Engine) sendArmorContent(sess *Session) {
	armor := sess.inventoryStore().ArmorSnapshot()
	l.sendPackets(sess, packet.ContainerArmorContent(sess.EntityID, armor))
	l.broadcastExcept(sess, packet.MobArmorEquipment(sess.EntityID, armor))
}

func (l *Engine) broadcastArmor(sess *Session) {
	armor := sess.inventoryStore().ArmorSnapshot()
	l.broadcast(packet.MobArmorEquipment(sess.EntityID, armor))
}

func (l *Engine) heldEquipmentPacket(sess *Session) []byte {
	selected := sess.SelectedHotbar()
	if selected < 0 || selected > 8 {
		selected = 0
	}
	raw := sess.HeldSlot() + 9
	if raw < 9 || raw > 44 {
		raw = 255
	}
	return packet.MobEquipment(sess.EntityID, sess.HeldItem(), byte(raw), byte(selected))
}

func (s *Session) OffhandItem() item.Stack {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.offhand
}

func (s *Session) setOffhandItem(stack item.Stack) {
	if stack.ID <= 0 || stack.Count <= 0 {
		stack = item.Stack{}
	}
	s.mu.Lock()
	s.offhand = stack
	s.mu.Unlock()
}

func (l *Engine) sendOffhandContent(sess *Session) {
	stack := sess.OffhandItem()
	selected := sess.HeldSlot()
	if selected < 0 || selected > 255 {
		selected = 0
	}
	l.sendPackets(sess, packet.ContainerSetContentWindow(sess.EntityID, 119, []item.Stack{stack}))
	l.broadcastExcept(sess, packet.MobEquipmentWindow(sess.EntityID, stack, 0, byte(selected), 119))
}

func (l *Engine) offhandEquipmentPacket(sess *Session) []byte {
	selected := sess.HeldSlot()
	if selected < 0 || selected > 255 {
		selected = 0
	}
	return packet.MobEquipmentWindow(sess.EntityID, sess.OffhandItem(), 0, byte(selected), 119)
}
