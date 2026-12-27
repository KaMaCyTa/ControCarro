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

const ChestSize = 27

type Chest struct {
	Items [ChestSize]item.Stack
}

func (w *World) ChestAt(x, y, z int32) *Chest {
	ts := w.ensureTiles()
	key := [3]int32{x, y, z}

	ts.chestsMu.Lock()
	defer ts.chestsMu.Unlock()

	c, ok := ts.chests[key]
	if !ok {
		c = &Chest{}
		ts.chests[key] = c
	}

	return c
}

func (w *World) ChestContents(x, y, z int32) [ChestSize]item.Stack {
	ts := w.ensureTiles()
	key := [3]int32{x, y, z}

	ts.chestsMu.Lock()
	defer ts.chestsMu.Unlock()

	c, ok := ts.chests[key]
	if !ok {
		c = &Chest{}
		ts.chests[key] = c
	}
	return c.Items
}

func (w *World) SetChestSlot(x, y, z, slot int32, stack item.Stack) {
	if slot < 0 || slot >= ChestSize {
		return
	}
	ts := w.ensureTiles()
	key := [3]int32{x, y, z}

	ts.chestsMu.Lock()
	c, ok := ts.chests[key]
	if !ok {
		c = &Chest{}
		ts.chests[key] = c
	}
	c.Items[slot] = stack
	ts.chestsMu.Unlock()
}

func (w *World) TakeChest(x, y, z int32) []item.Stack {
	ts := w.ensureTiles()
	key := [3]int32{x, y, z}

	ts.chestsMu.Lock()
	defer ts.chestsMu.Unlock()

	c, ok := ts.chests[key]
	if !ok {
		return nil
	}

	delete(ts.chests, key)

	var out []item.Stack

	for _, s := range c.Items {
		if !s.Empty() {
			out = append(out, s)
		}
	}

	return out
}

func (w *World) ChestCount() int {
	ts := w.ensureTiles()
	ts.chestsMu.Lock()
	defer ts.chestsMu.Unlock()

	return len(ts.chests)
}

func ChestAt(x, y, z int32) *Chest                       { return Default.ChestAt(x, y, z) }
func ChestContents(x, y, z int32) [ChestSize]item.Stack  { return Default.ChestContents(x, y, z) }
func SetChestSlot(x, y, z, slot int32, stack item.Stack) { Default.SetChestSlot(x, y, z, slot, stack) }
func TakeChest(x, y, z int32) []item.Stack               { return Default.TakeChest(x, y, z) }
func ChestCount() int                                    { return Default.ChestCount() }

type chestRecord struct {
	X       int32        `json:"x"`
	Y       int32        `json:"y"`
	Z       int32        `json:"z"`
	Items   []item.Stack `json:"items"`
	PairX   int32        `json:"pairx,omitempty"`
	PairZ   int32        `json:"pairz,omitempty"`
	HasPair bool         `json:"has_pair,omitempty"`
}

func (w *World) chestRecords() []chestRecord {
	ts := w.ensureTiles()
	ts.chestsMu.Lock()
	out := make([]chestRecord, 0, len(ts.chests))
	for key, c := range ts.chests {
		items := make([]item.Stack, ChestSize)
		copy(items, c.Items[:])
		out = append(out, chestRecord{X: key[0], Y: key[1], Z: key[2], Items: items})
	}
	ts.chestsMu.Unlock()

	for i := range out {
		if px, _, pz, paired := w.ChestPair(out[i].X, out[i].Y, out[i].Z); paired {
			out[i].PairX, out[i].PairZ, out[i].HasPair = px, pz, true
		}
	}

	return out
}

func (w *World) restoreChests(records []chestRecord) {
	ts := w.ensureTiles()
	ts.chestsMu.Lock()
	defer ts.chestsMu.Unlock()

	ts.chests = make(map[[3]int32]*Chest, len(records))

	for _, r := range records {
		c := &Chest{}

		for i := 0; i < ChestSize && i < len(r.Items); i++ {
			c.Items[i] = r.Items[i]
		}

		ts.chests[[3]int32{r.X, r.Y, r.Z}] = c
	}
}

func chestRecords() []chestRecord         { return Default.chestRecords() }
func restoreChests(records []chestRecord) { Default.restoreChests(records) }
