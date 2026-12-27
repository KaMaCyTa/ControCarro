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
	FurnaceSize = 3

	FurnaceSlotInput  = 0
	FurnaceSlotFuel   = 1
	FurnaceSlotOutput = 2
)

type Furnace struct {
	Items [FurnaceSize]item.Stack

	BurnTime int32
	MaxBurn  int32

	CookTime int32
}

func (w *World) FurnaceAt(x, y, z int32) *Furnace {
	ts := w.ensureTiles()
	ts.furnacesMu.Lock()
	defer ts.furnacesMu.Unlock()

	key := [3]int32{x, y, z}

	f, ok := ts.furnaces[key]
	if !ok {
		f = &Furnace{}
		ts.furnaces[key] = f
	}

	return f
}

func (w *World) FurnaceContents(x, y, z int32) [FurnaceSize]item.Stack {
	ts := w.ensureTiles()
	ts.furnacesMu.Lock()
	defer ts.furnacesMu.Unlock()

	key := [3]int32{x, y, z}
	f, ok := ts.furnaces[key]
	if !ok {
		f = &Furnace{}
		ts.furnaces[key] = f
	}
	return f.Items
}

func (w *World) SetFurnaceSlot(x, y, z, slot int32, s item.Stack) {
	if slot < 0 || slot >= FurnaceSize {
		return
	}
	ts := w.ensureTiles()
	ts.furnacesMu.Lock()
	key := [3]int32{x, y, z}
	f, ok := ts.furnaces[key]
	if !ok {
		f = &Furnace{}
		ts.furnaces[key] = f
	}
	f.Items[slot] = s
	ts.furnacesMu.Unlock()
}

func (w *World) SetFurnaceState(x, y, z, burnTime, maxBurn, cookTime int32) {
	ts := w.ensureTiles()
	ts.furnacesMu.Lock()
	key := [3]int32{x, y, z}
	f, ok := ts.furnaces[key]
	if !ok {
		f = &Furnace{}
		ts.furnaces[key] = f
	}
	f.BurnTime = burnTime
	f.MaxBurn = maxBurn
	f.CookTime = cookTime
	ts.furnacesMu.Unlock()
}

func (w *World) TakeFurnace(x, y, z int32) []item.Stack {
	ts := w.ensureTiles()
	ts.furnacesMu.Lock()
	defer ts.furnacesMu.Unlock()

	key := [3]int32{x, y, z}

	f, ok := ts.furnaces[key]
	if !ok {
		return nil
	}

	delete(ts.furnaces, key)

	out := make([]item.Stack, 0, FurnaceSize)

	for _, s := range f.Items {
		if !s.Empty() {
			out = append(out, s)
		}
	}

	return out
}

type FurnaceState struct {
	BurnTime int32
	MaxBurn  int32
	CookTime int32
}

func (w *World) FurnaceStateAt(x, y, z int32) FurnaceState {
	ts := w.ensureTiles()
	ts.furnacesMu.Lock()
	defer ts.furnacesMu.Unlock()

	key := [3]int32{x, y, z}
	f, ok := ts.furnaces[key]
	if !ok {
		f = &Furnace{}
		ts.furnaces[key] = f
	}
	return FurnaceState{BurnTime: f.BurnTime, MaxBurn: f.MaxBurn, CookTime: f.CookTime}
}

type FurnaceTickResult struct {
	Pos     [3]int32
	Changed bool

	Lit bool

	Items [FurnaceSize]item.Stack
	State FurnaceState
}

func (w *World) TickFurnaces() []FurnaceTickResult {
	ts := w.ensureTiles()
	ts.furnacesMu.Lock()
	defer ts.furnacesMu.Unlock()

	var out []FurnaceTickResult

	for pos, f := range ts.furnaces {
		before := *f

		tickFurnace(f)

		if *f == before {
			continue
		}

		out = append(out, FurnaceTickResult{
			Pos:     pos,
			Changed: true,
			Lit:     f.BurnTime > 0,
			Items:   f.Items,
			State:   FurnaceState{BurnTime: f.BurnTime, MaxBurn: f.MaxBurn, CookTime: f.CookTime},
		})
	}

	return out
}

