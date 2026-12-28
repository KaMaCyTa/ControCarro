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
	"ControCarro/packet"
	"ControCarro/world"
	"time"
)

func (s *Session) updateFall(distanceThisTick float32, ground bool) float32 {
	damage, _ := s.updateFallWithImpact(distanceThisTick, ground)
	return damage
}

func (s *Session) updateFallWithImpact(distanceThisTick float32, ground bool) (damage, impact float32) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if ground {
		if !s.onGround {
			impact = s.fallDistance

			if distanceThisTick < 0 {
				impact -= distanceThisTick
			}
		}

		if s.fallDistance > FallSafeDistance {
			damage = float32(math.Ceil(float64(s.fallDistance - FallSafeDistance)))
		}
		s.fallDistance = 0
		s.fallFrom = s.y
	} else if distanceThisTick < -0.001 {

		s.fallDistance -= distanceThisTick
		s.fallFrom = s.y + s.fallDistance
	} else if distanceThisTick > 0.001 {

		s.fallDistance = 0
		s.fallFrom = s.y
	}
	s.onGround = ground
	return damage, impact
}

func playerTouchesCobweb(x, y, z float32) bool {
	return playerTouchesCobwebInWorld(world.Default, x, y, z)
}

func playerTouchesCobwebInWorld(w *world.World, x, y, z float32) bool {
	if w == nil {
		w = world.Default
	}
	bx := int32(math.Floor(float64(x)))
	by0 := int32(math.Floor(float64(y + 0.05)))
	by1 := int32(math.Floor(float64(y + 1.0)))
	bz := int32(math.Floor(float64(z)))
	return w.GetBlock(bx, by0, bz) == 30 || w.GetBlock(bx, by1, bz) == 30
}

func playerTouchesWaterInWorld(w *world.World, x, y, z float32) bool {
	if w == nil {
		w = world.Default
	}
	water, _, lava := world.EnvironmentalContactsInWorld(w, x, y, z, playerHalfWidth*2, playerHeight)
	if water || lava {
		return true
	}
	bx := int32(math.Floor(float64(x)))
	by := int32(math.Floor(float64(y + 0.05)))
	bz := int32(math.Floor(float64(z)))
	id := w.GetBlock(bx, by, bz)
	return id == 8 || id == 9 || id == 10 || id == 11
}

func (l *Engine) handleFall(sess *Session, verticalMove float32, onGround bool) {
	w := l.worldOf(sess)
	x, y, z := sess.Position()
	if playerTouchesCobwebInWorld(w, x, y, z) || playerTouchesWaterInWorld(w, x, y, z) {
		sess.resetFall(y)
		return
	}
	if sess.Gliding() && verticalMove > -0.5 {
		sess.resetFall(y)
		return
	}
	damage, impact := sess.updateFallWithImpact(verticalMove, onGround)
	landingID := playerLandingBlockInWorld(w, x, y, z)
	if onGround && landingID == 165 {
		if !sess.Sneaking() {
			damage = 0
			if impact >= 0.8 {
				bounce := float32(math.Min(1.15, math.Sqrt(float64(impact)*0.14)))
				if bounce > 0.25 {
					sess.grantMotionGrace(1200 * time.Millisecond)
					sess.setMotion(0, bounce, 0)
					l.sendPackets(sess, packet.SetEntityMotion(sess.EntityID, 0, bounce, 0))
				}
			}
		}
	}
	if sound, ok := playerFallSound(impact); ok {
		switch sound {
		case packet.SoundFall:
			l.broadcastInWorldNear(w, x, z, 64, packet.PlaySound(landingSoundName(landingID), x, y, z, 1, 1))
		case packet.SoundFallSmall:
			l.broadcastInWorldNear(w, x, z, 64, packet.PlaySound("damage.fallsmall", x, y, z, 1, 1))
		case packet.SoundFallBig:
			l.broadcastInWorldNear(w, x, z, 64, packet.PlaySound("damage.fallbig", x, y, z, 1, 1))
		}
	}
	if damage > 0 {
		l.applyDamageEvent(sess, combat.Damage{Cause: combat.CauseFall, Amount: damage}, "разбился при падении")
	}
}

func playerFallSound(distance float32) (byte, bool) {
	switch {
	case distance >= 8:
		return packet.SoundFallBig, true
	case distance >= 4:
		return packet.SoundFallSmall, true
	case distance >= 0.7:
		return packet.SoundFall, true
	default:
		return 0, false
	}
}

func playerLandingBlock(x, y, z float32) int32 {
	return playerLandingBlockInWorld(world.Default, x, y, z)
}

func playerLandingBlockInWorld(w *world.World, x, y, z float32) int32 {
	if w == nil {
		w = world.Default
	}
	bx, by, bz := int32(math.Floor(float64(x))), int32(math.Floor(float64(y)-0.05)), int32(math.Floor(float64(z)))
	if id := w.GetBlock(bx, by, bz); id > 0 {
		return id
	}
	return world.BlockStone
}

func landingSoundName(blockID int32) string {
	switch blockID {
	case 2, 3, 60, 110, 198:
		return "step.grass"
	case 12, 24, 179, 180:
		return "step.sand"
	case 13:
		return "step.gravel"
	case 5, 17, 53, 85, 107, 126, 134, 135, 136, 162, 163, 164:
		return "step.wood"
	case 35, 171:
		return "step.cloth"
	case 78, 80:
		return "step.snow"
	case 165:
		return "step.slime"
	case 42, 41, 101, 167:
		return "step.stone"
	default:
		return "step.stone"
	}
}
