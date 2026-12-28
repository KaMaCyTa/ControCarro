//   _____            _             _____
//  / ____|          | |           / ____|
// | |     ___  _ __ | |_ _ __ ___| |     __ _ _ __ _ __ ___
// | |    / _ \| '_ \| __| '__/ _ \ |    / _` | '__| '__/ _ \
// | |___| (_) | | | | |_| | | (_) | |___| (_| | |  | | | (_) |
//  \_____\___/|_| |_|\__|_|  \___/ \_____\__,_|_|  |_|  \___/
// author: vk.com/kamacyta

package server

import (
	"time"

	ccapi "ControCarro/api"
	"ControCarro/block"
	"ControCarro/logger"
	"ControCarro/packet"
	"ControCarro/protocol"
	"ControCarro/world"
)

const IDChestBlock = 54
const IDTrappedChestBlock = 146

func isChestID(id int32) bool { return world.IsChestBlock(id) }

func (l *Engine) chestViewerCount(x, y, z int32, except *Session) int {
	n := 0
	for _, s := range l.sessions.all() {
		if s == except || s.isClosed() {
			continue
		}
		if sx, sy, sz, ok := s.OpenChest(); ok && sx == x && sy == y && sz == z {
			n++
		}
	}
	return n
}

func (l *Engine) broadcastChestLid(x, y, z int32, open bool) {
	count := int32(0)
	sound := byte(packet.SoundChestClosed)
	if open {
		count, sound = 2, packet.SoundChestOpen
	}
	events := [][]byte{
		packet.BlockEvent(x, y, z, 1, count),
		packet.LevelSoundEvent(sound, float32(x)+0.5, float32(y)+0.5, float32(z)+0.5, -1, 1),
	}
	if sx, sy, sz, paired := world.ChestPair(x, y, z); paired {
		events = append(events, packet.BlockEvent(sx, sy, sz, 1, count))
	}
	l.broadcast(events...)
}

func (l *Engine) closeOldContainerForChest(sess *Session) {
	oldWindow, hasWindow := sess.ContainerWindowID()
	if !hasWindow {
		return
	}
	if x, y, z, chest := sess.OpenChest(); chest {
		sess.clearOpenChest()
		if l.chestViewerCount(x, y, z, nil) == 0 {
			l.broadcastChestLid(x, y, z, false)
		}
	}
	sess.clearOpenFurnace()
	if ax, ay, az, aid, ok := sess.OpenExtra(); ok && aid == world.BlockEnderChest && l.enderViewers(ax, ay, az, sess) == 0 {
		l.broadcast(enderChestLidPacket(ax, ay, az, false), enderChestSoundPacket(ax, ay, az, false))
	}
	l.returnAnvilInputs(sess)
	l.returnEnchantInputs(sess)
	sess.clearOpenExtra()
	l.closeVirtualChest(sess, false)
	l.returnFloatingAfterClose(sess)
	l.sendPackets(sess, packet.ContainerClose(oldWindow))
}

func chestUnobstructed(x, y, z int32) bool {
	if !isChestID(world.Default.GetBlock(x, y, z)) {
		return false
	}
	if block.FullCubeCollision(world.Default.GetBlock(x, y+1, z), world.Default.GetMeta(x, y+1, z)) {
		return false
	}
	if sx, sy, sz, paired := world.ChestPair(x, y, z); paired {
		return !block.FullCubeCollision(world.Default.GetBlock(sx, sy+1, sz), world.Default.GetMeta(sx, sy+1, sz))
	}
	return true
}

func (l *Engine) openChest(sess *Session, x, y, z int32) {
	if !chestUnobstructed(x, y, z) {
		return
	}
	mx, my, mz := world.ChestPrimary(x, y, z)

	if ox, oy, oz, ok := sess.OpenChest(); ok && ox == mx && oy == my && oz == mz {
		return
	}
	if l.apiRuntime != nil {
		ev := &ccapi.ContainerOpenEvent{
			Player:  apiPlayer{listener: l, sess: sess},
			X:       mx,
			Y:       my,
			Z:       mz,
			BlockID: world.Default.GetBlock(mx, my, mz),
		}
		l.apiRuntime.Events.EmitContainerOpen(ev)
		if ev.Cancelled() {
			return
		}
	}
	l.closeOldContainerForChest(sess)
	firstViewer := l.chestViewerCount(mx, my, mz, nil) == 0
	windowID := sess.setOpenChest(mx, my, mz)

	l.sendPackets(sess,
		packet.ContainerOpen(windowID, packet.ContainerTypeChest, mx, my, mz),
		packet.ContainerContent(windowID, sess.EntityID, world.DoubleChestContents(mx, my, mz)),
	)
	if firstViewer {
		l.broadcastChestLid(mx, my, mz, true)
	}
	logger.Debug("%s opened chest window %d at %d %d %d (primary %d %d %d, double=%t)", sess.Name(), windowID, x, y, z, mx, my, mz, world.ChestIsDouble(mx, my, mz))
}

func (l *Engine) sendChestContents(sess *Session, x, y, z int32) {
	windowID, ok := sess.ContainerWindowID()
	if !ok {
		return
	}
	contents := world.DoubleChestContents(x, y, z)

	l.sendPackets(sess, packet.ContainerContent(windowID, sess.EntityID, contents))
}

