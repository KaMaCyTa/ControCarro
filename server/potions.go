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

	"ControCarro/combat"
	"ControCarro/item"
	"ControCarro/mobs"
	"ControCarro/packet"
	"ControCarro/playerdata"
)

const (
	itemPotion       int32 = 373
	itemGlassBottle  int32 = 374
	itemSplashPotion int32 = 438
	entitySplashPot  int32 = 86
)

type potionDef struct {
	effects []playerdata.Effect
	color   uint32
}

func potionSpecForMeta(meta int32) (potionDef, bool) {
	if meta <= 4 {
		return potionDef{color: 0xff385dc6}, false
	}
	switch meta {
	case 5:
		return potionDef{[]playerdata.Effect{{ID: effectNightVision, Duration: 3600, ShowParticles: true}}, 0xff1f1fa1}, true
	case 6:
		return potionDef{[]playerdata.Effect{{ID: effectNightVision, Duration: 9600, ShowParticles: true}}, 0xff1f1fa1}, true
	case 7:
		return potionDef{[]playerdata.Effect{{ID: effectInvisibility, Duration: 3600, ShowParticles: true}}, 0xff7f8392}, true
	case 8:
		return potionDef{[]playerdata.Effect{{ID: effectInvisibility, Duration: 9600, ShowParticles: true}}, 0xff7f8392}, true
	case 9:
		return potionDef{[]playerdata.Effect{{ID: effectJumpBoost, Duration: 3600, ShowParticles: true}}, 0xff22ff4c}, true
	case 10:
		return potionDef{[]playerdata.Effect{{ID: effectJumpBoost, Duration: 9600, ShowParticles: true}}, 0xff22ff4c}, true
	case 11:
		return potionDef{[]playerdata.Effect{{ID: effectJumpBoost, Amplifier: 1, Duration: 1800, ShowParticles: true}}, 0xff22ff4c}, true
	case 12:
		return potionDef{[]playerdata.Effect{{ID: effectFireResistance, Duration: 3600, ShowParticles: true}}, 0xffe49a3a}, true
	case 13:
		return potionDef{[]playerdata.Effect{{ID: effectFireResistance, Duration: 9600, ShowParticles: true}}, 0xffe49a3a}, true
	case 14:
		return potionDef{[]playerdata.Effect{{ID: effectSpeed, Duration: 3600, ShowParticles: true}}, 0xff7cafc6}, true
	case 15:
		return potionDef{[]playerdata.Effect{{ID: effectSpeed, Duration: 9600, ShowParticles: true}}, 0xff7cafc6}, true
	case 16:
		return potionDef{[]playerdata.Effect{{ID: effectSpeed, Amplifier: 1, Duration: 1800, ShowParticles: true}}, 0xff7cafc6}, true
	case 17:
		return potionDef{[]playerdata.Effect{{ID: effectSlowness, Duration: 1800, ShowParticles: true}}, 0xff5a6c81}, true
	case 18:
		return potionDef{[]playerdata.Effect{{ID: effectSlowness, Duration: 4800, ShowParticles: true}}, 0xff5a6c81}, true
	case 19:
		return potionDef{[]playerdata.Effect{{ID: effectWaterBreathing, Duration: 3600, ShowParticles: true}}, 0xff2e5299}, true
	case 20:
		return potionDef{[]playerdata.Effect{{ID: effectWaterBreathing, Duration: 9600, ShowParticles: true}}, 0xff2e5299}, true
	case 21:
		return potionDef{[]playerdata.Effect{{ID: effectInstantHealth, Duration: 1, ShowParticles: true}}, 0xfff82423}, true
	case 22:
		return potionDef{[]playerdata.Effect{{ID: effectInstantHealth, Amplifier: 1, Duration: 1, ShowParticles: true}}, 0xfff82423}, true
	case 23:
		return potionDef{[]playerdata.Effect{{ID: effectInstantDamage, Duration: 1, ShowParticles: true}}, 0xff430a09}, true
	case 24:
		return potionDef{[]playerdata.Effect{{ID: effectInstantDamage, Amplifier: 1, Duration: 1, ShowParticles: true}}, 0xff430a09}, true
	case 25:
		return potionDef{[]playerdata.Effect{{ID: effectPoison, Duration: 900, ShowParticles: true}}, 0xff4e9331}, true
	case 26:
		return potionDef{[]playerdata.Effect{{ID: effectPoison, Duration: 2400, ShowParticles: true}}, 0xff4e9331}, true
	case 27:
		return potionDef{[]playerdata.Effect{{ID: effectPoison, Amplifier: 1, Duration: 450, ShowParticles: true}}, 0xff4e9331}, true
	case 28:
		return potionDef{[]playerdata.Effect{{ID: effectRegeneration, Duration: 900, ShowParticles: true}}, 0xffcd5cab}, true
	case 29:
		return potionDef{[]playerdata.Effect{{ID: effectRegeneration, Duration: 2400, ShowParticles: true}}, 0xffcd5cab}, true
	case 30:
		return potionDef{[]playerdata.Effect{{ID: effectRegeneration, Amplifier: 1, Duration: 450, ShowParticles: true}}, 0xffcd5cab}, true
	case 31:
		return potionDef{[]playerdata.Effect{{ID: effectStrength, Duration: 3600, ShowParticles: true}}, 0xff932423}, true
	case 32:
		return potionDef{[]playerdata.Effect{{ID: effectStrength, Duration: 9600, ShowParticles: true}}, 0xff932423}, true
	case 33:
		return potionDef{[]playerdata.Effect{{ID: effectStrength, Amplifier: 1, Duration: 1800, ShowParticles: true}}, 0xff932423}, true
	case 34:
		return potionDef{[]playerdata.Effect{{ID: effectWeakness, Duration: 1800, ShowParticles: true}}, 0xff484d48}, true
	case 35:
		return potionDef{[]playerdata.Effect{{ID: effectWeakness, Duration: 4800, ShowParticles: true}}, 0xff484d48}, true
	case 36:
		return potionDef{[]playerdata.Effect{{ID: effectWither, Amplifier: 1, Duration: 800, ShowParticles: true}}, 0xff352a27}, true
	}

	base := meta & 0x0f
	extended := meta&0x20 != 0
	boosted := meta&0x40 != 0
	amp := int32(0)
	if boosted {
		amp = 1
	}
	scale := func(normal, ext, ampDur int32) int32 {
		if boosted {
			return ampDur
		}
		if extended {
			return ext
		}
		return normal
	}
	switch base {
	case 1:
		return potionDef{[]playerdata.Effect{{ID: effectRegeneration, Amplifier: amp, Duration: scale(900, 2400, 450), ShowParticles: true}}, 0xffcd5cab}, true
	case 2:
		return potionDef{[]playerdata.Effect{{ID: effectSpeed, Amplifier: amp, Duration: scale(3600, 9600, 1800), ShowParticles: true}}, 0xff7cafc6}, true
	case 3:
		return potionDef{[]playerdata.Effect{{ID: effectFireResistance, Duration: scale(3600, 9600, 3600), ShowParticles: true}}, 0xffe49a3a}, true
	case 4:
		return potionDef{[]playerdata.Effect{{ID: effectPoison, Amplifier: amp, Duration: scale(900, 2400, 450), ShowParticles: true}}, 0xff4e9331}, true
	case 5:
		return potionDef{[]playerdata.Effect{{ID: effectInstantHealth, Amplifier: amp, Duration: 1, ShowParticles: true}}, 0xfff82423}, true
	case 6:
		return potionDef{[]playerdata.Effect{{ID: effectNightVision, Duration: scale(3600, 9600, 3600), ShowParticles: true}}, 0xff1f1fa1}, true
	case 8:
		return potionDef{[]playerdata.Effect{{ID: effectWeakness, Duration: scale(1800, 4800, 1800), ShowParticles: true}}, 0xff484d48}, true
	case 9:
		return potionDef{[]playerdata.Effect{{ID: effectStrength, Amplifier: amp, Duration: scale(3600, 9600, 1800), ShowParticles: true}}, 0xff932423}, true
	case 10:
		return potionDef{[]playerdata.Effect{{ID: effectSlowness, Duration: scale(1800, 4800, 1800), ShowParticles: true}}, 0xff5a6c81}, true
	case 11:
		return potionDef{[]playerdata.Effect{{ID: effectJumpBoost, Amplifier: amp, Duration: scale(3600, 9600, 1800), ShowParticles: true}}, 0xff22ff4c}, true
	case 12:
		return potionDef{[]playerdata.Effect{{ID: effectInstantDamage, Amplifier: amp, Duration: 1, ShowParticles: true}}, 0xff430a09}, true
	case 13:
		return potionDef{[]playerdata.Effect{{ID: effectWaterBreathing, Duration: scale(3600, 9600, 3600), ShowParticles: true}}, 0xff2e5299}, true
	case 14:
		return potionDef{[]playerdata.Effect{{ID: effectInvisibility, Duration: scale(3600, 9600, 3600), ShowParticles: true}}, 0xff7f8392}, true
	}
	return potionDef{color: 0xff385dc6}, false
}

