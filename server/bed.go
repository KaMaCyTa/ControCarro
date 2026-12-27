//   _____            _             _____
//  / ____|          | |           / ____|
// | |     ___  _ __ | |_ _ __ ___| |     __ _ _ __ _ __ ___
// | |    / _ \| '_ \| __| '__/ _ \ |    / _` | '__| '__/ _ \
// | |___| (_) | | | | |_| | | (_) | |___| (_| | |  | | | (_) |
//  \_____\___/|_| |_|\__|_|  \___/ \_____\__,_|_|  |_|  \___/
// author: vk.com/kamacyta

package server

import (
	"ControCarro/block"
	"ControCarro/packet"
	"ControCarro/world"
)

const (
	IDBedBlock = 26

	bedHeadFlag = 0x08
)

func bedOffset(meta int32) (int32, int32) {
	switch meta & 0x03 {
	case 0:
		return 0, 1
	case 1:
		return -1, 0
	case 2:
		return 0, -1
	default:
		return 1, 0
	}
}

func bedFacingFromYaw(yaw float32) int32 {
	rotation := float64(int(yaw-90) % 360)
	if rotation < 0 {
		rotation += 360
	}

	var direction int32

	switch {
	case rotation < 45 || rotation >= 315:
		direction = 2
	case rotation < 135:
		direction = 3
	case rotation < 225:
		direction = 0
	default:
		direction = 1
	}

	return (direction - 1) & 0x03
}

func bedSecondHalf(sess *Session, x, z int32) (int32, int32, int32) {
	yaw, _ := sess.Rotation()

	meta := bedFacingFromYaw(yaw)

	dx, dz := bedOffset(meta)

	return meta, x + dx, z + dz
}

func (l *Engine) placeBed(sess *Session, x, y, z int32, colour int32) bool {
	w := l.worldOf(sess)
	meta, hx, hz := bedSecondHalf(sess, x, z)

	if !block.Replaceable(w.GetBlock(hx, y, hz)) {
		return false
	}

	if !block.SolidSupport(w.GetBlock(x, y-1, z)) || !block.SolidSupport(w.GetBlock(hx, y-1, hz)) {
		return false
	}

	if l.blockBlockedByPlayerInWorld(w, hx, y, hz) {
		return false
	}

	l.applyBlock(sess, x, y, z, IDBedBlock, meta)
	l.applyBlock(sess, hx, y, hz, IDBedBlock, meta|bedHeadFlag)

	l.broadcastInWorld(w,
		packet.BlockEntityData(x, y, z, world.BedTileNBT(x, y, z, colour)),
		packet.BlockEntityData(hx, y, hz, world.BedTileNBT(hx, y, hz, colour)),
	)

	world.SetBedColour(x, y, z, colour)
	world.SetBedColour(hx, y, hz, colour)

	return true
}

func (l *Engine) breakBedHalf(sess *Session, x, y, z, meta int32) {
	w := l.worldOf(sess)
	dx, dz := bedOffset(meta)

	if meta&bedHeadFlag != 0 {
		dx, dz = -dx, -dz
	}

	ox, oz := x+dx, z+dz

	if w.GetBlock(ox, y, oz) != IDBedBlock {
		return
	}

	w.SetBlock(ox, y, oz, world.BlockAir, 0)
	world.ClearBedColour(ox, y, oz)

	l.broadcastInWorld(w, packet.UpdateBlock(ox, y, oz, world.BlockAir, 0))
}
