//   _____            _             _____
//  / ____|          | |           / ____|
// | |     ___  _ __ | |_ _ __ ___| |     __ _ _ __ _ __ ___
// | |    / _ \| '_ \| __| '__/ _ \ |    / _` | '__| '__/ _ \
// | |___| (_) | | | | |_| | | (_) | |___| (_| | |  | | | (_) |
//  \_____\___/|_| |_|\__|_|  \___/ \_____\__,_|_|  |_|  \___/
// author: vk.com/kamacyta

package server

import (
	"math/rand"
	"time"

	ccapi "ControCarro/api"
	"ControCarro/combat"
	"ControCarro/config"
	"ControCarro/item"
	"ControCarro/logger"
	"ControCarro/packet"
	"ControCarro/protocol"
)

const (
	MaxFood = 20.0

	sprintFoodThreshold = 6.0
	starveFoodThreshold = 0.0

	exhaustionWalk       = 0.01
	exhaustionSprint     = 0.1
	exhaustionJump       = 0.2
	exhaustionSprintJump = 0.8
	exhaustionMining     = 0.025
	exhaustionAttack     = 0.3
	exhaustionRegen      = 3.0

	exhaustionThreshold = 4.0

	starveDamageInterval = 20
	starveDamage         = 1
)

func (l *Engine) applyExhaustion(sess *Session, amount float32) {
	food, saturation, changed := sess.addExhaustion(amount)

	if changed {
		if food <= sprintFoodThreshold {
			sess.setSprinting(false)
		}
		l.sendPackets(sess, packet.UpdateHunger(sess.EntityID, food, saturation))
	}
}

func (l *Engine) tickHunger(_ int64) {
	for _, sess := range l.sessions.all() {
		if sess.isClosed() || sess.State() != StateSpawned || sess.IsDead() {
			continue
		}
		if gm := sess.GameMode(); gm == 1 || gm == 3 {
			continue
		}
		food, saturation, hungerChanged, heal, starve := sess.advanceFoodTick(config.Properties.Difficulty)
		if hungerChanged {
			l.sendPackets(sess, packet.UpdateHunger(sess.EntityID, food, saturation))
		}
		if heal && l.gameRuleBool("naturalRegeneration") {
			health, changed := sess.heal(1)
			if changed {
				l.sendPackets(sess, packet.HealthUpdate(sess.EntityID, health))
			}
		}
		if starve {
			l.applyDamageEvent(sess, combat.Damage{Cause: combat.CauseStarvation, Amount: starveDamage}, "умер от голода")
		}
	}
}

func (s *Session) advanceFoodTick(difficulty int) (food, saturation float32, changed, heal, starve bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.foodTickTimer++
	if s.foodTickTimer >= 80 {
		s.foodTickTimer = 0
	}
	if difficulty == 0 && s.foodTickTimer%10 == 0 {
		if s.food < MaxFood {
			s.food++
			if s.food > MaxFood {
				s.food = MaxFood
			}
			changed = true
		}
		if s.foodTickTimer%20 == 0 && s.health < packet.MaxHealth {
			heal = true
		}
	}
	if s.foodTickTimer == 0 {
		if s.food >= 18 {
			if s.health < packet.MaxHealth {
				heal = true
				s.exhaustion += exhaustionRegen
				for s.exhaustion >= exhaustionThreshold {
					s.exhaustion -= exhaustionThreshold
					if s.saturation > 0 {
						s.saturation--
						if s.saturation < 0 {
							s.saturation = 0
						}
					} else if s.food > 0 {
						s.food--
					}
					changed = true
				}
			}
		} else if s.food <= 0 {
			starve = (difficulty == 1 && s.health > 10) || (difficulty == 2 && s.health > 1) || difficulty >= 3
		}
	}
	if s.food <= sprintFoodThreshold {
		s.sprinting = false
	}
	return s.food, s.saturation, changed, heal, starve
}

const EntityEventUseItem = 9

func (l *Engine) handleEntityEvent(sess *Session, packetData []byte) {
	if len(packetData) < 2 {
		return
	}

	stream := protocol.NewReader(packetData[1:])

	_ = stream.SignedVarInt()
	event := stream.Byte()
	if stream.Err() != nil {
		return
	}

	data := int32(0)
	if stream.Remaining() > 0 {
		data = stream.SignedVarInt()
		if stream.Err() != nil {
			return
		}
	}

	switch event {
	case packet.EntityEventEating:
		sess.suppressSwingSound(450 * time.Millisecond)
		if data == 0 {
			return
		}
		held := sess.HeldItem()
		if isDrinkableItem(held.ID, held.Damage) {
			x, y, z := sess.Position()
			l.broadcastInWorldNear(l.worldOf(sess), x, z, 32,
				packet.EntityEvent(sess.EntityID, packet.EntityEventEating, data),
				packet.PlaySound("random.drink", x, y+packet.EyeHeight, z, 0.5, 0.9+rand.Float32()*0.1),
			)
			return
		}
		l.broadcastInWorld(l.worldOf(sess), packet.EntityEvent(sess.EntityID, packet.EntityEventEating, data))
		return

	case EntityEventUseItem:
		sess.suppressSwingSound(450 * time.Millisecond)
		l.tryEat(sess)
		logger.Debug("%s finished eating animation", sess.Name())
	}
}

func (l *Engine) tryEat(sess *Session) {
	if sess.IsDead() {
		return
	}

	held := sess.HeldItem()

	if l.tryDrinkItem(sess, held) {
		return
	}

	value, ok := item.FoodValueOf(held.ID, held.Damage)
	if !ok {
		return
	}

	if !sess.consumeFoodUse(held, sess.HeldSlot(), time.Now()) {
		return
	}

	if sess.Food() >= MaxFood && !alwaysEdibleFood(held.ID) {
		return
	}
	if l.apiRuntime != nil {
		ev := &ccapi.PlayerConsumeEvent{
			Player: apiPlayer{listener: l, sess: sess},
			Item:   ccapi.ItemSnapshot{ID: held.ID, Damage: held.Damage, Count: held.Count},
		}
		l.apiRuntime.Events.EmitPlayerConsume(ev)
		if ev.Cancelled() {
			return
		}
	}

	if sess.GameMode() != 1 {
		if !l.consumeHeldItem(sess, held.ID, held.Damage, 1) {
			return
		}
		l.sendInventoryContent(sess)
	}

	food, saturation := sess.eat(value.Restore, value.Saturation)
	l.applySpecialFoodEffects(sess, held)

	x, y, z := sess.Position()
	selfPackets, viewerPackets := foodConsumePackets(sess.EntityID, x, y, z, food, saturation)
	l.sendPackets(sess, selfPackets...)
	l.broadcastExcept(sess, viewerPackets...)
}

func foodConsumePackets(entityID int64, x, y, z, food, saturation float32) (self [][]byte, viewers [][]byte) {
	consume := packet.EntityEvent(entityID, EntityEventUseItem, 0)
	burp := packet.LevelSoundEvent(packet.SoundBurp, x, y+packet.EyeHeight, z, -1, 1)
	hunger := packet.UpdateHunger(entityID, food, saturation)
	return [][]byte{consume, burp, hunger}, [][]byte{consume, burp}
}
