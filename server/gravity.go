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
	ccentity "ControCarro/entity"
	"math"
	"sync/atomic"
	"time"

	"ControCarro/packet"
	"ControCarro/world"
)

const (
	fallingBaseEntityID = 200000

	fallGravity  = 0.04
	fallTerminal = 0.4

	maxFallingBlocks = 256
)

type fallingBlock struct {
	EntityID int32

	BlockID int32
	Meta    int32

	X, Y, Z float32
	VelY    float32
}

func (l *Engine) startFall(x, y, z, blockID, meta int32) {
	if l.fallingCount() >= maxFallingBlocks {
		return
	}

	rt := l.rtState()
	entityID := atomic.AddInt32(&rt.nextFallingID, 1)

	fx := float32(x) + 0.5
	fy := float32(y)
	fz := float32(z) + 0.5

	world.Default.SetBlock(x, y, z, world.BlockAir, 0)

	l.settleAttachmentsAround(x, y, z)
	l.settleFarmingAround(x, y, z)

	rt.fallingMu.Lock()
	rt.falling[entityID] = &fallingBlock{
		EntityID: entityID,
		BlockID:  blockID,
		Meta:     meta,
		X:        fx,
		Y:        fy,
		Z:        fz,
	}
	rt.fallingMu.Unlock()
	if l.entities != nil {
		l.entities.RegisterFixed(ccentity.Entity{ID: entityID, Kind: ccentity.KindFallingBlock, Position: ccentity.Vec3{X: fx, Y: fy, Z: fz}})
	}

	l.broadcastInWorld(world.Default,
		packet.UpdateBlock(x, y, z, world.BlockAir, 0),
		packet.AddFallingBlock(entityID, blockID, meta, fx, fy, fz, 0),
	)
}

func (l *Engine) updateFallingBlocks() {
	type landed struct {
		eid           int32
		x, y, z       int32
		blockID, meta int32
	}

	type moved struct {
		eid     int32
		x, y, z float32
	}

	var landings []landed
	var updates []moved
	rt := l.rtState()

	rt.fallingMu.Lock()

	for eid, f := range rt.falling {
		f.VelY -= fallGravity

		if f.VelY < -fallTerminal {
			f.VelY = -fallTerminal
		}

		newY := f.Y + f.VelY

		bx := int32(math.Floor(float64(f.X)))
		bz := int32(math.Floor(float64(f.Z)))
		below := int32(math.Floor(float64(newY)))

		if below < 1 || !block.Replaceable(world.Default.GetBlock(bx, below, bz)) {

			restY := below + 1

			landings = append(landings, landed{eid, bx, restY, bz, f.BlockID, f.Meta})
			delete(rt.falling, eid)

			continue
		}

		f.Y = newY

		updates = append(updates, moved{eid, f.X, f.Y, f.Z})
	}

	rt.fallingMu.Unlock()

	for _, u := range updates {
		if l.entities != nil {
			l.entities.Update(u.eid, func(e *ccentity.Entity) { e.Position = ccentity.Vec3{X: u.x, Y: u.y, Z: u.z} })
		}
		l.broadcastInWorld(world.Default, packet.MoveEntity(u.eid, u.x, u.y, u.z))
	}

	for _, land := range landings {
		if l.entities != nil {
			_, _ = l.entities.Remove(land.eid)
		}
		world.Default.SetBlock(land.x, land.y, land.z, land.blockID, land.meta)

		l.broadcastInWorld(world.Default,
			packet.RemoveEntity(land.eid),
			packet.UpdateBlock(land.x, land.y, land.z, land.blockID, land.meta),
		)

		l.settleAround(land.x, land.y, land.z)
	}
}

func (l *Engine) settleGravity(x, y, z int32) {
	for cy := y; cy < world.Height-1; cy++ {
		id := world.Default.GetBlock(x, cy, z)

		if id == world.BlockAir {
			continue
		}

		if !block.HasGravity(id) {

			return
		}

		if !block.Replaceable(world.Default.GetBlock(x, cy-1, z)) {
			continue
		}

		l.startFall(x, cy, z, id, world.Default.GetMeta(x, cy, z))
	}
}

func (l *Engine) settleAround(x, y, z int32) {
	l.settleAttachmentsAround(x, y, z)
	l.settleFarmingAround(x, y, z)
	scheduleFluidAround(x, y, z)
	l.settleGravity(x, y, z)

	l.settleGravity(x+1, y, z)
	l.settleGravity(x-1, y, z)
	l.settleGravity(x, y, z+1)
	l.settleGravity(x, y, z-1)
}

func (l *Engine) gcFallingBlocks(now time.Time) {
	var stuck []int32
	rt := l.rtState()

	rt.fallingMu.Lock()

	for eid, f := range rt.falling {
		if f.Y < 0 || f.Y > float32(world.Height) {
			stuck = append(stuck, eid)
			delete(rt.falling, eid)
		}
	}

	rt.fallingMu.Unlock()

	for _, eid := range stuck {
		if l.entities != nil {
			_, _ = l.entities.Remove(eid)
		}
		l.broadcast(packet.RemoveEntity(eid))
	}
}
