//   _____            _             _____
//  / ____|          | |           / ____|
// | |     ___  _ __ | |_ _ __ ___| |     __ _ _ __ _ __ ___
// | |    / _ \| '_ \| __| '__/ _ \ |    / _` | '__| '__/ _ \
// | |___| (_) | | | | |_| | | (_) | |___| (_| | |  | | | (_) |
//  \_____\___/|_| |_|\__|_|  \___/ \_____\__,_|_|  |_|  \___/
// author: vk.com/kamacyta

package server

import (
	"ControCarro/entity"
	"bytes"
	"math"
	"sort"

	ccapi "ControCarro/api"
	"ControCarro/block"
	"ControCarro/config"
	"ControCarro/logger"
	"ControCarro/packet"
	"ControCarro/protocol"
	"ControCarro/world"
)

func chunkCoord(v float32) int32 {
	return int32(math.Floor(float64(v))) >> 4
}

func (l *Engine) encodedChunk(cx, cz int32) []byte {
	return l.encodedChunkInWorld(world.Default, cx, cz)
}

func (l *Engine) encodedChunkInWorld(w *world.World, cx, cz int32) []byte {
	if w == nil {
		w = world.Default
	}
	if config.Core.Network.ChunkCache {
		if data := w.EncodedChunk(cx, cz); data != nil {
			return data
		}
	}

	payload := w.ChunkPayload(cx, cz)

	pk := new(bytes.Buffer)

	pk.WriteByte(0x3a)

	protocol.WriteSignedVarInt(pk, cx)
	protocol.WriteSignedVarInt(pk, cz)
	protocol.WriteByteArray(pk, payload)

	batch := packet.Batch([][]byte{pk.Bytes()})

	if config.Core.Network.ChunkCache {
		w.SetEncodedChunk(cx, cz, batch)
	}

	return batch
}

func sortChunkQueueLocked(sess *Session, centerX, centerZ int32) {
	sort.SliceStable(sess.chunkQueue, func(i, j int) bool {
		a := sess.chunkQueue[i]
		b := sess.chunkQueue[j]
		adx, adz := a[0]-centerX, a[1]-centerZ
		bdx, bdz := b[0]-centerX, b[1]-centerZ
		return adx*adx+adz*adz < bdx*bdx+bdz*bdz
	})
}

func (l *Engine) queueChunks(sess *Session, centerX, centerZ, radius int32) {
	fresh := 0

	evictR2 := (radius + 1) * (radius + 1)
	queueR2 := radius * radius

	sess.mu.Lock()
	if sess.queuedChunks == nil {
		sess.queuedChunks = make(map[[2]int32]bool)
	}

	for key := range sess.sentChunks {
		dx, dz := key[0]-centerX, key[1]-centerZ
		if dx*dx+dz*dz > evictR2 {
			delete(sess.sentChunks, key)
		}
	}

	if len(sess.chunkQueue) > 0 {
		kept := sess.chunkQueue[:0]
		for _, c := range sess.chunkQueue {
			dx, dz := c[0]-centerX, c[1]-centerZ
			if dx*dx+dz*dz <= evictR2 {
				kept = append(kept, c)
				continue
			}
			delete(sess.queuedChunks, c)
		}
		sess.chunkQueue = kept
	}

	for x := centerX - radius; x <= centerX+radius; x++ {
		for z := centerZ - radius; z <= centerZ+radius; z++ {
			dx, dz := x-centerX, z-centerZ
			if dx*dx+dz*dz > queueR2 && (abs32(dx) > 1 || abs32(dz) > 1) {
				continue
			}
			key := [2]int32{x, z}
			if sess.sentChunks[key] || sess.queuedChunks[key] {
				continue
			}
			sess.queuedChunks[key] = true
			sess.chunkQueue = append(sess.chunkQueue, key)
			fresh++
		}
	}

	sortChunkQueueLocked(sess, centerX, centerZ)
	sess.mu.Unlock()

	if fresh > 0 {
		logger.Debug("Queued %d chunks for %s at %d:%d", fresh, sess.Name(), centerX, centerZ)
	}
}

const (
	maxChunkReliableBacklog = 128 * 1024
	maxChunksPerFlush       = 4
)

func (l *Engine) flushChunkQueue(sess *Session, budget int) {
	if budget <= 0 || sess.Conn == nil {
		return
	}

	limit := config.Core.Network.ChunksPerTick
	if limit <= 0 {
		limit = maxChunksPerFlush
	}
	sent := 0
	for sent < limit {

		if sess.Conn.PendingBytes() >= maxChunkReliableBacklog {
			return
		}
		sess.mu.Lock()
		if len(sess.chunkQueue) == 0 {
			sess.mu.Unlock()
			return
		}

		c := sess.chunkQueue[0]
		sess.chunkQueue = sess.chunkQueue[1:]
		delete(sess.queuedChunks, c)
		sess.sentChunks[c] = true
		sess.mu.Unlock()

		data := l.encodedChunkInWorld(l.worldOf(sess), c[0], c[1])
		sess.Conn.Send(data)
		sent++
		budget -= len(data)
		if budget <= 0 {
			return
		}
	}
}

