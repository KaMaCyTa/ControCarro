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
	blockNoteBlock        int32 = 25
	blockRedstoneWire     int32 = 55
	blockRedstoneTorchOff int32 = 75
	blockRedstoneTorchOn  int32 = 76
	blockRepeaterOff      int32 = 93
	blockRepeaterOn       int32 = 94
	blockRedstoneLampOff  int32 = 123
	blockRedstoneLampOn   int32 = 124
	blockDaylightSensor   int32 = 151
	blockRedstoneBlock    int32 = 152
)

var cardinalOffsets6 = [6][3]int32{
	{1, 0, 0}, {-1, 0, 0}, {0, 1, 0}, {0, -1, 0}, {0, 0, 1}, {0, 0, -1},
}

func repeaterBackOffset(dir int32) (int32, int32) {
	switch dir & 3 {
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

func repeaterFrontOffset(dir int32) (int32, int32) {
	bx, bz := repeaterBackOffset(dir)
	return -bx, -bz
}

func (l *Engine) directPowerAt(x, y, z int32) int32 {
	if y <= 0 || y >= world.Height {
		return 0
	}
	id := world.Default.GetBlock(x, y, z)
	meta := world.Default.GetMeta(x, y, z)
	switch id {
	case blockRedstoneBlock, blockRedstoneTorchOn:
		return 15
	case blockDaylightSensor:
		if world.Time()%24000 < 12000 && !l.isRaining() {
			return 15
		}
		return 0
	case IDTrappedChestBlock:
		if l.chestViewerCount(x, y, z, nil) > 0 {
			return 15
		}
		return 0
	}
	if block.IsPoweredMeta(id, meta) {
		return 15
	}
	return 0
}

func (l *Engine) repeaterOutputInto(rx, ry, rz, targetX, targetY, targetZ int32) bool {
	if ry != targetY {
		return false
	}
	if world.Default.GetBlock(rx, ry, rz) != blockRepeaterOn {
		return false
	}
	fx, fz := repeaterFrontOffset(world.Default.GetMeta(rx, ry, rz))
	return rx+fx == targetX && rz+fz == targetZ
}

func (l *Engine) blockReceivesPower(x, y, z int32) int32 {
	return l.blockReceivesPowerExcept(x, y, z, x, y, z)
}

func (l *Engine) blockReceivesPowerExcept(x, y, z, ignoreX, ignoreY, ignoreZ int32) int32 {
	best := int32(0)
	for _, o := range cardinalOffsets6 {
		nx, ny, nz := x+o[0], y+o[1], z+o[2]
		if ny <= 0 || ny >= world.Height {
			continue
		}
		if nx == ignoreX && ny == ignoreY && nz == ignoreZ {
			continue
		}
		nid := world.Default.GetBlock(nx, ny, nz)
		nmeta := world.Default.GetMeta(nx, ny, nz)
		if p := l.directPowerAt(nx, ny, nz); p > best {
			best = p
		}
		if nid == blockRedstoneWire && nmeta > best {
			best = nmeta
		}
		if l.repeaterOutputInto(nx, ny, nz, x, y, z) {
			return 15
		}

		if block.SolidSupport(nid) {
			for _, o2 := range cardinalOffsets6 {
				sx, sy, sz := nx+o2[0], ny+o2[1], nz+o2[2]
				if (sx == x && sy == y && sz == z) || (sx == ignoreX && sy == ignoreY && sz == ignoreZ) {
					continue
				}
				if l.directPowerAt(sx, sy, sz) > 0 || l.repeaterOutputInto(sx, sy, sz, nx, ny, nz) {
					if 15 > best {
						best = 15
					}
					break
				}
			}
		}
	}
	return best
}

func (l *Engine) wireSourcePower(x, y, z int32) int32 {
	best := int32(0)
	for _, o := range cardinalOffsets6 {
		nx, ny, nz := x+o[0], y+o[1], z+o[2]
		if ny <= 0 || ny >= world.Height {
			continue
		}
		if p := l.directPowerAt(nx, ny, nz); p > best {
			best = p
		}
		if l.repeaterOutputInto(nx, ny, nz, x, y, z) {
			return 15
		}
	}
	return best
}

func (l *Engine) torchAttachedBlock(x, y, z, meta int32) (int32, int32, int32) {
	switch meta & 7 {
	case 1:
		return x - 1, y, z
	case 2:
		return x + 1, y, z
	case 3:
		return x, y, z - 1
	case 4:
		return x, y, z + 1
	default:
		return x, y - 1, z
	}
}

func (l *Engine) propagateRedstone(ox, oy, oz int32) {

	wires := make(map[[3]int32]int32, 32)
	queue := make([][3]int32, 0, 32)
	pushWire := func(x, y, z int32) {
		if y <= 0 || y >= world.Height || len(wires) >= 256 {
			return
		}
		key := [3]int32{x, y, z}
		if _, seen := wires[key]; seen {
			return
		}
		if world.Default.GetBlock(x, y, z) == blockRedstoneWire {
			wires[key] = 0
			queue = append(queue, key)
		}
	}
	pushWire(ox, oy, oz)
	for _, o := range cardinalOffsets6 {
		pushWire(ox+o[0], oy+o[1], oz+o[2])
		pushWire(ox+o[0], oy+o[1]+1, oz+o[2])
		pushWire(ox+o[0], oy+o[1]-1, oz+o[2])
	}
	for head := 0; head < len(queue); head++ {
		p := queue[head]
		for _, d := range [4][2]int32{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
			pushWire(p[0]+d[0], p[1], p[2]+d[1])
			pushWire(p[0]+d[0], p[1]+1, p[2]+d[1])
			pushWire(p[0]+d[0], p[1]-1, p[2]+d[1])
		}
	}

	relax := make([][3]int32, 0, len(wires))
	for p := range wires {
		if src := l.wireSourcePower(p[0], p[1], p[2]); src > 0 {
			wires[p] = src
			relax = append(relax, p)
		}
	}
	for head := 0; head < len(relax); head++ {
		p := relax[head]
		nextPow := wires[p] - 1
		if nextPow <= 0 {
			continue
		}
		for _, d := range [4][2]int32{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
			for _, dy := range [3]int32{0, 1, -1} {
				np := [3]int32{p[0] + d[0], p[1] + dy, p[2] + d[1]}
				if cur, ok := wires[np]; ok && nextPow > cur {
					wires[np] = nextPow
					relax = append(relax, np)
				}
			}
		}
	}

	affected := make(map[[3]int32]bool, len(wires)*3+16)
	markAround := func(x, y, z int32) {
		affected[[3]int32{x, y, z}] = true
		for _, o := range cardinalOffsets6 {
			nx, ny, nz := x+o[0], y+o[1], z+o[2]
			affected[[3]int32{nx, ny, nz}] = true
			if ny > 0 && ny < world.Height && block.SolidSupport(world.Default.GetBlock(nx, ny, nz)) {
				for _, o2 := range cardinalOffsets6 {
					affected[[3]int32{nx + o2[0], ny + o2[1], nz + o2[2]}] = true
				}
			}
		}
	}
	markAround(ox, oy, oz)
	for p, pow := range wires {
		if world.Default.GetMeta(p[0], p[1], p[2]) != pow {
			world.Default.SetBlock(p[0], p[1], p[2], blockRedstoneWire, pow)
			l.broadcastNear(float32(p[0])+0.5, float32(p[2])+0.5, 96, packet.UpdateBlock(p[0], p[1], p[2], blockRedstoneWire, pow))
		}
		markAround(p[0], p[1], p[2])
	}

	for p := range affected {
		l.updateRedstoneBlock(p[0], p[1], p[2])
	}
}

func (l *Engine) updateRedstoneBlock(x, y, z int32) {
	if y <= 0 || y >= world.Height {
		return
	}
	id := world.Default.GetBlock(x, y, z)
	meta := world.Default.GetMeta(x, y, z)
	powered := l.blockReceivesPower(x, y, z) > 0

	switch {
	case id == blockRedstoneLampOff && powered:
		world.Default.SetBlock(x, y, z, blockRedstoneLampOn, 0)
		l.broadcastNear(float32(x)+0.5, float32(z)+0.5, 96, packet.UpdateBlock(x, y, z, blockRedstoneLampOn, 0))
	case id == blockRedstoneLampOn && !powered:
		world.Default.SetBlock(x, y, z, blockRedstoneLampOff, 0)
		l.broadcastNear(float32(x)+0.5, float32(z)+0.5, 96, packet.UpdateBlock(x, y, z, blockRedstoneLampOff, 0))
	case id == blockTNT && powered:
		l.igniteTNT(x, y, z, tntFuseTicks)
	case id == block.IronDoor || block.IsWoodenDoor(id):
		if meta&0x08 != 0 {
			y--
			if y <= 0 || world.Default.GetBlock(x, y, z) != id {
				return
			}
			meta = world.Default.GetMeta(x, y, z)
		}
		open := meta&0x04 != 0
		if open != powered {
			nextMeta := meta ^ 0x04
			world.Default.SetBlock(x, y, z, id, nextMeta)
			l.broadcastNear(float32(x)+0.5, float32(z)+0.5, 96,
				packet.UpdateBlock(x, y, z, id, nextMeta),
				packet.LevelEvent(packet.LevelEventSoundDoor, float32(x)+0.5, float32(y)+0.5, float32(z)+0.5, 0))
		}
	case id == block.IronTrapdoor || id == block.WoodenTrapdoor:
		open := meta&0x08 != 0
		if open != powered {
			nextMeta := meta ^ 0x08
			world.Default.SetBlock(x, y, z, id, nextMeta)
			l.broadcastNear(float32(x)+0.5, float32(z)+0.5, 96,
				packet.UpdateBlock(x, y, z, id, nextMeta),
				packet.LevelEvent(packet.LevelEventSoundDoor, float32(x)+0.5, float32(y)+0.5, float32(z)+0.5, 0))
		}
	case block.IsFenceGate(id):
		open := meta&0x04 != 0
		if open != powered {
			nextMeta := meta ^ 0x04
			world.Default.SetBlock(x, y, z, id, nextMeta)
			l.broadcastNear(float32(x)+0.5, float32(z)+0.5, 96,
				packet.UpdateBlock(x, y, z, id, nextMeta),
				packet.LevelEvent(packet.LevelEventSoundDoor, float32(x)+0.5, float32(y)+0.5, float32(z)+0.5, 0))
		}
	case id == blockRepeaterOff || id == blockRepeaterOn:
		bx, bz := repeaterBackOffset(meta)
		inX, inZ := x+bx, z+bz
		inputOn := l.directPowerAt(inX, y, inZ) > 0 ||
			(world.Default.GetBlock(inX, y, inZ) == blockRedstoneWire && world.Default.GetMeta(inX, y, inZ) > 0) ||
			l.repeaterOutputInto(inX, y, inZ, x, y, z)
		isLit := id == blockRepeaterOn
		if inputOn != isLit {
			delay := int64(1+((meta>>2)&3)) * 2
			want := int32(0)
			if inputOn {
				want = 1
			}
			world.Default.ScheduleTick(world.ScheduledRedstone, [3]int32{x, y, z}, want, delay)
		}
	case id == blockRedstoneTorchOn || id == blockRedstoneTorchOff:
		ax, ay, az := l.torchAttachedBlock(x, y, z, meta)
		attachedPowered := l.blockReceivesPowerExcept(ax, ay, az, x, y, z) > 0
		shouldBeLit := !attachedPowered
		isLit := id == blockRedstoneTorchOn
		if shouldBeLit != isLit {
			want := int32(0)
			if shouldBeLit {
				want = 1
			}
			world.Default.ScheduleTick(world.ScheduledRedstone, [3]int32{x, y, z}, want, 2)
		}
	case id == blockNoteBlock:
		rt := l.rtState()
		rt.redstoneMu.Lock()
		if rt.notePowered == nil {
			rt.notePowered = make(map[[3]int32]bool)
		}
		was := rt.notePowered[[3]int32{x, y, z}]
		rt.notePowered[[3]int32{x, y, z}] = powered
		rt.redstoneMu.Unlock()
		if powered && !was {
			l.playNoteBlock(x, y, z)
		}
	}
}

func (l *Engine) tickRedstone(events []world.ScheduledTick) {
	for _, ev := range events {
		if ev.Kind != world.ScheduledRedstone {
			continue
		}
		x, y, z := ev.Pos[0], ev.Pos[1], ev.Pos[2]
		id := world.Default.GetBlock(x, y, z)
		meta := world.Default.GetMeta(x, y, z)
		switch id {
		case blockRepeaterOff, blockRepeaterOn:
			nextID := blockRepeaterOff
			if ev.Data != 0 {
				nextID = blockRepeaterOn
			}
			if nextID != id {
				world.Default.SetBlock(x, y, z, nextID, meta)
				l.broadcastNear(float32(x)+0.5, float32(z)+0.5, 96, packet.UpdateBlock(x, y, z, nextID, meta))
				fx, fz := repeaterFrontOffset(meta)
				l.propagateRedstone(x+fx, y, z+fz)
			}
		case blockRedstoneTorchOff, blockRedstoneTorchOn:
			nextID := blockRedstoneTorchOff
			if ev.Data != 0 {
				nextID = blockRedstoneTorchOn
			}
			if nextID != id {
				world.Default.SetBlock(x, y, z, nextID, meta)
				l.broadcastNear(float32(x)+0.5, float32(z)+0.5, 96, packet.UpdateBlock(x, y, z, nextID, meta))
				l.propagateRedstone(x, y, z)
			}
		}
	}
}

func (l *Engine) interactRepeater(sess *Session, x, y, z int32) {
	id := world.Default.GetBlock(x, y, z)
	if id != blockRepeaterOff && id != blockRepeaterOn {
		return
	}
	meta := world.Default.GetMeta(x, y, z)
	dir := meta & 3
	delay := ((meta >> 2) + 1) & 3
	nextMeta := dir | (delay << 2)
	world.Default.SetBlock(x, y, z, id, nextMeta)
	l.broadcastNear(float32(x)+0.5, float32(z)+0.5, 96,
		packet.UpdateBlock(x, y, z, id, nextMeta),
		packet.LevelEvent(packet.LevelEventSoundClick, float32(x)+0.5, float32(y)+0.5, float32(z)+0.5, 0),
	)
}

func (l *Engine) interactNoteBlock(sess *Session, x, y, z int32) {
	if world.Default.GetBlock(x, y, z) != blockNoteBlock {
		return
	}
	rt := l.rtState()
	rt.redstoneMu.Lock()
	if rt.notePitch == nil {
		rt.notePitch = make(map[[3]int32]int32)
	}
	pitch := (rt.notePitch[[3]int32{x, y, z}] + 1) % 25
	rt.notePitch[[3]int32{x, y, z}] = pitch
	rt.redstoneMu.Unlock()
	l.playNoteBlock(x, y, z)
}

func (l *Engine) playNoteBlock(x, y, z int32) {
	if world.Default.GetBlock(x, y+1, z) != 0 {
		return
	}
	rt := l.rtState()
	rt.redstoneMu.Lock()
	pitch := rt.notePitch[[3]int32{x, y, z}]
	rt.redstoneMu.Unlock()
	instrument := int32(0)
	switch world.Default.GetBlock(x, y-1, z) {
	case 1, 4, 49:
		instrument = 1
	case 12, 13:
		instrument = 2
	case 20, 102:
		instrument = 3
	case 5, 17, 162:
		instrument = 4
	}
	l.broadcastNear(float32(x)+0.5, float32(z)+0.5, 48,
		packet.BlockEvent(x, y, z, instrument, pitch),
		packet.PlaySound("note.harp", float32(x)+0.5, float32(y)+0.5, float32(z)+0.5, 3, float32(0.5+float64(pitch)*0.06)),
	)
}
