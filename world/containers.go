//   _____            _             _____
//  / ____|          | |           / ____|
// | |     ___  _ __ | |_ _ __ ___| |     __ _ _ __ _ __ ___
// | |    / _ \| '_ \| __| '__/ _ \ |    / _` | '__| '__/ _ \
// | |___| (_) | | | | |_| | | (_) | |___| (_| | |  | | | (_) |
//  \_____\___/|_| |_|\__|_|  \___/ \_____\__,_|_|  |_|  \___/
// author: vk.com/kamacyta

package world

import (
	"ControCarro/item"
)

const (
	BlockDispenser    = 23
	BlockBrewingStand = 117
	BlockEnderChest   = 130
	BlockHopper       = 154
	BlockDropper      = 125
	BlockAnvil        = 145
)

func ContainerSlots(blockID int32) int {
	switch blockID {
	case BlockHopper:
		return 5
	case BlockDispenser, BlockDropper:
		return 9
	case BlockBrewingStand:
		return 4
	}
	return 0
}

func ContainerTileName(blockID int32) string {
	switch blockID {
	case BlockHopper:
		return "Hopper"
	case BlockDispenser:
		return "Dispenser"
	case BlockDropper:
		return "Dropper"
	case BlockBrewingStand:
		return "BrewingStand"
	case BlockEnderChest:
		return "EnderChest"
	}
	return ""
}

func ContainerBlockID(tileName string) int32 {
	switch tileName {
	case "Hopper":
		return BlockHopper
	case "Dispenser":
		return BlockDispenser
	case "Dropper":
		return BlockDropper
	case "BrewingStand":
		return BlockBrewingStand
	}
	return 0
}

type ContainerState struct {
	BlockID           int32
	Items             []item.Stack
	BrewTime          int32
	Cooldown          int32
	Powered           bool
	BrewingIngredient item.Stack
}

type containerRecord struct {
	X, Y, Z int32
	State   ContainerState
}

func containerLocked(byPos map[[3]int32]*ContainerState, x, y, z int32, blockID int32) *ContainerState {
	key := [3]int32{x, y, z}
	c := byPos[key]
	if c == nil || c.BlockID != blockID {
		c = &ContainerState{BlockID: blockID, Items: make([]item.Stack, ContainerSlots(blockID))}
		byPos[key] = c
	}
	return c
}

func (w *World) ContainerEnsure(x, y, z, blockID int32) {
	if ContainerSlots(blockID) == 0 {
		return
	}
	ts := w.ensureTiles()
	ts.containersMu.Lock()
	defer ts.containersMu.Unlock()
	containerLocked(ts.containers, x, y, z, blockID)
}

func (w *World) ContainerSnapshot(x, y, z int32) (ContainerState, bool) {
	ts := w.ensureTiles()
	ts.containersMu.Lock()
	defer ts.containersMu.Unlock()
	c := ts.containers[[3]int32{x, y, z}]
	if c == nil {
		return ContainerState{}, false
	}
	copyC := *c
	copyC.Items = append([]item.Stack(nil), c.Items...)
	return copyC, true
}

func (w *World) ContainerContents(x, y, z, blockID int32) []item.Stack {
	if ContainerSlots(blockID) == 0 {
		return nil
	}
	ts := w.ensureTiles()
	ts.containersMu.Lock()
	defer ts.containersMu.Unlock()
	c := containerLocked(ts.containers, x, y, z, blockID)
	return append([]item.Stack(nil), c.Items...)
}

func (w *World) SetContainerSlot(x, y, z, blockID, slot int32, stack item.Stack) bool {
	if ContainerSlots(blockID) == 0 || slot < 0 || int(slot) >= ContainerSlots(blockID) {
		return false
	}
	ts := w.ensureTiles()
	ts.containersMu.Lock()
	defer ts.containersMu.Unlock()
	containerLocked(ts.containers, x, y, z, blockID).Items[slot] = stack
	return true
}

func (w *World) TakeContainer(x, y, z int32) []item.Stack {
	ts := w.ensureTiles()
	ts.containersMu.Lock()
	defer ts.containersMu.Unlock()
	key := [3]int32{x, y, z}
	c := ts.containers[key]
	delete(ts.containers, key)
	if c == nil {
		return nil
	}
	return append([]item.Stack(nil), c.Items...)
}

func (w *World) containerRecords() []containerRecord {
	ts := w.ensureTiles()
	ts.containersMu.Lock()
	defer ts.containersMu.Unlock()
	out := make([]containerRecord, 0, len(ts.containers))
	for p, c := range ts.containers {
		copyC := *c
		copyC.Items = append([]item.Stack(nil), c.Items...)
		out = append(out, containerRecord{p[0], p[1], p[2], copyC})
	}
	return out
}

func (w *World) restoreContainers(records []containerRecord) {
	ts := w.ensureTiles()
	ts.containersMu.Lock()
	defer ts.containersMu.Unlock()
	ts.containers = make(map[[3]int32]*ContainerState, len(records))
	for _, r := range records {
		if ContainerSlots(r.State.BlockID) == 0 {
			continue
		}
		c := r.State
		c.Items = append([]item.Stack(nil), c.Items...)
		if len(c.Items) != ContainerSlots(c.BlockID) {
			items := make([]item.Stack, ContainerSlots(c.BlockID))
			copy(items, c.Items)
			c.Items = items
		}
		ts.containers[[3]int32{r.X, r.Y, r.Z}] = &c
	}
}