func abs32(v int32) int32 {
	if v < 0 {
		return -v
	}

	return v
}

func playerTouchesClimbable(x, y, z float32) bool {
	return playerTouchesClimbableInWorld(world.Default, x, y, z)
}

func playerTouchesClimbableInWorld(w *world.World, x, y, z float32) bool {
	if w == nil {
		w = world.Default
	}
	bx := int32(math.Floor(float64(x)))
	by := int32(math.Floor(float64(y)))
	bz := int32(math.Floor(float64(z)))
	return block.IsClimbable(w.GetBlock(bx, by, bz)) ||
		block.IsClimbable(w.GetBlock(bx, by+1, bz))
}

func (l *Engine) handleMovePlayer(sess *Session, packetData []byte) {
	if sess == nil || len(packetData) < 2 {
		return
	}

	stream := protocol.NewReader(packetData[1:])
	_ = stream.SignedVarInt()

	x := stream.LFloat()
	y := stream.LFloat() - packet.EyeHeight
	z := stream.LFloat()
	pitch := stream.LFloat()
	yaw := stream.LFloat()
	bodyYaw := stream.LFloat()
	mode := stream.Byte()
	_ = stream.Byte()
	_ = stream.SignedVarInt()
	if mode == packet.MovePlayerModeTeleport {
		_ = stream.LInt()
		_ = stream.LInt()
	}
	if stream.Err() != nil {
		return
	}

	for _, v := range []float32{x, y, z, yaw, bodyYaw, pitch} {
		if !finiteMovementComponent(v) {
			l.rejectMovement(sess, "NAN/INF component")
			return
		}
	}

	if !sess.consumeMovementBudget() {
		return
	}

	oldX, oldY, oldZ := sess.Position()
	if !sess.acceptMovementSync(x, y, z) {
		l.rejectMovement(sess, "outdated movement before position sync")
		return
	}

	if sess.State() != StateSpawned || sess.IsDead() {
		if movementDistanceSquared(x, y, z, oldX, oldY, oldZ) > 0.01 {
			l.rejectMovement(sess, "player is not alive or not spawned")
		}
		return
	}

	yaw, pitch = normalisePlayerRotation(yaw, pitch)

	sess.mu.Lock()
	ridingID := sess.ridingEntityID
	sess.mu.Unlock()
	if ridingID != 0 {
		sess.setPosition(oldX, oldY, oldZ, yaw, pitch)
		if EnablePlayerEntities {
			l.broadcastMove(sess)
		}
		return
	}

	distanceSquared := movementDistanceSquared(x, y, z, oldX, oldY, oldZ)
	if distanceSquared > movementMaxDistanceSquared {
		l.rejectMovement(sess, "movement distance exceeds reference safety limit")
		return
	}

	w := l.worldOf(sess)
	cx, cz := chunkCoord(x), chunkCoord(z)
	if !w.HasGeneratedChunk(cx, cz) {
		l.queueChunks(sess, cx, cz, sess.ViewDistance())
		l.rejectMovement(sess, "target chunk is not generated yet")
		return
	}

	if distanceSquared == 0 {
		sess.setPosition(oldX, oldY, oldZ, yaw, pitch)
		sess.setMotion(0, 0, 0)
		if EnablePlayerEntities {
			l.broadcastMove(sess)
		}
		return
	}

	wasOnGround, ySize := sess.movementState()
	dx := float64(x - oldX)
	dy := float64(y-oldY) - ySize*(1-movementStepClipMultiplier)
	dz := float64(z - oldZ)
	result := simulateReferenceMovementInWorld(w, oldX, oldY, oldZ, dx, dy, dz, wasOnGround, ySize)
	serverOnGround := referencePlayerOnGroundInWorld(w, result.x, result.y, result.z, sess.GameMode() == 3)

	predictionDiff := movementDistanceSquared(result.x, result.y, result.z, x, y, z)
	if sess.GameMode()&1 == 0 && predictionDiff > movementIllegalDiffSquared {
		if !sess.Gliding() && !safeClientMovementInWorld(w, oldX, oldY, oldZ, x, y, z) {
			l.rejectMovement(sess, "server collision prediction rejected movement")
			return
		}

		serverOnGround = referencePlayerOnGroundInWorld(w, x, y, z, false)
		result.ySize = 0
		result.verticalMove = float64(y - oldY)
	}

	if !l.checkMovementAntiCheat(sess, oldX, oldY, oldZ, x, y, z, serverOnGround) {
		l.rejectMovement(sess, "anti-cheat rejected illegal speed or flight")
		return
	}

	if l.apiRuntime != nil {
		mv := &ccapi.PlayerMoveEvent{
			Player: apiPlayer{listener: l, sess: sess},
			From:   ccapi.Vec3{X: oldX, Y: oldY, Z: oldZ},
			To:     ccapi.Vec3{X: x, Y: y, Z: z},
		}
		l.apiRuntime.Events.EmitPlayerMove(mv)
		if mv.Cancelled() {
			l.rejectMovement(sess, "cancelled by plugin")
			return
		}
	}

	sess.setPosition(x, y, z, yaw, pitch)
	sess.setMotion(x-oldX, y-oldY, z-oldZ)
	sess.setMovementYSize(result.ySize)
	if sess.virtualChestOutOfRange(x, y, z) {
		l.closeVirtualChest(sess, true)
	}
	if l.entities != nil {
		l.entities.Update(int32(sess.EntityID), func(e *entity.Entity) { e.Position = entity.Vec3{X: x, Y: y, Z: z} })
	}

	if playerTouchesClimbableInWorld(w, x, y, z) {
		sess.resetFall(y)
	} else {
		l.trampleFarmlandOnLanding(sess, x, y, z, wasOnGround, serverOnGround, float32(result.verticalMove))

		l.handleFall(sess, y-oldY, serverOnGround)
	}
	if serverOnGround && sess.Gliding() {
		sess.setGliding(false)
		l.broadcastPlayerActionFlags(sess)
	}

	horizontalDistance := math.Sqrt(float64(x-oldX)*float64(x-oldX) + float64(z-oldZ)*float64(z-oldZ))
	if horizontalDistance > 0 && horizontalDistance < 1 {
		rate := float32(exhaustionWalk)
		if sess.Sprinting() {
			rate = exhaustionSprint
		}
		l.applyExhaustion(sess, rate*float32(horizontalDistance))
	}

	sess.mu.Lock()
	changed := cx != sess.lastChunkX || cz != sess.lastChunkZ
	if changed {
		sess.lastChunkX = cx
		sess.lastChunkZ = cz
	}
	radius := sess.viewDistance
	sess.mu.Unlock()

	if changed {
		l.queueChunks(sess, cx, cz, radius)
	}

	if EnablePlayerEntities {
		l.broadcastMove(sess)
	}
}

