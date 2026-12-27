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
	"sync"
	"sync/atomic"

	"ControCarro/block"
	"ControCarro/item"
	"ControCarro/packet"
	"ControCarro/protocol"
	"ControCarro/world"
)

const (
	itemBoat       int32 = 333
	entityTypeBoat int32 = 90

	boatSeatOffsetY float32 = 1.0
)

type vehicleEntity struct {
	EntityID  int64
	Type      int32
	WoodMeta  int32
	WorldName string
	X, Y, Z   float32
	Yaw       float32
	RiderID   int64
}

type vehicleStore struct {
	mu    sync.RWMutex
	items map[int64]*vehicleEntity
}

func newVehicleStore() *vehicleStore {
	return &vehicleStore{items: make(map[int64]*vehicleEntity)}
}

func (l *Engine) vehicleRegistry() *vehicleStore {
	if l.vehicles == nil {
		l.vehicles = newVehicleStore()
	}
	return l.vehicles
}

func (l *Engine) handlePlaceVehicle(sess *Session, itemID, itemMeta, x, y, z, face int32) bool {
	if itemID != itemBoat {
		return false
	}
	w := l.worldOf(sess)
	clicked := w.GetBlock(x, y, z)
	dx, dy, dz := faceOffset(face)
	px, py, pz := x+dx, y+dy, z+dz
	if py <= 0 || py >= world.Height {
		return false
	}

	var sx, sy, sz float32
	if block.IsFluid(clicked) {
		sx, sy, sz = float32(x)+0.5, float32(y)+0.85, float32(z)+0.5
	} else {
		if block.IsFluid(w.GetBlock(px, py, pz)) {
			sx, sy, sz = float32(px)+0.5, float32(py)+0.85, float32(pz)+0.5
		} else {
			sx, sy, sz = float32(px)+0.5, float32(py)+0.15, float32(pz)+0.5
		}
	}

	if sess.GameMode() != 1 && !l.consumeHeldItem(sess, itemID, itemMeta, 1) {
		return false
	}

	eid := atomic.AddInt64(&l.nextEID, 1) + 500000
	yaw, _ := sess.Rotation()
	boatYaw := yaw - 90
	v := &vehicleEntity{
		EntityID:  eid,
		Type:      entityTypeBoat,
		WoodMeta:  itemMeta,
		WorldName: sess.WorldName(),
		X:         sx,
		Y:         sy,
		Z:         sz,
		Yaw:       boatYaw,
	}

	reg := l.vehicleRegistry()
	reg.mu.Lock()
	reg.items[eid] = v
	reg.mu.Unlock()

	l.broadcastWorld(v.WorldName, packet.AddBoat(int32(eid), itemMeta, sx, sy, sz, boatYaw))
	return true
}

func (l *Engine) sendExistingVehicles(sess *Session) {
	if sess == nil || sess.isClosed() || l.vehicles == nil {
		return
	}
	wn := sess.WorldName()
	l.vehicles.mu.RLock()
	var pkts [][]byte
	for _, v := range l.vehicles.items {
		if v.WorldName == wn {
			pkts = append(pkts, packet.AddBoat(int32(v.EntityID), v.WoodMeta, v.X, v.Y, v.Z, v.Yaw))
		}
	}
	l.vehicles.mu.RUnlock()
	if len(pkts) > 0 {
		l.sendPackets(sess, pkts...)
	}
}

func (l *Engine) dismountSessionVehicle(sess *Session, teleportOut bool) {
	if sess == nil || l.vehicles == nil {
		return
	}
	sess.mu.Lock()
	vid := sess.ridingEntityID
	sess.ridingEntityID = 0
	sess.mu.Unlock()
	if vid == 0 {
		return
	}

	reg := l.vehicleRegistry()
	reg.mu.Lock()
	v, ok := reg.items[vid]
	var wn string
	var vx, vy, vz float32
	if ok {
		if v.RiderID == sess.EntityID {
			v.RiderID = 0
		}
		wn = v.WorldName
		vx, vy, vz = v.X, v.Y, v.Z
	}
	reg.mu.Unlock()

	if wn == "" {
		wn = sess.WorldName()
	}
	l.broadcastWorld(wn,
		packet.SetEntityLink(vid, sess.EntityID, packet.EntityLinkRemove),
		packet.RiderSeatMetadata(sess.EntityID, false, 0, 0, 0),
	)
	if teleportOut && ok && !sess.isClosed() {
		l.teleportSession(sess, vx, vy+0.7, vz)
	}
}

