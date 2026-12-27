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
	"ControCarro/item"
	"ControCarro/packet"
	"ControCarro/world"
)

func (l *Engine) placeDoor(sess *Session, x, y, z, blockID int32) bool {
	if y <= 0 || y+1 >= world.Height {
		return false
	}
	w := l.worldOf(sess)
	if !block.Replaceable(w.GetBlock(x, y, z)) || !block.Replaceable(w.GetBlock(x, y+1, z)) {
		return false
	}
	if !block.SolidSupport(w.GetBlock(x, y-1, z)) {
		return false
	}
	if l.blockBlockedByPlayerInWorld(w, x, y, z) || l.blockBlockedByPlayerInWorld(w, x, y+1, z) {
		return false
	}

	yaw, _ := sess.Rotation()
	direction := block.DirectionFromYaw(yaw)
	bottomMeta := block.DoorBottomMeta(yaw)

	faces := [4]int32{3, 4, 2, 5}
	leftFace := faces[(direction+2)&3]
	rightFace := faces[direction&3]
	ldx, _, ldz := faceOffset(leftFace)
	rdx, _, rdz := faceOffset(rightFace)
	leftID := w.GetBlock(x+ldx, y, z+ldz)
	rightID := w.GetBlock(x+rdx, y, z+rdz)
	topMeta := block.DoorTopMeta(leftID == blockID, block.SolidSupport(rightID), block.SolidSupport(leftID))

	l.applyBlock(sess, x, y, z, blockID, bottomMeta)
	l.applyBlock(sess, x, y+1, z, blockID, topMeta)
	l.broadcastWorldLevelEvent(w, packet.LevelEventSoundDoor, float32(x)+0.5, float32(y)+0.5, float32(z)+0.5, 0)
	return true
}

func (l *Engine) breakDoor(sess *Session, x, y, z, blockID, meta int32) bool {
	if !block.IsDoor(blockID) {
		return false
	}
	w := l.worldOf(sess)
	otherY := y + 1
	if meta&0x08 != 0 {
		otherY = y - 1
	}
	if otherY >= 0 && otherY < world.Height && w.GetBlock(x, otherY, z) == blockID {
		l.applyBlock(sess, x, otherY, z, world.BlockAir, 0)
	}
	if sess == nil || sess.GameMode() != 1 {
		wn := ""
		if sess != nil {
			wn = sess.WorldName()
		}
		l.spawnDroppedItemInWorld(wn,
			item.Stack{ID: block.DropItemID(blockID), Count: 1},
			float32(x)+0.5, float32(y)+0.8, float32(z)+0.5,
			0, 0.15, 0, PickupDelayBlock,
		)
	}
	return true
}
