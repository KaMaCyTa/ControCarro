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
	"ControCarro/entity"
	"ControCarro/item"
	"ControCarro/packet"
	"ControCarro/world"
	"math"
	"time"
)

func (l *Engine) busyContainerCoords() map[[3]int32]bool {
	if l.sessions == nil {
		return nil
	}
	var busy map[[3]int32]bool
	mark := func(x, y, z int32) {
		if busy == nil {
			busy = make(map[[3]int32]bool)
		}
		busy[[3]int32{x, y, z}] = true
		if isChestID(world.Default.GetBlock(x, y, z)) {
			px, py, pz := world.ChestPrimary(x, y, z)
			busy[[3]int32{px, py, pz}] = true
			if sx, sy, sz, paired := world.ChestPair(px, py, pz); paired {
				busy[[3]int32{sx, sy, sz}] = true
			}
		}
	}
	for _, s := range l.sessions.all() {
		if s == nil || s.isClosed() {
			continue
		}
		s.txMu.Lock()
		for _, tx := range s.pendingTx {
			if tx != nil && tx.state == transactionPending && tx.kind == transactionSlot && isSharedContainerTarget(tx.target) {
				mark(tx.target.x, tx.target.y, tx.target.z)
			}
		}
		s.txMu.Unlock()
	}
	return busy
}

func (l *Engine) tickAdvancedContainers(tick int64) {
	busy := l.busyContainerCoords()
	skip := func(x, y, z int32) bool {
		return busy != nil && busy[[3]int32{x, y, z}]
	}

	l.containerTxMu.Lock()
	brewChanges := world.TickBrewing()
	hopperChanges := world.TickHoppersFiltered(tick, skip)
	l.containerTxMu.Unlock()

	for _, p := range brewChanges {
		l.notifyExtraViewers(p[0], p[1], p[2])
	}
	for _, p := range hopperChanges {
		l.refreshContainerViewers(p.X, p.Y, p.Z)
	}
	if tick%8 == 0 {
		l.pickupHopperDrops(skip)
	}
	l.tickContainerPower(skip)
}

func (l *Engine) refreshContainerViewers(x, y, z int32) {
	if l.sessions == nil {
		return
	}
	for _, s := range l.sessions.all() {
		if s.Conn == nil || s.isClosed() {
			continue
		}
		if cx, cy, cz, ok := s.OpenChest(); ok && (cx == x && cy == y && cz == z || chestPairAt(cx, cy, cz, x, y, z)) {
			l.sendChestContents(s, cx, cy, cz)
		}
		if fx, fy, fz, ok := s.OpenFurnace(); ok && fx == x && fy == y && fz == z {
			l.sendFurnaceContents(s, x, y, z)
		}
	}
	l.notifyExtraViewers(x, y, z)
}

func (l *Engine) pickupHopperDrops(skip func(x, y, z int32) bool) {

	changes := map[[3]int32]bool{}
	var removed []int32
	rt := l.rtState()
	rt.dropsMu.Lock()
	for id, d := range rt.drops {
		bx := int32(math.Floor(float64(d.X)))
		by := int32(math.Floor(float64(d.Y - 0.2)))
		bz := int32(math.Floor(float64(d.Z)))
		if world.Default.GetBlock(bx, by, bz) != world.BlockHopper {
			continue
		}
		if skip != nil && skip(bx, by, bz) {
			continue
		}
		if d.X < float32(bx)+0.125 || d.X > float32(bx)+0.875 || d.Z < float32(bz)+0.125 || d.Z > float32(bz)+0.875 {
			continue
		}
		if d.Y < float32(by)+0.5 || d.Y > float32(by)+1.8 {
			continue
		}
		l.containerTxMu.Lock()
		remainder, changed := world.InsertContainerStack(bx, by, bz, world.BlockHopper, d.Item)
		l.containerTxMu.Unlock()
		if !changed {
			continue
		}
		changes[[3]int32{bx, by, bz}] = true
		if remainder.Empty() {
			delete(rt.drops, id)
			removed = append(removed, id)
		} else {
			d.Item = remainder
		}
	}
	rt.dropsMu.Unlock()
	for _, id := range removed {
		l.broadcast(packet.RemoveEntity(id))
		if l.entities != nil {
			_, _ = l.entities.Remove(id)
		}
	}
	for p := range changes {
		l.refreshContainerViewers(p[0], p[1], p[2])
	}
}

func poweredAround(x, y, z int32) bool {
	for _, o := range [][3]int32{{0, -1, 0}, {0, 1, 0}, {0, 0, -1}, {0, 0, 1}, {-1, 0, 0}, {1, 0, 0}} {
		ax, ay, az := x+o[0], y+o[1], z+o[2]
		id := world.Default.GetBlock(ax, ay, az)
		if block.IsPoweredMeta(id, world.Default.GetMeta(ax, ay, az)) {
			return true
		}
	}
	return false
}

func (l *Engine) tickContainerPower(skip func(x, y, z int32) bool) {
	for _, r := range world.ActiveContainerRecords() {
		x, y, z := r.X, r.Y, r.Z
		if world.Default.GetBlock(x, y, z) != r.State.BlockID {
			continue
		}
		powered := poweredAround(x, y, z) || l.blockReceivesPower(x, y, z) > 0
		rising := world.SetContainerPower(x, y, z, powered)
		if !rising {
			continue
		}
		if r.State.BlockID == world.BlockDispenser || r.State.BlockID == world.BlockDropper {
			if skip != nil && skip(x, y, z) {
				continue
			}
			l.ejectContainerItem(x, y, z, r.State.BlockID)
		}
	}
}

