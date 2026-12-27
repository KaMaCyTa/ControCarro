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

func IsChestBlock(id int32) bool { return id == BlockChest || id == BlockTrappedChest }

func (w *World) explicitChestPartner(x, y, z int32) ([3]int32, bool) {
	w.mu.Lock()
	defer w.mu.Unlock()
	p, ok := w.chestPairs[[3]int32{x, y, z}]
	return p, ok
}

func (w *World) setChestPair(a, b [3]int32) {
	w.mu.Lock()
	if w.chestPairs == nil {
		w.chestPairs = make(map[[3]int32][3]int32)
	}
	w.chestPairs[a], w.chestPairs[b] = b, a
	w.mu.Unlock()
}

func (w *World) loadChestPairRecords(records []chestRecord) {
	links := make(map[[3]int32][3]int32)
	for _, r := range records {
		if r.HasPair {
			links[[3]int32{r.X, r.Y, r.Z}] = [3]int32{r.PairX, r.Y, r.PairZ}
		}
	}
	valid := make(map[[3]int32][3]int32)
	for a, b := range links {
		if other, ok := links[b]; ok && other == a {
			valid[a] = b
		}
	}
	w.mu.Lock()
	w.chestPairs = valid
	w.mu.Unlock()
}

func (w *World) PinChestPair(x, y, z int32) bool {
	px, py, pz, ok := w.ChestPair(x, y, z)
	if !ok {
		return false
	}
	w.setChestPair([3]int32{x, y, z}, [3]int32{px, py, pz})
	return true
}

func (w *World) PinNearbyChestPairs(x, y, z int32) {
	for _, p := range [][3]int32{{x + 1, y, z}, {x - 1, y, z}, {x, y, z + 1}, {x, y, z - 1}} {
		if IsChestBlock(w.GetBlock(p[0], p[1], p[2])) {
			w.PinChestPair(p[0], p[1], p[2])
		}
	}
}

func (w *World) chestNeighbours(x, y, z int32) [][3]int32 {
	blockID := w.GetBlock(x, y, z)
	if !IsChestBlock(blockID) {
		return nil
	}
	meta := w.GetMeta(x, y, z)
	var candidates [][3]int32
	switch meta {
	case 4, 5:
		candidates = [][3]int32{{x, y, z + 1}, {x, y, z - 1}}
	case 2, 3:
		candidates = [][3]int32{{x + 1, y, z}, {x - 1, y, z}}
	default:
		return nil
	}
	mine := [3]int32{x, y, z}
	fixed, hasFixed := w.explicitChestPartner(x, y, z)
	var out [][3]int32
	for _, n := range candidates {
		if w.GetBlock(n[0], n[1], n[2]) != blockID || w.GetMeta(n[0], n[1], n[2]) != meta {
			continue
		}
		if hasFixed && n != fixed {
			continue
		}
		if other, pinned := w.explicitChestPartner(n[0], n[1], n[2]); pinned && other != mine {
			continue
		}
		out = append(out, n)
	}
	return out
}

func (w *World) ChestPair(x, y, z int32) (int32, int32, int32, bool) {
	mine := w.chestNeighbours(x, y, z)
	if len(mine) != 1 {
		return 0, 0, 0, false
	}
	n := mine[0]
	other := w.chestNeighbours(n[0], n[1], n[2])
	if len(other) != 1 || other[0] != [3]int32{x, y, z} {
		return 0, 0, 0, false
	}
	return n[0], n[1], n[2], true
}

func (w *World) ChestPlacementMeta(x, y, z, desired int32) (int32, bool) {
	return w.ChestPlacementMetaFor(x, y, z, desired, BlockChest)
}

func (w *World) ChestPlacementMetaFor(x, y, z, desired, blockID int32) (int32, bool) {
	if desired < 2 || desired > 5 || !IsChestBlock(blockID) {
		return desired, false
	}
	if aligned, ok := w.ChestFacingNearType(x, y, z, blockID); ok {
		return aligned, true
	}
	return desired, true
}

func (w *World) ChestPrimary(x, y, z int32) (int32, int32, int32) {
	px, py, pz, ok := w.ChestPair(x, y, z)
	if !ok {
		return x, y, z
	}

	mineKey := int64(x) + (int64(z) << 15)
	pairKey := int64(px) + (int64(pz) << 15)
	if pairKey > mineKey {
		return px, py, pz
	}

	return x, y, z
}

func (w *World) ChestIsDouble(x, y, z int32) bool {
	_, _, _, ok := w.ChestPair(x, y, z)
	return ok
}

func (w *World) DoubleChestContents(x, y, z int32) []item.Stack {
	mx, my, mz := w.ChestPrimary(x, y, z)

	out := make([]item.Stack, 0, ChestSize*2)

	primary := w.ChestContents(mx, my, mz)
	out = append(out, primary[:]...)

	sx, sy, sz, ok := w.ChestPair(mx, my, mz)
	if !ok {
		return out
	}

	secondary := w.ChestContents(sx, sy, sz)
	out = append(out, secondary[:]...)

	return out
}

