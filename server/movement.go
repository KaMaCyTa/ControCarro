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

	"ControCarro/block"
	"ControCarro/logger"
	"ControCarro/packet"
	"ControCarro/world"
)

const (
	movementPacketsPerTick     = 8
	movementBacklogSize        = 100 * movementPacketsPerTick
	movementInitialBudget      = 20 * movementPacketsPerTick
	movementMaxDistanceSquared = 100.0
	movementIllegalDiffSquared = 0.0625
	playerStepHeight           = 0.6
	movementStepClipMultiplier = 0.4
)

type movementResult struct {
	x, y, z      float32
	onGround     bool
	ySize        float64
	verticalMove float64
}

func finiteMovementComponent(v float32) bool {
	f := float64(v)
	return !math.IsNaN(f) && !math.IsInf(f, 0)
}

func normalisePlayerRotation(yaw, pitch float32) (float32, float32) {
	y := float32(math.Mod(float64(yaw), 360))
	p := float32(math.Mod(float64(pitch), 360))
	if y < 0 {
		y += 360
	}
	return y, p
}

func playerMovementBox(x, y, z float32, ySize float64) block.AABB {
	return block.Box(
		float64(x)-playerHalfWidth,
		float64(y)+ySize,
		float64(z)-playerHalfWidth,
		float64(x)+playerHalfWidth,
		float64(y)+ySize+playerHeight,
		float64(z)+playerHalfWidth,
	)
}

func referencePlayerOnGround(x, y, z float32, spectator bool) bool {
	return referencePlayerOnGroundInWorld(world.Default, x, y, z, spectator)
}

func referencePlayerOnGroundInWorld(w *world.World, x, y, z float32, spectator bool) bool {
	if spectator {
		return false
	}
	if w == nil {
		w = world.Default
	}

	feet := block.Box(
		float64(x)-playerHalfWidth,
		float64(y)-0.2,
		float64(z)-playerHalfWidth,
		float64(x)+playerHalfWidth,
		float64(y)+0.2,
		float64(z)+playerHalfWidth,
	)
	return w.Collides(feet)
}

func addMovement(box block.AABB, dx, dy, dz float64) block.AABB {
	if dx < 0 {
		box.MinX += dx
	} else {
		box.MaxX += dx
	}
	if dy < 0 {
		box.MinY += dy
	} else {
		box.MaxY += dy
	}
	if dz < 0 {
		box.MinZ += dz
	} else {
		box.MaxZ += dz
	}
	return box
}

func clipYOffset(obstacle, moving block.AABB, dy float64) float64 {
	if obstacle.MaxX <= moving.MinX || obstacle.MinX >= moving.MaxX ||
		obstacle.MaxZ <= moving.MinZ || obstacle.MinZ >= moving.MaxZ {
		return dy
	}
	if dy > 0 && moving.MaxY <= obstacle.MinY {
		d := obstacle.MinY - moving.MaxY
		if d < dy {
			return d
		}
	} else if dy < 0 && moving.MinY >= obstacle.MaxY {
		d := obstacle.MaxY - moving.MinY
		if d > dy {
			return d
		}
	}
	return dy
}

func clipXOffset(obstacle, moving block.AABB, dx float64) float64 {
	if obstacle.MaxY <= moving.MinY || obstacle.MinY >= moving.MaxY ||
		obstacle.MaxZ <= moving.MinZ || obstacle.MinZ >= moving.MaxZ {
		return dx
	}
	if dx > 0 && moving.MaxX <= obstacle.MinX {
		d := obstacle.MinX - moving.MaxX
		if d < dx {
			return d
		}
	} else if dx < 0 && moving.MinX >= obstacle.MaxX {
		d := obstacle.MaxX - moving.MinX
		if d > dx {
			return d
		}
	}
	return dx
}

func clipZOffset(obstacle, moving block.AABB, dz float64) float64 {
	if obstacle.MaxX <= moving.MinX || obstacle.MinX >= moving.MaxX ||
		obstacle.MaxY <= moving.MinY || obstacle.MinY >= moving.MaxY {
		return dz
	}
	if dz > 0 && moving.MaxZ <= obstacle.MinZ {
		d := obstacle.MinZ - moving.MaxZ
		if d < dz {
			return d
		}
	} else if dz < 0 && moving.MinZ >= obstacle.MaxZ {
		d := obstacle.MaxZ - moving.MinZ
		if d > dz {
			return d
		}
	}
	return dz
}

func simulateReferenceMovement(oldX, oldY, oldZ float32, dx, dy, dz float64, wasOnGround bool, oldYSize float64) movementResult {
	return simulateReferenceMovementInWorld(world.Default, oldX, oldY, oldZ, dx, dy, dz, wasOnGround, oldYSize)
}