func (w *World) SetBrewingTime(x, y, z int32, v int32, ingredient item.Stack) {
	ts := w.ensureTiles()
	ts.containersMu.Lock()
	defer ts.containersMu.Unlock()
	c := containerLocked(ts.containers, x, y, z, BlockBrewingStand)
	c.BrewTime = v
	c.BrewingIngredient = ingredient
}

func insertOne(slots []item.Stack, stack item.Stack, allow func(int, item.Stack) bool) bool {
	if stack.Empty() {
		return false
	}
	for i, s := range slots {
		if allow != nil && !allow(i, stack) {
			continue
		}
		if s.ID == stack.ID && s.Damage == stack.Damage && s.Tag == stack.Tag && s.Count > 0 && s.Count < item.MaxStackForDamage(s.ID, s.Damage) {
			slots[i].Count++
			return true
		}
	}
	for i, s := range slots {
		if allow != nil && !allow(i, stack) {
			continue
		}
		if s.Empty() {
			stack.Count = 1
			slots[i] = stack
			return true
		}
	}
	return false
}

func (w *World) TransferOneContainer(sx, sy, sz, sid, dx, dy, dz, did int32) bool {
	if sid == 0 || did == 0 || (sx == dx && sy == dy && sz == dz) {
		return false
	}
	ts := w.ensureTiles()
	ts.containersMu.Lock()
	defer ts.containersMu.Unlock()
	source := containerLocked(ts.containers, sx, sy, sz, sid)
	dest := containerLocked(ts.containers, dx, dy, dz, did)
	for i, st := range source.Items {
		if st.Empty() {
			continue
		}
		if insertOne(dest.Items, st, nil) {
			source.Items[i].Count--
			if source.Items[i].Count <= 0 {
				source.Items[i] = item.Stack{}
			}
			return true
		}
	}
	return false
}

func (w *World) InsertContainerStack(x, y, z, blockID int32, stack item.Stack) (item.Stack, bool) {
	ts := w.ensureTiles()
	ts.containersMu.Lock()
	defer ts.containersMu.Unlock()
	c := containerLocked(ts.containers, x, y, z, blockID)
	inserted := false
	for !stack.Empty() && insertOne(c.Items, stack, nil) {
		inserted = true
		stack.Count--
	}
	return stack, inserted
}

func (w *World) SetContainerPower(x, y, z int32, powered bool) (rising bool) {
	ts := w.ensureTiles()
	ts.containersMu.Lock()
	defer ts.containersMu.Unlock()
	c := ts.containers[[3]int32{x, y, z}]
	if c == nil {
		return false
	}
	rising = powered && !c.Powered
	c.Powered = powered
	return rising
}

func (w *World) EjectOne(x, y, z, blockID int32, slot int) item.Stack {
	ts := w.ensureTiles()
	ts.containersMu.Lock()
	defer ts.containersMu.Unlock()
	c := containerLocked(ts.containers, x, y, z, blockID)
	if slot < 0 || slot >= len(c.Items) {
		return item.Stack{}
	}
	st := c.Items[slot]
	if st.Empty() {
		return item.Stack{}
	}
	c.Items[slot].Count--
	if c.Items[slot].Count <= 0 {
		c.Items[slot] = item.Stack{}
	}
	st.Count = 1
	return st
}

func (w *World) ActiveContainerRecords() []ContainerPublicRecord {
	records := w.containerRecords()
	out := make([]ContainerPublicRecord, 0, len(records))
	for _, r := range records {
		out = append(out, ContainerPublicRecord{X: r.X, Y: r.Y, Z: r.Z, State: r.State})
	}
	return out
}

func ContainerEnsure(x, y, z, blockID int32) { Default.ContainerEnsure(x, y, z, blockID) }
func ContainerSnapshot(x, y, z int32) (ContainerState, bool) {
	return Default.ContainerSnapshot(x, y, z)
}
func ContainerContents(x, y, z, blockID int32) []item.Stack {
	return Default.ContainerContents(x, y, z, blockID)
}
func SetContainerSlot(x, y, z, blockID, slot int32, stack item.Stack) bool {
	return Default.SetContainerSlot(x, y, z, blockID, slot, stack)
}
func TakeContainer(x, y, z int32) []item.Stack    { return Default.TakeContainer(x, y, z) }
func containerRecords() []containerRecord         { return Default.containerRecords() }
func restoreContainers(records []containerRecord) { Default.restoreContainers(records) }
func SetBrewingTime(x, y, z int32, v int32, ingredient item.Stack) {
	Default.SetBrewingTime(x, y, z, v, ingredient)
}
func TransferOneContainer(sx, sy, sz, sid, dx, dy, dz, did int32) bool {
	return Default.TransferOneContainer(sx, sy, sz, sid, dx, dy, dz, did)
}
func InsertContainerStack(x, y, z, blockID int32, stack item.Stack) (item.Stack, bool) {
	return Default.InsertContainerStack(x, y, z, blockID, stack)
}
func SetContainerPower(x, y, z int32, powered bool) bool {
	return Default.SetContainerPower(x, y, z, powered)
}
func EjectOne(x, y, z, blockID int32, slot int) item.Stack {
	return Default.EjectOne(x, y, z, blockID, slot)
}
func ActiveContainerRecords() []ContainerPublicRecord { return Default.ActiveContainerRecords() }

type ContainerPublicRecord struct {
	X, Y, Z int32
	State   ContainerState
}