func isDrinkableItem(id, damage int32) bool {
	return id == itemPotion || (id == 325 && damage == 1)
}

func alwaysEdibleFood(id int32) bool {
	return id == 322 || id == 466 || id == 432
}

func (l *Engine) tryDrinkItem(sess *Session, held item.Stack) bool {
	if !isDrinkableItem(held.ID, held.Damage) {
		return false
	}
	if !sess.consumeFoodUse(held, sess.HeldSlot(), sess.lastFoodOrNow()) {

	}
	if held.ID == 325 && held.Damage == 1 {
		if sess.GameMode() != 1 {
			if !l.consumeHeldItem(sess, 325, 1, 1) {
				return true
			}
			l.addItemToInventory(sess, item.Stack{ID: 325, Damage: 0, Count: 1})
			l.sendInventoryContent(sess)
		}
		l.clearEffects(sess)
		x, y, z := sess.Position()
		l.broadcast(
			packet.EntityEvent(sess.EntityID, EntityEventUseItem, 0),
			packet.PlaySound("random.drink", x, y+packet.EyeHeight, z, 0.5, 0.9+rand.Float32()*0.1),
		)
		return true
	}
	if held.ID == itemPotion {
		if sess.GameMode() != 1 {
			if !l.consumeHeldItem(sess, itemPotion, held.Damage, 1) {
				return true
			}
			l.addItemToInventory(sess, item.Stack{ID: itemGlassBottle, Count: 1})
			l.sendInventoryContent(sess)
		}
		if spec, ok := potionSpecForMeta(held.Damage); ok {
			for _, eff := range spec.effects {
				l.applyEffect(sess, eff)
			}
		}
		x, y, z := sess.Position()
		l.broadcast(
			packet.EntityEvent(sess.EntityID, EntityEventUseItem, 0),
			packet.PlaySound("random.drink", x, y+packet.EyeHeight, z, 0.5, 0.9+rand.Float32()*0.1),
		)
		return true
	}
	return false
}