func (l *Engine) handleVehicleInteract(sess *Session, targetEID int64, isAttack bool) bool {
	if l.vehicles == nil {
		return false
	}
	reg := l.vehicleRegistry()
	reg.mu.Lock()
	v, ok := reg.items[targetEID]
	if !ok {
		reg.mu.Unlock()
		return false
	}

	if isAttack {
		delete(reg.items, targetEID)
		rider := v.RiderID
		wn := v.WorldName
		dropMeta := v.WoodMeta
		vx, vy, vz := v.X, v.Y, v.Z
		reg.mu.Unlock()

		if rider != 0 {
			if rs := l.sessions.byEntityID(rider); rs != nil {
				rs.mu.Lock()
				rs.ridingEntityID = 0
				rs.mu.Unlock()
				l.broadcastWorld(wn,
					packet.SetEntityLink(targetEID, rider, packet.EntityLinkRemove),
					packet.RiderSeatMetadata(rider, false, 0, 0, 0),
				)
				if !rs.isClosed() {
					l.teleportSession(rs, vx, vy+0.7, vz)
				}
			}
		}
		l.broadcastWorld(wn, packet.RemoveEntity(int32(targetEID)))
		if sess.GameMode() != 1 {
			l.spawnDroppedItemInWorld(wn, item.Stack{ID: itemBoat, Damage: dropMeta, Count: 1}, vx, vy+0.2, vz, 0, 0.15, 0, 10)
		}
		return true
	}

	if v.RiderID == sess.EntityID {
		v.RiderID = 0
		wn := v.WorldName
		vx, vy, vz := v.X, v.Y, v.Z
		reg.mu.Unlock()
		sess.mu.Lock()
		sess.ridingEntityID = 0
		sess.mu.Unlock()
		l.broadcastWorld(wn,
			packet.SetEntityLink(targetEID, sess.EntityID, packet.EntityLinkRemove),
			packet.RiderSeatMetadata(sess.EntityID, false, 0, 0, 0),
		)
		l.teleportSession(sess, vx, vy+0.7, vz)
		return true
	}
	if v.RiderID == 0 {
		v.RiderID = sess.EntityID
		wn := v.WorldName
		vx, vy, vz := v.X, v.Y, v.Z
		reg.mu.Unlock()
		sess.mu.Lock()
		sess.ridingEntityID = targetEID
		sess.mu.Unlock()
		yaw, pitch := sess.Rotation()
		sess.setPosition(vx, vy+0.5, vz, yaw, pitch)
		sess.resetFall(vy + 0.5)
		sess.lockMovementTo(vx, vy+0.5, vz)
		l.broadcastWorld(wn,
			packet.RiderSeatMetadata(sess.EntityID, true, 0, boatSeatOffsetY, 0),
			packet.SetEntityLink(targetEID, sess.EntityID, packet.EntityLinkRider),
		)
		return true
	}
	reg.mu.Unlock()
	return true
}

func (l *Engine) handlePlayerInput(sess *Session, packetData []byte) {
	if len(packetData) < 10 || l.vehicles == nil {
		return
	}
	stream := protocol.NewReader(packetData[1:])
	moveX := stream.LFloat()
	moveY := stream.LFloat()
	_ = stream.Byte()
	sneaking := stream.Byte() != 0
	if stream.Err() != nil {
		return
	}

	sess.mu.Lock()
	vid := sess.ridingEntityID
	sess.mu.Unlock()
	if vid == 0 {
		return
	}

	if sneaking {
		l.dismountSessionVehicle(sess, true)
		return
	}
	if math.Abs(float64(moveX)) < 0.05 && math.Abs(float64(moveY)) < 0.05 {
		return
	}

	reg := l.vehicleRegistry()
	reg.mu.Lock()
	v, ok := reg.items[vid]
	if !ok || v.RiderID != sess.EntityID {
		reg.mu.Unlock()
		return
	}
	yaw, pitch := sess.Rotation()
	rad := float64(yaw) * math.Pi / 180.0
	speed := float32(0.34)
	nx := v.X + float32(-math.Sin(rad))*moveY*speed + float32(math.Cos(rad))*moveX*speed*0.45
	nz := v.Z + float32(math.Cos(rad))*moveY*speed + float32(math.Sin(rad))*moveX*speed*0.45
	ny := v.Y

	w := l.worldOf(sess)
	bx := int32(math.Floor(float64(nx)))
	by := int32(math.Floor(float64(ny)))
	bz := int32(math.Floor(float64(nz)))

	head := w.GetBlock(bx, by, bz)
	if block.FullCubeCollision(head, w.GetMeta(bx, by, bz)) {
		reg.mu.Unlock()
		return
	}

	if block.IsWater(head) {
		if block.IsWater(w.GetBlock(bx, by+1, bz)) {
			ny = float32(by+1) + 0.85
		} else {
			ny = float32(by) + 0.85
		}
	} else if below := w.GetBlock(bx, by-1, bz); block.IsWater(below) {
		ny = float32(by-1) + 0.85
	} else if below == world.BlockAir && by > 1 {
		ny -= 0.2
	}

	boatYaw := yaw - 90
	v.X, v.Y, v.Z, v.Yaw = nx, ny, nz, boatYaw
	wn := v.WorldName
	reg.mu.Unlock()

	sess.setPosition(nx, ny+0.5, nz, yaw, pitch)
	sess.resetFall(ny + 0.5)
	sess.lockMovementTo(nx, ny+0.5, nz)

	cx, cz := chunkCoord(nx), chunkCoord(nz)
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

	l.broadcastWorld(wn, packet.MoveEntityRotation(int32(vid), nx, ny, nz, boatYaw, 0, true))
}