func (l *Engine) refreshNearbyChunks(sess *Session) {
	if sess.State() != StateSpawned || sess.isClosed() {
		return
	}

	x, _, z := sess.Position()
	cx, cz := chunkCoord(x), chunkCoord(z)

	const radius int32 = 1

	sess.mu.Lock()
	if sess.queuedChunks == nil {
		sess.queuedChunks = make(map[[2]int32]bool)
	}
	for dx := -radius; dx <= radius; dx++ {
		for dz := -radius; dz <= radius; dz++ {
			key := [2]int32{cx + dx, cz + dz}

			if sess.sentChunks[key] || sess.queuedChunks[key] {
				continue
			}
			sess.queuedChunks[key] = true
			sess.chunkQueue = append(sess.chunkQueue, key)
		}
	}
	sortChunkQueueLocked(sess, cx, cz)
	sess.mu.Unlock()
}

func (l *Engine) evictFarChunks() {
	keep := make(map[[2]int32]bool)

	scx, scz := chunkCoord(SpawnX), chunkCoord(SpawnZ)
	for dx := int32(-2); dx <= 2; dx++ {
		for dz := int32(-2); dz <= 2; dz++ {
			keep[[2]int32{scx + dx, scz + dz}] = true
		}
	}

	for _, sess := range l.sessions.all() {
		if sess.isClosed() || l.worldOf(sess) != world.Default {
			continue
		}

		x, _, z := sess.Position()

		cx := chunkCoord(x)
		cz := chunkCoord(z)

		radius := sess.ViewDistance() + 4

		for dx := -radius; dx <= radius; dx++ {
			for dz := -radius; dz <= radius; dz++ {
				keep[[2]int32{cx + dx, cz + dz}] = true
			}
		}
	}

	if removed := world.Default.Evict(keep); removed > 0 {
		if err := world.Default.Save(worldDirPath()); err != nil {
			logger.Warn("Chunk unload flush failed: %v", err)
		}
		logger.Debug("Unloaded %d chunks, %d kept", removed, world.Default.ChunkCount())
	}
}