func simulateReferenceMovementInWorld(w *world.World, oldX, oldY, oldZ float32, dx, dy, dz float64, wasOnGround bool, oldYSize float64) movementResult {
	if w == nil {
		w = world.Default
	}
	movX, movY, movZ := dx, dy, dz
	bb := playerMovementBox(oldX, oldY, oldZ, oldYSize)
	original := bb
	ySize := oldYSize * movementStepClipMultiplier

	collisions := w.CollisionBoxes(addMovement(bb, dx, dy, dz))
	for _, obstacle := range collisions {
		dy = clipYOffset(obstacle, bb, dy)
	}
	bb = bb.Offset(0, dy, 0)

	falling := wasOnGround || (dy != movY && movY < 0)
	for _, obstacle := range collisions {
		dx = clipXOffset(obstacle, bb, dx)
	}
	bb = bb.Offset(dx, 0, 0)

	for _, obstacle := range collisions {
		dz = clipZOffset(obstacle, bb, dz)
	}
	bb = bb.Offset(0, 0, dz)

	if playerStepHeight > 0 && falling && (movX != dx || movZ != dz) {
		clippedX, clippedY, clippedZ := dx, dy, dz
		clippedBox := bb

		dx, dy, dz = movX, playerStepHeight, movZ
		bb = original
		collisions = w.CollisionBoxes(addMovement(bb, dx, dy, dz))
		for _, obstacle := range collisions {
			dy = clipYOffset(obstacle, bb, dy)
		}
		bb = bb.Offset(0, dy, 0)
		for _, obstacle := range collisions {
			dx = clipXOffset(obstacle, bb, dx)
		}
		bb = bb.Offset(dx, 0, 0)
		for _, obstacle := range collisions {
			dz = clipZOffset(obstacle, bb, dz)
		}
		bb = bb.Offset(0, 0, dz)

		reverseY := -dy
		for _, obstacle := range collisions {
			reverseY = clipYOffset(obstacle, bb, reverseY)
		}
		dy += reverseY
		bb = bb.Offset(0, reverseY, 0)

		if clippedX*clippedX+clippedZ*clippedZ >= dx*dx+dz*dz {
			dx, dy, dz = clippedX, clippedY, clippedZ
			bb = clippedBox
		} else {
			ySize += dy
		}
	}

	return movementResult{
		x:            float32((bb.MinX + bb.MaxX) / 2),
		y:            float32(bb.MinY - ySize),
		z:            float32((bb.MinZ + bb.MaxZ) / 2),
		onGround:     movY != dy && movY < 0,
		ySize:        ySize,
		verticalMove: dy,
	}
}

func clearClientMovementSegmentInWorld(w *world.World, ax, ay, az, bx, by, bz float32) bool {
	if w == nil {
		w = world.Default
	}
	dx, dy, dz := float64(bx-ax), float64(by-ay), float64(bz-az)
	steps := int(math.Ceil(math.Max(math.Abs(dx), math.Max(math.Abs(dy), math.Abs(dz))) / 0.15))
	if steps < 1 {
		steps = 1
	}
	for i := 1; i <= steps; i++ {
		t := float32(i) / float32(steps)
		x, y, z := ax+(bx-ax)*t, ay+(by-ay)*t, az+(bz-az)*t
		if w.Collides(playerMovementBox(x, y, z, 0)) {
			return false
		}
	}
	return true
}

func safeClientMovement(oldX, oldY, oldZ, x, y, z float32) bool {
	return safeClientMovementInWorld(world.Default, oldX, oldY, oldZ, x, y, z)
}

func safeClientMovementInWorld(w *world.World, oldX, oldY, oldZ, x, y, z float32) bool {
	if w == nil {
		w = world.Default
	}
	dx, dy, dz := float64(x-oldX), float64(y-oldY), float64(z-oldZ)
	horizontal := math.Hypot(dx, dz)
	if horizontal > 1.85 || dy > 1.35 || dy < -3.2 ||
		dx*dx+dy*dy+dz*dz > 12.0 {
		return false
	}
	if w.Collides(playerMovementBox(x, y, z, 0)) {
		return false
	}
	if clearClientMovementSegmentInWorld(w, oldX, oldY, oldZ, x, y, z) {
		return true
	}
	if dy > 0 {
		return clearClientMovementSegmentInWorld(w, oldX, oldY, oldZ, oldX, y, oldZ) &&
			clearClientMovementSegmentInWorld(w, oldX, y, oldZ, x, y, z)
	}
	if dy < 0 {
		return clearClientMovementSegmentInWorld(w, oldX, oldY, oldZ, x, oldY, z) &&
			clearClientMovementSegmentInWorld(w, x, oldY, z, x, y, z)
	}
	return false
}

func movementDistanceSquared(ax, ay, az, bx, by, bz float32) float64 {
	dx := float64(ax - bx)
	dy := float64(ay - by)
	dz := float64(az - bz)
	return dx*dx + dy*dy + dz*dz
}

func (l *Engine) sendMovementCorrection(sess *Session) {
	if sess == nil || sess.Conn == nil || sess.isClosed() {
		return
	}
	x, y, z := sess.Position()
	yaw, pitch := sess.Rotation()
	sess.lockMovementTo(x, y, z)
	onGround, _ := sess.movementState()
	l.sendPackets(sess, packet.MovePlayerWithState(sess.EntityID, x, y, z, yaw, pitch, packet.MovePlayerModeReset, onGround))
}

func (l *Engine) rejectMovement(sess *Session, reason string) {
	if reason != "" {
		logger.Debug("Rejected movement from %s: %s", sess.Name(), reason)
	}
	if sess != nil && !sess.allowMovementCorrection(time.Now()) {
		return
	}
	l.sendMovementCorrection(sess)
}
