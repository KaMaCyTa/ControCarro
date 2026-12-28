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

	"ControCarro/config"
	"ControCarro/logger"
	"ControCarro/world"
)

func (l *Engine) checkMovementAntiCheat(sess *Session, oldX, oldY, oldZ, x, y, z float32, onGround bool) bool {
	if !config.Core.Settings.AntiCheat || sess == nil || sess.GameMode() == 1 || sess.GameMode() == 3 || sess.Gliding() {
		return true
	}
	now := time.Now()
	if sess.inMotionGrace(now) {
		return true
	}

	dx := float64(x - oldX)
	dy := float64(y - oldY)
	dz := float64(z - oldZ)
	horiz := math.Hypot(dx, dz)

	speedScale := float64(sess.movementSpeed()) / 0.1
	if speedScale < 1.0 {
		speedScale = 1.0
	}
	maxStep := 4.2 * speedScale
	if horiz > maxStep {
		sess.mu.Lock()
		sess.acViolations++
		v := sess.acViolations
		sess.mu.Unlock()
		if v%5 == 1 {
			logger.Warn("AntiCheat: %s speed step %.2f > %.2f", sess.Name(), horiz, maxStep)
		}
		return false
	}

	if config.Core.Settings.AllowFlight {
		return true
	}

	water, _, lava := world.EnvironmentalContactsInWorld(l.worldOf(sess), x, y, z, playerHalfWidth*2, playerHeight)
	exempt := onGround || water || lava || playerTouchesClimbable(x, y, z) || playerTouchesCobweb(x, y, z)
	sess.mu.Lock()
	if exempt || dy < -0.05 {
		sess.airHoverTicks = 0
		sess.mu.Unlock()
		return true
	}
	sess.airHoverTicks++
	hover := sess.airHoverTicks
	sess.mu.Unlock()

	if hover > 35 && dy >= -0.01 {
		sess.mu.Lock()
		sess.acViolations++
		v := sess.acViolations
		sess.airHoverTicks = 20
		sess.mu.Unlock()
		if v%5 == 1 {
			logger.Warn("AntiCheat: %s suspected flight/hover (airTicks=%d dy=%.2f)", sess.Name(), hover, dy)
		}
		return false
	}
	return true
}
