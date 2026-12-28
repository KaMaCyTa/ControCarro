//   _____            _             _____
//  / ____|          | |           / ____|
// | |     ___  _ __ | |_ _ __ ___| |     __ _ _ __ _ __ ___
// | |    / _ \| '_ \| __| '__/ _ \ |    / _` | '__| '__/ _ \
// | |___| (_) | | | | |_| | | (_) | |___| (_| | |  | | | (_) |
//  \_____\___/|_| |_|\__|_|  \___/ \_____\__,_|_|  |_|  \___/
// author: vk.com/kamacyta

package server

import (
	"bytes"
	"encoding/binary"
	"math"
	"sync"

	"ControCarro/block"
	"ControCarro/item"
	"ControCarro/packet"
	"ControCarro/protocol"
	"ControCarro/world"
)

const (
	itemItemFrame  int32 = 389
	blockItemFrame int32 = 199
)

type itemFrameEntry struct {
	Item     item.Stack
	Rotation byte
}

type itemFrameStore struct {
	mu     sync.RWMutex
	frames map[[3]int32]itemFrameEntry
}

func newItemFrameStore() *itemFrameStore {
	return &itemFrameStore{frames: make(map[[3]int32]itemFrameEntry)}
}

func (l *Engine) itemFrameRegistry() *itemFrameStore {
	if l.itemFrames == nil {
		l.itemFrames = newItemFrameStore()
	}
	return l.itemFrames
}

func itemFrameFacingMeta(face int32) (int32, bool) {

	switch face {
	case 5:
		return 0, true
	case 4:
		return 1, true
	case 3:
		return 2, true
	case 2:
		return 3, true
	default:
		return 0, false
	}
}

func encodeItemFrameNBT(x, y, z int32, entry itemFrameEntry) []byte {
	var b bytes.Buffer
	writeStr := func(s string) {
		protocol.WriteVarInt(&b, uint32(len(s)))
		b.WriteString(s)
	}
	b.WriteByte(10)
	writeStr("")
	b.WriteByte(8)
	writeStr("id")
	writeStr("ItemFrame")
	b.WriteByte(3)
	writeStr("x")
	protocol.WriteSignedVarInt(&b, x)
	b.WriteByte(3)
	writeStr("y")
	protocol.WriteSignedVarInt(&b, y)
	b.WriteByte(3)
	writeStr("z")
	protocol.WriteSignedVarInt(&b, z)
	b.WriteByte(1)
	writeStr("ItemRotation")
	b.WriteByte(entry.Rotation & 7)
	b.WriteByte(5)
	writeStr("ItemDropChance")
	_ = binary.Write(&b, binary.LittleEndian, float32(1.0))

	if !entry.Item.Empty() {
		b.WriteByte(10)
		writeStr("Item")
		b.WriteByte(2)
		writeStr("id")
		protocol.WriteLShort(&b, uint16(entry.Item.ID))
		b.WriteByte(2)
		writeStr("Damage")
		protocol.WriteLShort(&b, uint16(entry.Item.Damage))
		b.WriteByte(1)
		writeStr("Count")
		b.WriteByte(byte(entry.Item.Count))
		b.WriteByte(0)
	}

	b.WriteByte(0)
	return b.Bytes()
}

func (l *Engine) handlePlaceItemFrame(sess *Session, x, y, z, face int32) bool {
	meta, ok := itemFrameFacingMeta(face)
	if !ok {
		return false
	}
	w := l.worldOf(sess)
	if !block.SolidSupport(w.GetBlock(x, y, z)) {
		return false
	}
	dx, dy, dz := faceOffset(face)
	px, py, pz := x+dx, y+dy, z+dz
	if py <= 0 || py >= world.Height || !block.Replaceable(w.GetBlock(px, py, pz)) {
		return false
	}
	if sess.GameMode() != 1 && !l.consumeHeldItem(sess, itemItemFrame, 0, 1) {
		return false
	}
	l.applyBlock(sess, px, py, pz, blockItemFrame, meta)
	reg := l.itemFrameRegistry()
	entry := itemFrameEntry{}
	reg.mu.Lock()
	reg.frames[[3]int32{px, py, pz}] = entry
	reg.mu.Unlock()
	l.broadcastInWorld(w, packet.BlockEntityData(px, py, pz, encodeItemFrameNBT(px, py, pz, entry)))
	l.broadcastInWorldNear(w, float32(px)+0.5, float32(pz)+0.5, 48,
		packet.PlaySound("block.itemframe.place", float32(px)+0.5, float32(py)+0.5, float32(pz)+0.5, 1, 1))
	return true
}

