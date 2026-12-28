//   _____            _             _____
//  / ____|          | |           / ____|
// | |     ___  _ __ | |_ _ __ ___| |     __ _ _ __ _ __ ___
// | |    / _ \| '_ \| __| '__/ _ \ |    / _` | '__| '__/ _ \
// | |___| (_) | | | | |_| | | (_) | |___| (_| | |  | | | (_) |
//  \_____\___/|_| |_|\__|_|  \___/ \_____\__,_|_|  |_|  \___/
// author: vk.com/kamacyta

package world

import "ControCarro/item"

type ContainerChange struct{ X, Y, Z int32 }

func hopperTarget(x, y, z, face int32) (int32, int32, int32) {
	switch face {
	case 2:
		return x, y, z - 1
	case 3:
		return x, y, z + 1
	case 4:
		return x - 1, y, z
	case 5:
		return x + 1, y, z
	default:
		return x, y - 1, z
	}
}

func movableSlot(id, slot int32, incoming bool, fromAbove bool) bool {
	switch id {
	case BlockFurnace, BlockFurnaceLit:
		if incoming {
			if fromAbove {
				return slot == FurnaceSlotInput
			}
			return slot == FurnaceSlotFuel
		}
		return slot == FurnaceSlotOutput
	case BlockBrewingStand:
		if incoming {
			if fromAbove {
				return slot == 0
			}
			return slot >= 1 && slot <= 3
		}
		return slot >= 1 && slot <= 3
	}
	return true
}

func (w *World) MoveOneBetweenContainers(sx, sy, sz, dx, dy, dz int32, fromAbove bool) bool {
	if sx == dx && sy == dy && sz == dz {
		return false
	}
	sid := w.GetBlock(sx, sy, sz)
	did := w.GetBlock(dx, dy, dz)
	src := w.slotsAt(sx, sy, sz, sid)
	dst := w.slotsAt(dx, dy, dz, did)
	if len(src) == 0 || len(dst) == 0 {
		return false
	}
	for i, st := range src {
		if st.Empty() || !movableSlot(sid, int32(i), false, fromAbove) {
			continue
		}
		for j := range dst {
			if !movableSlot(did, int32(j), true, fromAbove) {
				continue
			}
			d := dst[j]
			if !d.Empty() && (d.ID != st.ID || d.Damage != st.Damage || d.Tag != st.Tag || d.Count >= item.MaxStackForDamage(d.ID, d.Damage)) {
				continue
			}
			if d.Empty() {
				d = st
				d.Count = 0
			}
			d.Count++
			if !w.setSlotAt(dx, dy, dz, did, int32(j), d) {
				continue
			}
			st.Count--
			if st.Count <= 0 {
				st = item.Stack{}
			}
			w.setSlotAt(sx, sy, sz, sid, int32(i), st)
			return true
		}
	}
	return false
}

func MoveOneBetweenContainers(sx, sy, sz, dx, dy, dz int32, fromAbove bool) bool {
	return Default.MoveOneBetweenContainers(sx, sy, sz, dx, dy, dz, fromAbove)
}

func (w *World) slotsAt(x, y, z, id int32) []item.Stack {
	switch id {
	case BlockChest, BlockTrappedChest:
		return w.DoubleChestContents(x, y, z)
	case BlockFurnace, BlockFurnaceLit:
		snap := w.FurnaceContents(x, y, z)
		return snap[:]
	default:
		return w.ContainerContents(x, y, z, id)
	}
}

func (w *World) setSlotAt(x, y, z, id, slot int32, s item.Stack) bool {
	switch id {
	case BlockChest, BlockTrappedChest:
		if slot < 0 || slot >= int32(len(w.DoubleChestContents(x, y, z))) {
			return false
		}
		px, py, pz, pslot := w.DoubleChestSlot(x, y, z, slot)
		w.SetChestSlot(px, py, pz, pslot, s)
		return true
	case BlockFurnace, BlockFurnaceLit:
		if slot < 0 || slot >= FurnaceSize {
			return false
		}
		w.SetFurnaceSlot(x, y, z, slot, s)
		return true
	default:
		return w.SetContainerSlot(x, y, z, id, slot, s)
	}
}

func (w *World) TickHoppers(tick int64) []ContainerChange {
	return w.TickHoppersFiltered(tick, nil)
}

func (w *World) TickHoppersFiltered(tick int64, skip func(x, y, z int32) bool) []ContainerChange {
	if tick%8 != 0 {
		return nil
	}
	records := w.containerRecords()
	seen := map[[3]int32]bool{}
	var changes []ContainerChange
	for _, r := range records {
		if r.State.BlockID != BlockHopper || r.State.Powered || w.GetBlock(r.X, r.Y, r.Z) != BlockHopper {
			continue
		}
		x, y, z := r.X, r.Y, r.Z
		if skip != nil && skip(x, y, z) {
			continue
		}

		current, exists := w.ContainerSnapshot(x, y, z)
		if !exists {
			continue
		}
		if current.Cooldown > 0 {
			remaining := current.Cooldown - 8
			w.setHopperCooldown(x, y, z, remaining)
			if remaining > 0 {
				continue
			}
		}
		dx, dy, dz := hopperTarget(x, y, z, w.GetMeta(x, y, z))
		if (skip == nil || !skip(dx, dy, dz)) && w.MoveOneBetweenContainers(x, y, z, dx, dy, dz, dy < y) {
			seen[[3]int32{x, y, z}] = true
			seen[[3]int32{dx, dy, dz}] = true
			w.setHopperCooldown(x, y, z, 8)
			if w.GetBlock(dx, dy, dz) == BlockHopper {
				w.setHopperCooldown(dx, dy, dz, 8)
			}
			continue
		}
		if (skip == nil || !skip(x, y+1, z)) && w.MoveOneBetweenContainers(x, y+1, z, x, y, z, true) {
			seen[[3]int32{x, y, z}] = true
			seen[[3]int32{x, y + 1, z}] = true
			w.setHopperCooldown(x, y, z, 8)
		}
	}
	for p := range seen {
		changes = append(changes, ContainerChange{p[0], p[1], p[2]})
	}
	return changes
}

func TickHoppers(tick int64) []ContainerChange {
	return Default.TickHoppers(tick)
}

func TickHoppersFiltered(tick int64, skip func(x, y, z int32) bool) []ContainerChange {
	return Default.TickHoppersFiltered(tick, skip)
}

func (w *World) setHopperCooldown(x, y, z int32, value int32) {
	ts := w.ensureTiles()
	ts.containersMu.Lock()
	if c := ts.containers[[3]int32{x, y, z}]; c != nil && c.BlockID == BlockHopper {
		if value < 0 {
			value = 0
		}
		c.Cooldown = value
	}
	ts.containersMu.Unlock()
}