func (l *Engine) applySpecialFoodEffects(sess *Session, held item.Stack) {
	if sess == nil || sess.IsDead() {
		return
	}
	switch held.ID {
	case 322:
		if held.Damage == 1 {
			l.applyEffect(sess, playerdata.Effect{ID: effectRegeneration, Amplifier: 4, Duration: 600, ShowParticles: true})
			l.applyEffect(sess, playerdata.Effect{ID: effectAbsorption, Amplifier: 3, Duration: 2400, ShowParticles: true})
			l.applyEffect(sess, playerdata.Effect{ID: effectResistance, Amplifier: 0, Duration: 6000, ShowParticles: true})
			l.applyEffect(sess, playerdata.Effect{ID: effectFireResistance, Amplifier: 0, Duration: 6000, ShowParticles: true})
		} else {
			l.applyEffect(sess, playerdata.Effect{ID: effectRegeneration, Amplifier: 1, Duration: 100, ShowParticles: true})
			l.applyEffect(sess, playerdata.Effect{ID: effectAbsorption, Amplifier: 0, Duration: 2400, ShowParticles: true})
		}
	case 466:
		l.applyEffect(sess, playerdata.Effect{ID: effectRegeneration, Amplifier: 4, Duration: 600, ShowParticles: true})
		l.applyEffect(sess, playerdata.Effect{ID: effectAbsorption, Amplifier: 3, Duration: 2400, ShowParticles: true})
		l.applyEffect(sess, playerdata.Effect{ID: effectResistance, Amplifier: 0, Duration: 6000, ShowParticles: true})
		l.applyEffect(sess, playerdata.Effect{ID: effectFireResistance, Amplifier: 0, Duration: 6000, ShowParticles: true})
	case 367:
		if rand.Intn(10) < 8 {
			l.applyEffect(sess, playerdata.Effect{ID: effectHunger, Amplifier: 0, Duration: 600, ShowParticles: true})
		}
	case 365:
		if rand.Intn(10) < 3 {
			l.applyEffect(sess, playerdata.Effect{ID: effectHunger, Amplifier: 0, Duration: 600, ShowParticles: true})
		}
	case 375:
		l.applyEffect(sess, playerdata.Effect{ID: effectPoison, Amplifier: 0, Duration: 80, ShowParticles: true})
	case 394:
		if rand.Intn(10) < 6 {
			l.applyEffect(sess, playerdata.Effect{ID: effectPoison, Amplifier: 0, Duration: 80, ShowParticles: true})
		}
	case 462:
		l.applyEffect(sess, playerdata.Effect{ID: effectPoison, Amplifier: 3, Duration: 1200, ShowParticles: true})
		l.applyEffect(sess, playerdata.Effect{ID: effectHunger, Amplifier: 2, Duration: 300, ShowParticles: true})
		l.applyEffect(sess, playerdata.Effect{ID: effectNausea, Amplifier: 1, Duration: 300, ShowParticles: true})
	case 349:
		if held.Damage == 3 {
			l.applyEffect(sess, playerdata.Effect{ID: effectPoison, Amplifier: 3, Duration: 1200, ShowParticles: true})
			l.applyEffect(sess, playerdata.Effect{ID: effectHunger, Amplifier: 2, Duration: 300, ShowParticles: true})
			l.applyEffect(sess, playerdata.Effect{ID: effectNausea, Amplifier: 1, Duration: 300, ShowParticles: true})
		}
	}
}