func (w *World) DoubleChestSlot(x, y, z, slot int32) (int32, int32, int32, int32) {
	mx, my, mz := w.ChestPrimary(x, y, z)

	if slot < ChestSize {
		return mx, my, mz, slot
	}

	sx, sy, sz, ok := w.ChestPair(mx, my, mz)
	if !ok {
		return mx, my, mz, slot % ChestSize
	}

	return sx, sy, sz, slot - ChestSize
}

func (w *World) ChestFacingNear(x, y, z int32) (int32, bool) {
	return w.ChestFacingNearType(x, y, z, BlockChest)
}

func (w *World) ChestFacingNearType(x, y, z, blockID int32) (int32, bool) {
	for _, n := range [][3]int32{{x + 1, y, z}, {x - 1, y, z}, {x, y, z + 1}, {x, y, z - 1}} {
		if w.GetBlock(n[0], n[1], n[2]) != blockID {
			continue
		}
		meta := w.GetMeta(n[0], n[1], n[2])
		if meta < 2 || meta > 5 || w.ChestIsDouble(n[0], n[1], n[2]) {
			continue
		}
		alongX := n[0] != x
		if (meta == 2 || meta == 3) != alongX {
			continue
		}
		return meta, true
	}
	return 0, false
}

func (w *World) SetBedColour(x, y, z, colour int32) {
	ts := w.ensureTiles()
	ts.bedColoursMu.Lock()
	ts.bedColours[[3]int32{x, y, z}] = colour & 0x0f
	ts.bedColoursMu.Unlock()
}

func (w *World) BedColour(x, y, z int32) int32 {
	ts := w.ensureTiles()
	ts.bedColoursMu.Lock()
	defer ts.bedColoursMu.Unlock()

	return ts.bedColours[[3]int32{x, y, z}]
}

func (w *World) ClearBedColour(x, y, z int32) {
	ts := w.ensureTiles()
	ts.bedColoursMu.Lock()
	delete(ts.bedColours, [3]int32{x, y, z})
	ts.bedColoursMu.Unlock()
}

type bedColourRecord struct {
	X      int32 `json:"x"`
	Y      int32 `json:"y"`
	Z      int32 `json:"z"`
	Colour int32 `json:"colour"`
}

func (w *World) bedColourRecords() []bedColourRecord {
	ts := w.ensureTiles()
	ts.bedColoursMu.Lock()
	defer ts.bedColoursMu.Unlock()

	out := make([]bedColourRecord, 0, len(ts.bedColours))
	for key, colour := range ts.bedColours {
		out = append(out, bedColourRecord{X: key[0], Y: key[1], Z: key[2], Colour: colour & 0x0f})
	}
	return out
}

func (w *World) restoreBedColours(records []bedColourRecord) {
	ts := w.ensureTiles()
	ts.bedColoursMu.Lock()
	defer ts.bedColoursMu.Unlock()

	ts.bedColours = make(map[[3]int32]int32, len(records))
	for _, r := range records {
		ts.bedColours[[3]int32{r.X, r.Y, r.Z}] = r.Colour & 0x0f
	}
}

func PinChestPair(x, y, z int32) bool                     { return Default.PinChestPair(x, y, z) }
func PinNearbyChestPairs(x, y, z int32)                   { Default.PinNearbyChestPairs(x, y, z) }
func ChestPair(x, y, z int32) (int32, int32, int32, bool) { return Default.ChestPair(x, y, z) }
func ChestPlacementMeta(x, y, z, desired int32) (int32, bool) {
	return Default.ChestPlacementMeta(x, y, z, desired)
}
func ChestPlacementMetaFor(x, y, z, desired, blockID int32) (int32, bool) {
	return Default.ChestPlacementMetaFor(x, y, z, desired, blockID)
}
func ChestPrimary(x, y, z int32) (int32, int32, int32) { return Default.ChestPrimary(x, y, z) }
func ChestIsDouble(x, y, z int32) bool                 { return Default.ChestIsDouble(x, y, z) }
func DoubleChestContents(x, y, z int32) []item.Stack   { return Default.DoubleChestContents(x, y, z) }
func DoubleChestSlot(x, y, z, slot int32) (int32, int32, int32, int32) {
	return Default.DoubleChestSlot(x, y, z, slot)
}
func ChestFacingNear(x, y, z int32) (int32, bool) { return Default.ChestFacingNear(x, y, z) }
func ChestFacingNearType(x, y, z, blockID int32) (int32, bool) {
	return Default.ChestFacingNearType(x, y, z, blockID)
}
func SetBedColour(x, y, z, colour int32)          { Default.SetBedColour(x, y, z, colour) }
func BedColour(x, y, z int32) int32               { return Default.BedColour(x, y, z) }
func ClearBedColour(x, y, z int32)                { Default.ClearBedColour(x, y, z) }
func bedColourRecords() []bedColourRecord         { return Default.bedColourRecords() }
func restoreBedColours(records []bedColourRecord) { Default.restoreBedColours(records) }