func (l *Engine) ejectContainerItem(x, y, z, blockID int32) {
	l.containerTxMu.Lock()
	state, ok := world.ContainerSnapshot(x, y, z)
	if !ok {
		l.containerTxMu.Unlock()
		return
	}
	slots := make([]int, 0, len(state.Items))
	for i, st := range state.Items {
		if !st.Empty() {
			slots = append(slots, i)
		}
	}
	if len(slots) == 0 {
		l.containerTxMu.Unlock()
		l.broadcastLevelEvent(packet.LevelEventSoundClick, float32(x)+.5, float32(y)+.5, float32(z)+.5, 0)
		return
	}
	slot := slots[int((int64(x)*734287+int64(z)*9137+int64(y)*47+world.TotalTime())%int64(len(slots))+int64(len(slots)))%len(slots)]

	mx, my, mz := float32(0), float32(0), float32(0)
	switch world.Default.GetMeta(x, y, z) & 7 {
	case 0:
		my = -1
	case 1:
		my = 1
	case 2:
		mz = -1
	case 3:
		mz = 1
	case 4:
		mx = -1
	case 5:
		mx = 1
	}
	if blockID == world.BlockDropper {
		fx, fy, fz := x+int32(mx), y+int32(my), z+int32(mz)
		if world.MoveOneBetweenContainers(x, y, z, fx, fy, fz, fy < y) {
			l.containerTxMu.Unlock()
			l.notifyExtraViewers(x, y, z)
			l.refreshContainerViewers(fx, fy, fz)
			return
		}
	}
	stack := world.EjectOne(x, y, z, blockID, slot)
	l.containerTxMu.Unlock()
	if stack.Empty() {
		return
	}
	if blockID == world.BlockDispenser && l.dispenseSpecial(stack, x, y, z, mx, my, mz) {
		l.notifyExtraViewers(x, y, z)
		return
	}
	l.spawnDroppedItem(stack, float32(x)+.5+mx*.7, float32(y)+.5+my*.7, float32(z)+.5+mz*.7, mx*.2, my*.2+.1, mz*.2, PickupDelayBlock)
	l.broadcastLevelEvent(packet.LevelEventSoundClick, float32(x)+.5, float32(y)+.5, float32(z)+.5, 0)
	l.notifyExtraViewers(x, y, z)
}

var _ = item.Stack{}

func (l *Engine) dispenseSpecial(st item.Stack, x, y, z int32, mx, my, mz float32) bool {
	fx, fy, fz := x+int32(mx), y+int32(my), z+int32(mz)
	px, py, pz := float32(x)+.5+mx*.72, float32(y)+.5+my*.72, float32(z)+.5+mz*.72
	if _, armored := item.ArmorInfoOf(st.ID); armored &&
		l.tryEquipDispensedArmor(st, fx, fy, fz) {
		return true
	}
	if st.ID == arrowItemID && l.entities != nil {
		vx, vy, vz := mx*.95, my*.95+.06, mz*.95
		managed := l.entities.Spawn(entity.KindProjectile, entity.Vec3{X: px, Y: py, Z: pz})
		arrow := &entity.Arrow{Base: entity.Base{ID: managed.ID, Kind: entity.KindProjectile, X: px, Y: py, Z: pz, VX: vx, VY: vy, VZ: vz, Alive: true}, OwnerEID: 0, Damage: 2, Spawned: time.Now()}
		rt := l.rtState()
		rt.projectilesMu.Lock()
		rt.arrows[managed.ID] = arrow
		rt.projectilesMu.Unlock()
		yaw, pitch := arrowRotation(vx, vy, vz)
		l.broadcastInWorld(world.Default, packet.AddEntity(managed.ID, arrowEntityType, px, py, pz, vx, vy, vz, yaw, pitch))
		l.broadcastSound(packet.SoundBow, px, py, pz, -1)
		return true
	}
	if l.entities != nil {
		kind := int32(0)
		switch st.ID {
		case 332:
			kind = 81
		case 344:
			kind = 82
		case 384:
			kind = 68
		case itemSplashPotion:
			kind = entitySplashPot
		}
		if kind != 0 {
			l.spawnSimpleProjectileMeta(kind, st.Damage, 0, px, py, pz, mx*.65, my*.65+.06, mz*.65)
			l.broadcastNear(px, pz, 48, throwSoundPacket(px, py-packet.EyeHeight, pz))
			return true
		}
	}
	if st.ID == block.ItemBucket {
		target := world.Default.GetBlock(fx, fy, fz)
		if fluid, ok := block.BucketFluid(st.Damage); ok && target == world.BlockAir {
			world.Default.SetBlock(fx, fy, fz, fluid, 0)
			scheduleFluid(fx, fy, fz, fluidDelay(fluid))
			scheduleFluidAround(fx, fy, fz)
			world.InsertContainerStack(x, y, z, world.BlockDispenser, item.Stack{ID: block.ItemBucket, Damage: block.BucketMetaEmpty, Count: 1})
			l.broadcastInWorld(world.Default, packet.UpdateBlock(fx, fy, fz, fluid, 0))
			return true
		}
		if st.Damage == block.BucketMetaEmpty && (target == block.WaterStill || target == block.LavaStill) {
			damage, _ := block.BucketDamageForFluid(target)
			world.Default.SetBlock(fx, fy, fz, world.BlockAir, 0)
			scheduleFluidAround(fx, fy, fz)
			world.InsertContainerStack(x, y, z, world.BlockDispenser, item.Stack{ID: block.ItemBucket, Damage: damage, Count: 1})
			l.broadcastInWorld(world.Default, packet.UpdateBlock(fx, fy, fz, world.BlockAir, 0))
			return true
		}
	}
	return false
}

func chestPairAt(cx, cy, cz, tx, ty, tz int32) bool {
	px, py, pz, ok := world.ChestPair(cx, cy, cz)
	return ok && px == tx && py == ty && pz == tz
}
