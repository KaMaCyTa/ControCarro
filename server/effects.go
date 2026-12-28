//   _____            _             _____
//  / ____|          | |           / ____|
// | |     ___  _ __ | |_ _ __ ___| |     __ _ _ __ _ __ ___
// | |    / _ \| '_ \| __| '__/ _ \ |    / _` | '__| '__/ _ \
// | |___| (_) | | | | |_| | | (_) | |___| (_| | |  | | | (_) |
//  \_____\___/|_| |_|\__|_|  \___/ \_____\__,_|_|  |_|  \___/
// author: vk.com/kamacyta

package server

import (
	"strconv"
	"strings"

	"ControCarro/combat"
	"ControCarro/packet"
	"ControCarro/playerdata"
)

const (
	effectAdd    = 1
	effectModify = 2
	effectRemove = 3

	effectSpeed          int32 = 1
	effectSlowness       int32 = 2
	effectHaste          int32 = 3
	effectMiningFatigue  int32 = 4
	effectStrength       int32 = 5
	effectInstantHealth  int32 = 6
	effectInstantDamage  int32 = 7
	effectJumpBoost      int32 = 8
	effectNausea         int32 = 9
	effectResistance     int32 = 11
	effectWaterBreathing int32 = 13
	effectInvisibility   int32 = 14
	effectBlindness      int32 = 15
	effectNightVision    int32 = 16
	effectHunger         int32 = 17
	effectWeakness       int32 = 18
	effectPoison         int32 = 19
	effectWither         int32 = 20
	effectHealthBoost    int32 = 21
	effectSaturation     int32 = 23
)

var effectNameToID = map[string]int32{
	"speed":           effectSpeed,
	"swiftness":       effectSpeed,
	"slowness":        effectSlowness,
	"haste":           effectHaste,
	"mining_fatigue":  effectMiningFatigue,
	"strength":        effectStrength,
	"instant_health":  effectInstantHealth,
	"healing":         effectInstantHealth,
	"instant_damage":  effectInstantDamage,
	"harming":         effectInstantDamage,
	"jump_boost":      effectJumpBoost,
	"leaping":         effectJumpBoost,
	"nausea":          effectNausea,
	"regeneration":    effectRegeneration,
	"resistance":      effectResistance,
	"fire_resistance": effectFireResistance,
	"water_breathing": effectWaterBreathing,
	"invisibility":    effectInvisibility,
	"blindness":       effectBlindness,
	"night_vision":    effectNightVision,
	"hunger":          effectHunger,
	"weakness":        effectWeakness,
	"poison":          effectPoison,
	"wither":          effectWither,
	"health_boost":    effectHealthBoost,
	"absorption":      effectAbsorption,
	"saturation":      effectSaturation,
}

func ParseEffectID(name string) (int32, bool) {
	key := strings.ToLower(strings.TrimPrefix(strings.TrimSpace(name), "minecraft:"))
	if id, ok := effectNameToID[key]; ok {
		return id, true
	}
	if n, err := strconv.Atoi(key); err == nil && n >= 1 && n <= 23 {
		return int32(n), true
	}
	return 0, false
}

func (s *Session) ActiveEffects() []playerdata.Effect {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]playerdata.Effect, 0, len(s.effects))
	for _, effect := range s.effects {
		out = append(out, effect)
	}
	return out
}

func (s *Session) effectAmplifier(id int32) (int32, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.effects == nil {
		return 0, false
	}
	e, ok := s.effects[id]
	if !ok || e.Duration <= 0 {
		return 0, false
	}
	return e.Amplifier, true
}

func (s *Session) hasEffect(id int32) bool {
	_, ok := s.effectAmplifier(id)
	return ok
}

func (s *Session) movementSpeed() float32 {
	speed := float32(0.1)
	if amp, ok := s.effectAmplifier(effectSpeed); ok {
		speed *= 1.0 + 0.2*float32(amp+1)
	}
	if amp, ok := s.effectAmplifier(effectSlowness); ok {
		factor := 1.0 - 0.15*float32(amp+1)
		if factor < 0.1 {
			factor = 0.1
		}
		speed *= factor
	}
	return speed
}

func (s *Session) setEffect(effect playerdata.Effect) bool {
	if effect.ID <= 0 || effect.Duration <= 0 {
		return false
	}
	s.mu.Lock()
	if s.effects == nil {
		s.effects = make(map[int32]playerdata.Effect)
	}
	_, existed := s.effects[effect.ID]
	s.effects[effect.ID] = effect
	if effect.ID == effectAbsorption {
		shield := float32(4 * (effect.Amplifier + 1))
		if shield > s.absorption {
			s.absorption = shield
		}
	}
	s.mu.Unlock()
	return existed
}

func (s *Session) removeEffect(id int32) bool {
	s.mu.Lock()
	if _, ok := s.effects[id]; !ok {
		s.mu.Unlock()
		return false
	}
	delete(s.effects, id)
	if id == effectAbsorption {
		s.absorption = 0
	}
	s.mu.Unlock()
	return true
}

