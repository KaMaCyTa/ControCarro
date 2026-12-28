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

	"ControCarro/combat"
	"ControCarro/item"
	"ControCarro/packet"
	"ControCarro/playerdata"
)

const (
	TotemItemID          int32 = 450
	effectRegeneration   int32 = 10
	effectFireResistance int32 = 12
	effectAbsorption     int32 = 22
)

func (s *Session) consumeEquippedTotem() (offhand bool, ok bool) {
	if stack := s.OffhandItem(); stack.ID == TotemItemID && stack.Count > 0 {
		stack.Count--
		s.setOffhandItem(stack)
		return true, true
	}
	slot := s.HeldSlot()
	stack := s.inventoryStore().Slot(slot)
	if stack.ID != TotemItemID || stack.Count <= 0 {
		return false, false
	}
	if !s.inventoryStore().ConsumeSlot(slot, TotemItemID, stack.Damage, 1) {
		return false, false
	}
	return false, true
}

func eligibleTotemRescue(cause combat.Cause, health, damage float32) bool {
	return cause != combat.CauseVoid && cause != combat.CauseSuicide && damage > 0 && health <= damage
}

func (l *Engine) tryTotemRescue(s *Session, cause combat.Cause, amount float32) bool {
	if !eligibleTotemRescue(cause, s.Health(), amount) {
		return false
	}
	offhand, ok := s.consumeEquippedTotem()
	if !ok {
		return false
	}

	for _, e := range s.ActiveEffects() {
		s.removeEffect(e.ID)
		l.sendPackets(s, packet.MobEffect(s.EntityID, effectRemove, e.ID, 0, 0, false))
	}
	s.restoreTotemLife()
	effects := []playerdata.Effect{
		{ID: effectRegeneration, Amplifier: 1, Duration: 20 * 45, ShowParticles: true},
		{ID: effectFireResistance, Amplifier: 0, Duration: 20 * 40, ShowParticles: true},
		{ID: effectAbsorption, Amplifier: 1, Duration: 20 * 5, ShowParticles: true},
	}
	for _, e := range effects {
		s.setEffect(e)
		l.sendPackets(s, packet.MobEffect(s.EntityID, effectAdd, e.ID, e.Amplifier, e.Duration, e.ShowParticles))
	}
	l.sendPackets(s, packet.HealthUpdate(s.EntityID, 1))

	w := l.worldOf(s)
	x, y, z := s.Position()
	pkts := make([][]byte, 0, 26)
	pkts = append(pkts,
		packet.EntityEvent(s.EntityID, packet.EntityEventConsumeTotem, 0),
		packet.LevelEvent(packet.LevelEventSoundTotem, x, y+1, z, 0),
	)
	for i := 0; i < 24; i++ {
		angle := float64(i) * (2 * math.Pi / 12)
		radius := float32(0.35 + 0.35*float64(i%3)/2.0)
		dy := float32(0.4 + 1.1*float64(i)/23.0)
		px := x + radius*float32(math.Cos(angle))
		pz := z + radius*float32(math.Sin(angle))
		pkts = append(pkts, packet.LevelEvent(packet.LevelEventParticleTotem, px, y+dy, pz, 0))
	}
	l.broadcastInWorldNear(w, x, z, 48, pkts...)
	if offhand {
		l.sendOffhandContent(s)
		l.broadcastWorldExcept(s.WorldName(), s, l.offhandEquipmentPacket(s))
	} else {
		l.sendInventoryContent(s)
		l.broadcastWorldExcept(s.WorldName(), s, l.heldEquipmentPacket(s))
	}
	return true
}

var _ = item.Stack{ID: TotemItemID}

func (s *Session) fireResistant() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	e, ok := s.effects[effectFireResistance]
	return ok && e.Duration > 0
}