func tickFurnace(f *Furnace) {
	input := f.Items[FurnaceSlotInput]
	output := f.Items[FurnaceSlotOutput]

	result := item.SmeltResult(input)

	canSmelt := !result.Empty() && input.Count > 0 &&
		(output.Empty() ||
			(output.ID == result.ID && output.Damage == result.Damage &&
				output.Count < item.MaxStackForDamage(output.ID, output.Damage)))

	if f.BurnTime <= 0 && canSmelt {
		fuel := f.Items[FurnaceSlotFuel]

		if ticks := item.FuelTicks(fuel); ticks > 0 {
			f.BurnTime = ticks
			f.MaxBurn = ticks

			fuel.Count--
			if fuel.Count <= 0 {
				fuel = item.Stack{}
			}

			f.Items[FurnaceSlotFuel] = fuel
		}
	}

	if f.BurnTime <= 0 {

		f.BurnTime = 0
		f.MaxBurn = 0

		if f.CookTime > 0 {
			f.CookTime--
		}

		return
	}

	f.BurnTime--

	if !canSmelt {
		f.CookTime = 0
		return
	}

	f.CookTime++

	if f.CookTime < item.CookTicks {
		return
	}

	f.CookTime = 0

	input.Count--
	if input.Count <= 0 {
		input = item.Stack{}
	}

	f.Items[FurnaceSlotInput] = input

	if output.Empty() {
		f.Items[FurnaceSlotOutput] = result
	} else {
		output.Count += result.Count
		f.Items[FurnaceSlotOutput] = output
	}
}

func (w *World) FurnaceCount() int {
	ts := w.ensureTiles()
	ts.furnacesMu.Lock()
	defer ts.furnacesMu.Unlock()

	return len(ts.furnaces)
}

func FurnaceAt(x, y, z int32) *Furnace                      { return Default.FurnaceAt(x, y, z) }
func FurnaceContents(x, y, z int32) [FurnaceSize]item.Stack { return Default.FurnaceContents(x, y, z) }
func SetFurnaceSlot(x, y, z, slot int32, s item.Stack)      { Default.SetFurnaceSlot(x, y, z, slot, s) }
func TakeFurnace(x, y, z int32) []item.Stack                { return Default.TakeFurnace(x, y, z) }
func FurnaceStateAt(x, y, z int32) FurnaceState             { return Default.FurnaceStateAt(x, y, z) }
func TickFurnaces() []FurnaceTickResult                     { return Default.TickFurnaces() }
func FurnaceCount() int                                     { return Default.FurnaceCount() }

type furnaceRecord struct {
	X        int32        `json:"x"`
	Y        int32        `json:"y"`
	Z        int32        `json:"z"`
	Items    []item.Stack `json:"items"`
	BurnTime int32        `json:"burn_time,omitempty"`
	MaxBurn  int32        `json:"max_burn,omitempty"`
	CookTime int32        `json:"cook_time,omitempty"`
}

func (w *World) furnaceRecords() []furnaceRecord {
	ts := w.ensureTiles()
	ts.furnacesMu.Lock()
	defer ts.furnacesMu.Unlock()

	out := make([]furnaceRecord, 0, len(ts.furnaces))

	for key, f := range ts.furnaces {
		items := make([]item.Stack, FurnaceSize)
		copy(items, f.Items[:])

		out = append(out, furnaceRecord{
			X:        key[0],
			Y:        key[1],
			Z:        key[2],
			Items:    items,
			BurnTime: f.BurnTime,
			MaxBurn:  f.MaxBurn,
			CookTime: f.CookTime,
		})
	}

	return out
}

func (w *World) restoreFurnaces(records []furnaceRecord) {
	ts := w.ensureTiles()
	ts.furnacesMu.Lock()
	defer ts.furnacesMu.Unlock()

	ts.furnaces = make(map[[3]int32]*Furnace, len(records))

	for _, r := range records {
		f := &Furnace{
			BurnTime: r.BurnTime,
			MaxBurn:  r.MaxBurn,
			CookTime: r.CookTime,
		}

		for i := 0; i < FurnaceSize && i < len(r.Items); i++ {
			f.Items[i] = r.Items[i]
		}

		ts.furnaces[[3]int32{r.X, r.Y, r.Z}] = f
	}
}

func furnaceRecords() []furnaceRecord         { return Default.furnaceRecords() }
func restoreFurnaces(records []furnaceRecord) { Default.restoreFurnaces(records) }