func effectColorRGB(id int32) uint32 {
	switch id {
	case effectSpeed:
		return 0x7cafc6
	case effectSlowness:
		return 0x5a6c81
	case effectHaste:
		return 0xd9c043
	case effectMiningFatigue:
		return 0x4a4217
	case effectStrength:
		return 0x932423
	case effectInstantHealth:
		return 0xf82423
	case effectInstantDamage:
		return 0x430a09
	case effectJumpBoost:
		return 0x22ff4c
	case effectNausea:
		return 0x551d4a
	case effectRegeneration:
		return 0xcd5cab
	case effectResistance:
		return 0x99453a
	case effectFireResistance:
		return 0xe49a3a
	case effectWaterBreathing:
		return 0x2e5299
	case effectInvisibility:
		return 0x7f8392
	case effectBlindness:
		return 0x1f1f23
	case effectNightVision:
		return 0x1f1fa1
	case effectHunger:
		return 0x587653
	case effectWeakness:
		return 0x484d48
	case effectPoison:
		return 0x4e9331
	case effectWither:
		return 0x352a27
	case effectHealthBoost:
		return 0xf87d23
	case effectAbsorption:
		return 0x2552a5
	case effectSaturation:
		return 0xf82423
	}
	return 0
}

func (s *Session) blendedEffectColor() int32 {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.effects) == 0 {
		return 0
	}
	var sumR, sumG, sumB, weight uint32
	for _, eff := range s.effects {
		if eff.Duration <= 0 || !eff.ShowParticles {
			continue
		}
		rgb := effectColorRGB(eff.ID)
		if rgb == 0 {
			continue
		}
		w := uint32(eff.Amplifier + 1)
		if w < 1 {
			w = 1
		}
		sumR += ((rgb >> 16) & 0xff) * w
		sumG += ((rgb >> 8) & 0xff) * w
		sumB += (rgb & 0xff) * w
		weight += w
	}
	if weight == 0 {
		return 0
	}
	r := (sumR / weight) & 0xff
	g := (sumG / weight) & 0xff
	b := (sumB / weight) & 0xff
	return int32(uint32(0xff000000) | (r << 16) | (g << 8) | b)
}

func (l *Engine) syncPlayerFlags(sess *Session) {
	if sess == nil || sess.isClosed() {
		return
	}
	pk := packet.PlayerMetadataWithFlags(
		sess.EntityID,
		sess.playerFlags(),
		sess.blendedEffectColor(),
		false,
	)
	if l.sessions != nil {
		l.broadcastInWorld(l.worldOf(sess), pk)
	} else {
		l.sendPackets(sess, pk)
	}
}

func (l *Engine) broadcastPlayerActionFlags(sess *Session) {
	if sess == nil || sess.isClosed() || l.sessions == nil {
		return
	}
	l.broadcastWorldExcept(sess.WorldName(), sess, packet.SetEntityFlags(sess.EntityID, sess.playerFlags()))
}

func (l *Engine) applyEffect(sess *Session, eff playerdata.Effect) {
	if sess == nil || sess.IsDead() || eff.ID <= 0 {
		return
	}
	if eff.Amplifier < 0 {
		eff.Amplifier = 0
	}
	switch eff.ID {
	case effectInstantHealth:
		healAmount := float32(int32(4) << uint(minInt32(eff.Amplifier, 4)))
		if health, changed := sess.heal(healAmount); changed {
			l.sendPackets(sess, packet.HealthUpdate(sess.EntityID, health))
		}
		return
	case effectInstantDamage:
		dmgAmount := float32(int32(6) << uint(minInt32(eff.Amplifier, 4)))
		l.damagePlayerSource(sess, combat.Source{Cause: combat.CauseGeneric, Amount: dmgAmount}, "погиб от магии")
		return
	}
	if eff.Duration <= 0 {
		return
	}
	existed := sess.setEffect(eff)
	ev := byte(effectAdd)
	if existed {
		ev = effectModify
	}
	l.sendPackets(sess, packet.MobEffect(sess.EntityID, ev, eff.ID, eff.Amplifier, eff.Duration, eff.ShowParticles))
	if eff.ID == effectSpeed || eff.ID == effectSlowness {
		l.sendPackets(sess, packet.MovementSpeedAttribute(sess.EntityID, sess.movementSpeed()))
	}

	l.syncPlayerFlags(sess)
}

func (l *Engine) removeEffectAndSync(sess *Session, id int32) {
	if sess == nil || !sess.removeEffect(id) {
		return
	}
	l.sendPackets(sess, packet.MobEffect(sess.EntityID, effectRemove, id, 0, 0, false))
	if id == effectSpeed || id == effectSlowness {
		l.sendPackets(sess, packet.MovementSpeedAttribute(sess.EntityID, sess.movementSpeed()))
	}
	l.syncPlayerFlags(sess)
}