func (l *Engine) throwSplashPotion(sess *Session) {
	stack := sess.HeldItem()
	if (stack.ID != itemSplashPotion && sess.GameMode() != 1) || sess.IsDead() {
		return
	}
	meta := stack.Damage
	if sess.GameMode() != 1 {
		if !l.consumeHeldItem(sess, itemSplashPotion, stack.Damage, 1) {
			return
		}
		l.sendInventoryContent(sess)
	}
	x, y, z := sess.Position()
	yaw, pitch := sess.Rotation()
	yr := float64(yaw) * math.Pi / 180
	pr := float64(pitch) * math.Pi / 180
	speed := 0.72
	vx := float32(-math.Sin(yr) * math.Cos(pr) * speed)
	vy := float32(-math.Sin(pr)*speed + 0.12)
	vz := float32(math.Cos(yr) * math.Cos(pr) * speed)
	l.spawnSimpleProjectileMetaInWorld(sess.WorldName(), entitySplashPot, meta, sess.EntityID, x, y+packet.EyeHeight-0.2, z, vx, vy, vz)
	l.broadcastInWorldNear(l.worldOf(sess), x, z, 48, throwSoundPacket(x, y, z))
}

func (l *Engine) splashPotionImpact(x, y, z float32, potionMeta int32, ownerEID int64) {
	spec, ok := potionSpecForMeta(potionMeta)
	color := spec.color
	if color == 0 {
		color = 0xff385dc6
	}
	l.broadcast(
		packet.LevelEvent(2002, x, y, z, int32(color)),
		packet.LevelSoundEvent(packet.SoundGlass, x, y, z, -1, 1),
	)
	if !ok || len(spec.effects) == 0 {
		return
	}
	const splashRadius = 4.0
	for _, s := range l.sessions.all() {
		if s == nil || s.isClosed() || s.State() != StateSpawned || s.IsDead() || s.GameMode() == 3 {
			continue
		}
		px, py, pz := s.Position()
		dist := math.Sqrt(float64((px-x)*(px-x) + (py+0.9-y)*(py+0.9-y) + (pz-z)*(pz-z)))
		if dist > splashRadius {
			continue
		}
		scale := 1.0 - dist/splashRadius
		if scale < 0.25 {
			scale = 0.25
		}
		for _, eff := range spec.effects {
			scaled := eff
			if eff.ID == effectInstantHealth || eff.ID == effectInstantDamage {
				if eff.ID == effectInstantDamage {
					if !l.gameRuleBool("pvp") && s.EntityID != ownerEID {
						continue
					}
					dmg := float32(math.Max(1, float64(int32(6)<<uint(minInt32(eff.Amplifier, 4)))*scale))
					l.damagePlayerSource(s, combat.Source{Cause: combat.CauseGeneric, Amount: dmg, AttackerEID: ownerEID}, "погиб от зелья")
				} else {
					heal := float32(math.Max(1, float64(int32(4)<<uint(minInt32(eff.Amplifier, 4)))*scale))
					if health, changed := s.heal(heal); changed {
						l.sendPackets(s, packet.HealthUpdate(s.EntityID, health))
					}
				}
				continue
			}
			scaled.Duration = int32(math.Max(20, float64(eff.Duration)*scale*0.75))
			l.applyEffect(s, scaled)
		}
	}
	if l.mobs == nil {
		return
	}
	for _, m := range l.mobs.Snapshot() {
		if !m.Living() {
			continue
		}
		dist := math.Sqrt(float64((m.X-x)*(m.X-x) + (m.Y+0.6-y)*(m.Y+0.6-y) + (m.Z-z)*(m.Z-z)))
		if dist > splashRadius {
			continue
		}
		scale := 1.0 - dist/splashRadius
		if scale < 0.25 {
			scale = 0.25
		}
		undead := m.Type == mobs.Zombie || m.Type == mobs.Skeleton
		for _, eff := range spec.effects {
			var delta float32
			switch eff.ID {
			case effectInstantHealth:
				amt := float32(math.Max(1, float64(int32(4)<<uint(minInt32(eff.Amplifier, 4)))*scale))
				if undead {
					delta = -amt
				} else {
					delta = amt
				}
			case effectInstantDamage:
				amt := float32(math.Max(1, float64(int32(6)<<uint(minInt32(eff.Amplifier, 4)))*scale))
				if undead {
					delta = amt
				} else {
					delta = -amt
				}
			case effectPoison:
				if !undead {
					delta = -float32(math.Max(1, float64(eff.Amplifier+2)))
				}
			case effectWither:
				delta = -float32(math.Max(2, float64(eff.Amplifier+3)))
			}
			if delta == 0 {
				continue
			}
			updated, ok := l.mobs.Update(m.ID, func(curr *mobs.Mob) {
				curr.Health += delta
				if curr.Health > curr.MaxHealth() {
					curr.Health = curr.MaxHealth()
				}
				if eff.ID == effectPoison && curr.Health < 1 {
					curr.Health = 1
				}
			})
			if !ok {
				continue
			}
			if delta < 0 {
				l.broadcastVisibleMob(m.ID,
					packet.EntityEvent(int64(m.ID), packet.EntityEventHurt, 0),
					packet.MobHealth(m.ID, maxFloat(updated.Health, 0), updated.MaxHealth()))
				l.broadcastSound(packet.SoundHurt, updated.X, updated.Y, updated.Z, int32(updated.Type))
				if updated.Health <= 0 {
					l.removeMob(updated, true)
				}
			} else {
				l.broadcastVisibleMob(m.ID, packet.MobHealth(m.ID, updated.Health, updated.MaxHealth()))
			}
		}
	}
}