func (l *Engine) interactItemFrame(sess *Session, x, y, z int32) {
	if gm := sess.GameMode(); gm == 2 || gm == 3 {
		return
	}
	reg := l.itemFrameRegistry()
	key := [3]int32{x, y, z}

	added := false
	reg.mu.Lock()
	entry := reg.frames[key]
	if entry.Item.Empty() {
		held := sess.HeldItem()
		if held.Empty() {
			reg.mu.Unlock()
			return
		}
		if sess.GameMode() != 1 && !l.consumeHeldItem(sess, held.ID, held.Damage, 1) {
			reg.mu.Unlock()
			return
		}
		placed := held
		placed.Count = 1
		entry = itemFrameEntry{Item: placed, Rotation: 0}
		added = true
	} else {
		entry.Rotation = (entry.Rotation + 1) & 7
	}
	reg.frames[key] = entry
	reg.mu.Unlock()

	w := l.worldOf(sess)
	soundName := "block.itemframe.rotate_item"
	if added {
		soundName = "block.itemframe.add_item"
	}
	l.broadcastInWorld(w, packet.BlockEntityData(x, y, z, encodeItemFrameNBT(x, y, z, entry)))
	l.broadcastInWorldNear(w, float32(x)+0.5, float32(z)+0.5, 48,
		packet.PlaySound(soundName, float32(x)+0.5, float32(y)+0.5, float32(z)+0.5, 1, 1))
}

func (l *Engine) handleItemFrameDropItem(sess *Session, packetData []byte) {
	if len(packetData) < 4 || sess.IsDead() {
		return
	}
	if gm := sess.GameMode(); gm == 2 || gm == 3 {
		return
	}
	stream := protocol.NewReader(packetData[1:])
	x := stream.SignedVarInt()
	y := int32(stream.VarInt())
	z := stream.SignedVarInt()
	if stream.Err() != nil || !withinReach(sess, x, y, z) {
		return
	}
	if l.worldOf(sess).GetBlock(x, y, z) != blockItemFrame {
		return
	}
	l.popItemFrameContents(sess, x, y, z, false)
}

func (l *Engine) popItemFrameContents(sess *Session, x, y, z int32, dropFrame bool) {
	reg := l.itemFrameRegistry()
	key := [3]int32{x, y, z}

	reg.mu.Lock()
	entry, ok := reg.frames[key]
	if dropFrame {
		delete(reg.frames, key)
	} else if ok {
		reg.frames[key] = itemFrameEntry{}
	}
	reg.mu.Unlock()

	w := l.worldOf(sess)
	wn := worldNameFor(w)
	if sess != nil && sess.WorldName() != "" {
		wn = sess.WorldName()
	}

	if !entry.Item.Empty() {
		l.spawnDroppedItemInWorld(wn, entry.Item, float32(x)+0.5, float32(y)+0.3, float32(z)+0.5, 0, 0.15, 0, 10)
	}
	if dropFrame {
		if sess == nil || sess.GameMode() != 1 {
			l.spawnDroppedItemInWorld(wn, item.Stack{ID: itemItemFrame, Count: 1}, float32(x)+0.5, float32(y)+0.3, float32(z)+0.5, 0, 0.15, 0, 10)
		}
		l.broadcastInWorldNear(w, float32(x)+0.5, float32(z)+0.5, 48,
			packet.PlaySound("block.itemframe.break", float32(x)+0.5, float32(y)+0.5, float32(z)+0.5, 1, 1))
	} else if ok {
		l.broadcastInWorld(w, packet.BlockEntityData(x, y, z, encodeItemFrameNBT(x, y, z, itemFrameEntry{})))
		if !entry.Item.Empty() {
			l.broadcastInWorldNear(w, float32(x)+0.5, float32(z)+0.5, 48,
				packet.PlaySound("block.itemframe.remove_item", float32(x)+0.5, float32(y)+0.5, float32(z)+0.5, 1, 1))
		}
	}
}

var _ = math.Abs