func (l *Engine) clearEffects(sess *Session) {
	if sess == nil {
		return
	}
	active := sess.ActiveEffects()
	if len(active) == 0 {
		return
	}
	hadSpeed := sess.hasEffect(effectSpeed) || sess.hasEffect(effectSlowness)
	for _, eff := range active {
		sess.removeEffect(eff.ID)
		l.sendPackets(sess, packet.MobEffect(sess.EntityID, effectRemove, eff.ID, 0, 0, false))
	}
	if hadSpeed {
		l.sendPackets(sess, packet.MovementSpeedAttribute(sess.EntityID, sess.movementSpeed()))
	}
	l.syncPlayerFlags(sess)
}

func (l *Engine) sendActiveEffects(sess *Session) {
	active := sess.ActiveEffects()
	for _, effect := range active {
		l.sendPackets(sess, packet.MobEffect(sess.EntityID, effectAdd, effect.ID, effect.Amplifier, effect.Duration, effect.ShowParticles))
	}
	if sess.hasEffect(effectSpeed) || sess.hasEffect(effectSlowness) {
		l.sendPackets(sess, packet.MovementSpeedAttribute(sess.EntityID, sess.movementSpeed()))
	}
	if len(active) > 0 {
		l.syncPlayerFlags(sess)
	}
}

func effectInterval(base, amp int32) int32 {
	if amp < 0 {
		amp = 0
	}
	if amp > 5 {
		amp = 5
	}
	iv := base >> uint(amp)
	if iv < 1 {
		return 1
	}
	return iv
}

func minInt32(a, b int32) int32 {
	if a < b {
		return a
	}
	return b
}

func (l *Engine) tickEffects() {
	for _, sess := range l.sessions.all() {
		if sess.isClosed() || sess.State() != StateSpawned {
			continue
		}
		var expired []int32
		regen := false
		poison := false
		wither := false
		var hungerExhaust float32
		var satFood float32
		speedChanged := false
		invisChanged := false

		sess.mu.Lock()
		for id, effect := range sess.effects {
			effect.Duration--
			if effect.Duration <= 0 {
				if id == effectAbsorption {
					sess.absorption = 0
				}
				if id == effectSpeed || id == effectSlowness {
					speedChanged = true
				}
				if id == effectInvisibility {
					invisChanged = true
				}
				delete(sess.effects, id)
				expired = append(expired, id)
				continue
			}
			sess.effects[id] = effect
		}
		if eff, ok := sess.effects[effectRegeneration]; ok {
			sess.regenTick++
			if sess.regenTick >= effectInterval(50, eff.Amplifier) {
				sess.regenTick = 0
				regen = true
			}
		} else {
			sess.regenTick = 0
		}
		if eff, ok := sess.effects[effectPoison]; ok {
			sess.poisonTick++
			if sess.poisonTick >= effectInterval(25, eff.Amplifier) {
				sess.poisonTick = 0
				if sess.health > 1.0 && !sess.dead && sess.gameMode == 0 {
					poison = true
				}
			}
		} else {
			sess.poisonTick = 0
		}
		if eff, ok := sess.effects[effectWither]; ok {
			sess.witherTick++
			if sess.witherTick >= effectInterval(40, eff.Amplifier) {
				sess.witherTick = 0
				if !sess.dead && sess.gameMode == 0 {
					wither = true
				}
			}
		} else {
			sess.witherTick = 0
		}
		if eff, ok := sess.effects[effectHunger]; ok && sess.gameMode == 0 && !sess.dead {
			hungerExhaust = 0.005 * float32(eff.Amplifier+1)
		}
		if eff, ok := sess.effects[effectSaturation]; ok && !sess.dead {
			sess.satTick++
			if sess.satTick >= 20 {
				sess.satTick = 0
				satFood = float32(eff.Amplifier + 1)
			}
		} else {
			sess.satTick = 0
		}
		sess.mu.Unlock()

		if regen && !sess.IsDead() {
			if health, changed := sess.heal(1); changed {
				l.sendPackets(sess, packet.HealthUpdate(sess.EntityID, health))
			}
		}
		if poison && !sess.IsDead() {

			cur := sess.Health()
			if cur > 1.0 {
				dmg := float32(1.0)
				if cur-dmg < 1.0 {
					dmg = cur - 1.0
				}
				l.damagePlayerSource(sess, combat.Source{Cause: combat.CauseStarvation, Amount: dmg}, "отравился")
			}
		}
		if wither && !sess.IsDead() {
			l.damagePlayerSource(sess, combat.Source{Cause: combat.CauseStarvation, Amount: 1}, "иссох")
		}
		if hungerExhaust > 0 {
			l.applyExhaustion(sess, hungerExhaust)
		}
		if satFood > 0 {
			food, sat := sess.eat(satFood, satFood*2)
			l.sendPackets(sess, packet.UpdateHunger(sess.EntityID, food, sat))
		}
		for _, id := range expired {
			l.sendPackets(sess, packet.MobEffect(sess.EntityID, effectRemove, id, 0, 0, false))
		}
		if speedChanged {
			l.sendPackets(sess, packet.MovementSpeedAttribute(sess.EntityID, sess.movementSpeed()))
		}
		if invisChanged || len(expired) > 0 {
			l.syncPlayerFlags(sess)
		}
	}
}