func (l *Engine) handleContainerClose(sess *Session, packetData []byte) {
	if len(packetData) < 2 {
		return
	}
	sess.suppressSwingSound(350 * time.Millisecond)

	windowID := packetData[1]

	if windowID == 0 {
		l.returnFloatingAfterClose(sess)
		return
	}
	currentWindowID, ok := sess.ContainerWindowID()
	if !ok || windowID != currentWindowID {
		return
	}

	if l.closeVirtualChest(sess, true) {
		return
	}

	if x, y, z, chest := sess.OpenChest(); chest {

		logger.Debug("Client %s closed chest window %d at %d %d %d", sess.Name(), windowID, x, y, z)
		if l.chestViewerCount(x, y, z, sess) == 0 {
			l.broadcastChestLid(x, y, z, false)
		}
		if l.apiRuntime != nil {
			l.apiRuntime.Events.EmitContainerClose(&ccapi.ContainerCloseEvent{
				Player:  apiPlayer{listener: l, sess: sess},
				X:       x,
				Y:       y,
				Z:       z,
				BlockID: world.Default.GetBlock(x, y, z),
			})
		}
	}

	sess.clearOpenChest()
	sess.clearOpenFurnace()
	if ax, ay, az, aid, ok := sess.OpenExtra(); ok && aid == world.BlockEnderChest && l.enderViewers(ax, ay, az, sess) == 0 {
		l.broadcast(enderChestLidPacket(ax, ay, az, false), enderChestSoundPacket(ax, ay, az, false))
	}
	l.returnAnvilInputs(sess)
	l.returnEnchantInputs(sess)
	sess.clearOpenExtra()
	l.closeVirtualChest(sess, false)
	l.returnFloatingAfterClose(sess)

	l.sendPackets(sess, packet.ContainerClose(windowID))
}

func (l *Engine) handleChestSlot(sess *Session, stream *protocol.Reader) {
	slot := stream.SignedVarInt()
	_ = stream.SignedVarInt()

	stack := readSlot(stream)
	if stream.Err() != nil {
		return
	}

	x, y, z, ok := sess.OpenChest()
	if !ok {
		return
	}

	if !isChestID(world.Default.GetBlock(x, y, z)) {
		windowID, _ := sess.ContainerWindowID()
		sess.clearOpenChest()
		sess.clearOpenFurnace()
		l.returnFloating(sess)
		if windowID != 0 {
			l.sendPackets(sess, packet.ContainerClose(windowID))
		}

		return
	}

	limit := int32(world.ChestSize)
	if world.ChestIsDouble(x, y, z) {
		limit *= 2
	}

	if slot < 0 || slot >= limit {
		return
	}

	primaryX, primaryY, primaryZ := x, y, z
	x, y, z, slot = world.DoubleChestSlot(x, y, z, slot)

	if !validClientInventoryStack(stack) {
		l.sendChestContents(sess, primaryX, primaryY, primaryZ)
		return
	}

	if l.applySlotChange(sess, changeTarget{chest: true, x: x, y: y, z: z, slot: slot}, stack) == transactionRejected {
		l.sendChestContents(sess, primaryX, primaryY, primaryZ)
		l.sendInventoryContentSafe(sess)
	}
}

func (l *Engine) spillChest(x, y, z, primaryX, primaryY, primaryZ int32) {
	hadViewers := false
	if l.sessions != nil {
		for _, s := range l.sessions.all() {
			if cx, cy, cz, ok := s.OpenChest(); ok && cx == primaryX && cy == primaryY && cz == primaryZ {
				hadViewers = true
				windowID, _ := s.ContainerWindowID()
				s.clearOpenChest()
				l.returnFloating(s)
				if windowID != 0 {
					l.sendPackets(s, packet.ContainerClose(windowID))
				}
			}
		}
	}

	l.containerTxMu.Lock()
	contents := world.TakeChest(x, y, z)
	l.containerTxMu.Unlock()

	for _, stack := range contents {
		l.spawnDroppedItem(
			stack,
			float32(x)+0.5,
			float32(y)+0.8,
			float32(z)+0.5,
			0, 0.15, 0,
			PickupDelayBlock,
		)
	}
	if hadViewers {
		l.broadcastChestLid(primaryX, primaryY, primaryZ, false)
	}
}

func (l *Engine) syncChestTiles(x, y, z int32) {
	packets := [][]byte{packet.BlockEntityData(x, y, z, world.ChestTileNBT(x, y, z))}
	if sx, sy, sz, paired := world.ChestPair(x, y, z); paired {
		world.Default.InvalidateChunk(sx>>4, sz>>4)
		packets = append(packets, packet.BlockEntityData(sx, sy, sz, world.ChestTileNBT(sx, sy, sz)))
	}
	l.broadcast(packets...)
}

func (l *Engine) resyncChestNeighbours(x, y, z int32) {
	around := [][3]int32{
		{x + 1, y, z},
		{x - 1, y, z},
		{x, y, z + 1},
		{x, y, z - 1},
	}

	for _, n := range around {
		if !isChestID(world.Default.GetBlock(n[0], n[1], n[2])) {
			continue
		}

		world.Default.InvalidateChunk(n[0]>>4, n[2]>>4)

		l.broadcast(packet.BlockEntityData(n[0], n[1], n[2], world.ChestTileNBT(n[0], n[1], n[2])))
	}
}
