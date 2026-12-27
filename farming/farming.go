//   _____            _             _____
//  / ____|          | |           / ____|
// | |     ___  _ __ | |_ _ __ ___| |     __ _ _ __ _ __ ___
// | |    / _ \| '_ \| __| '__/ _ \ |    / _` | '__| '__/ _ \
// | |___| (_) | | | | |_| | | (_) | |___| (_| | |  | | | (_) |
//  \_____\___/|_| |_|\__|_|  \___/ \_____\__,_|_|  |_|  \___/
// author: vk.com/kamacyta

package farming

import (
	"math/rand"

	"ControCarro/block"
	"ControCarro/item"
	"ControCarro/world"
)

const (
	Farmland  int32 = 60
	Wheat     int32 = 59
	Carrots   int32 = 141
	Potatoes  int32 = 142
	Sapling   int32 = 6
	Cactus    int32 = 81
	SugarCane int32 = 83
)
const (
	WheatSeeds     int32 = 295
	CarrotItem     int32 = 391
	PotatoItem     int32 = 392
	CaneItem       int32 = 338
	BoneMealItem   int32 = 351
	BoneMealDamage int32 = 15
)

type Change struct{ X, Y, Z, ID, Meta int32 }
type Drop struct{ X, Y, Z, ID, Meta, Count int32 }
type Engine struct {
	W       *world.World
	RNG     *rand.Rand
	Changes []Change
	Drops   []Drop
}

func NewEngine(w *world.World, rng *rand.Rand) *Engine { return &Engine{W: w, RNG: rng} }
func (e *Engine) random(n int) int {
	if e.RNG != nil {
		return e.RNG.Intn(n)
	}
	return rand.Intn(n)
}
func (e *Engine) Set(x, y, z, id, meta int32) bool {
	if y < 0 || y >= world.Height || e.W.GetBlock(x, y, z) == id && e.W.GetMeta(x, y, z) == meta {
		return false
	}
	e.W.SetBlock(x, y, z, id, meta)
	e.Changes = append(e.Changes, Change{x, y, z, id, meta})
	return true
}
func (e *Engine) drop(x, y, z, id, meta, count int32) {
	if id > 0 && count > 0 {
		e.Drops = append(e.Drops, Drop{x, y, z, id, meta, count})
	}
}
func IsCrop(id int32) bool { return id == Wheat || id == Carrots || id == Potatoes }
func PlantBlockForItem(id int32) (int32, bool) {
	switch id {
	case WheatSeeds:
		return Wheat, true
	case CarrotItem:
		return Carrots, true
	case PotatoItem:
		return Potatoes, true
	case CaneItem:
		return SugarCane, true
	}
	return 0, false
}
func Hoe(id int32) bool { return id >= 290 && id <= 294 }
func Tillable(id int32, meta int32) bool {
	return id == 2 || id == 3 && meta != 1
}
func (e *Engine) HasWaterNear(x, y, z int32) bool {
	for dx := int32(-4); dx <= 4; dx++ {
		for dz := int32(-4); dz <= 4; dz++ {
			for dy := int32(0); dy <= 1; dy++ {
				if block.IsWater(e.W.GetBlock(x+dx, y+dy, z+dz)) {
					return true
				}
			}
		}
	}
	return false
}
func (e *Engine) CanPlace(plant, x, y, z int32) bool {
	if y <= 0 || y >= world.Height {
		return false
	}
	below := e.W.GetBlock(x, y-1, z)
	switch plant {
	case Wheat, Carrots, Potatoes:
		return below == Farmland
	case Sapling:
		return below == 2 || below == 3 || below == 110
	case Cactus:
		return (below == 12 || below == Cactus) && e.cactusSidesClear(x, y, z)
	case SugarCane:
		return below == SugarCane || ((below == 2 || below == 3 || below == 12) && e.caneWater(x, y-1, z))
	}
	return true
}
func (e *Engine) caneWater(x, y, z int32) bool {
	for _, d := range [][2]int32{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
		if block.IsWater(e.W.GetBlock(x+d[0], y, z+d[1])) {
			return true
		}
	}
	return false
}
func (e *Engine) cactusSidesClear(x, y, z int32) bool {
	for _, d := range [][2]int32{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
		if block.SolidSupport(e.W.GetBlock(x+d[0], y, z+d[1])) {
			return false
		}
	}
	return true
}

func (e *Engine) GrowSpeed(x, y, z int32) float64 {
	speed := 1.0
	for dx := int32(-1); dx <= 1; dx++ {
		for dz := int32(-1); dz <= 1; dz++ {
			if e.W.GetBlock(x+dx, y-1, z+dz) != Farmland {
				continue
			}
			bonus := 1.0
			if e.W.GetMeta(x+dx, y-1, z+dz) > 0 {
				bonus = 3.0
			}
			if dx != 0 || dz != 0 {
				bonus /= 4
			}
			speed += bonus
		}
	}
	id := e.W.GetBlock(x, y, z)
	xSide := e.W.GetBlock(x-1, y, z) == id || e.W.GetBlock(x+1, y, z) == id
	zSide := e.W.GetBlock(x, y, z-1) == id || e.W.GetBlock(x, y, z+1) == id
	diag := false
	for _, p := range [][2]int32{{-1, -1}, {-1, 1}, {1, -1}, {1, 1}} {
		if e.W.GetBlock(x+p[0], y, z+p[1]) == id {
			diag = true
		}
	}
	if diag || xSide && zSide {
		speed /= 2
	}
	return speed
}
func (e *Engine) updateFarmland(x, y, z, meta int32) {
	above := e.W.GetBlock(x, y+1, z)
	if block.SolidSupport(above) && above != Cactus {
		if e.Set(x, y, z, 3, 0) {
			e.NeighbourChanged(x, y, z)
		}
		return
	}
	if e.HasWaterNear(x, y, z) {
		if meta < 7 {
			e.Set(x, y, z, Farmland, 7)
		}
	} else if meta > 0 {
		e.Set(x, y, z, Farmland, meta-1)
	} else {

		if e.Set(x, y, z, 3, 0) {
			e.NeighbourChanged(x, y, z)
		}
	}
}
func (e *Engine) updateCrops(x, y, z, id, meta int32) {
	if !e.CanPlace(id, x, y, z) {
		e.breakUnsupported(x, y, z, id, meta)
		return
	}
	if meta >= 7 || e.W.CropSkyLight(x, y, z) < 9 {
		return
	}
	speed := e.GrowSpeed(x, y, z)
	chance := int(25.0/speed) + 1
	if chance < 1 {
		chance = 1
	}
	if e.random(chance) == 0 {
		e.Set(x, y, z, id, meta+1)
	}
}
func (e *Engine) updateColumn(x, y, z, id, meta int32) {
	if !e.CanPlace(id, x, y, z) {
		e.breakUnsupported(x, y, z, id, meta)
		return
	}
	if y >= world.Height-1 || e.W.GetBlock(x, y+1, z) != 0 {
		return
	}

	height := 1
	for yy := y - 1; yy >= 0 && e.W.GetBlock(x, yy, z) == id; yy-- {
		height++
	}
	if height >= 3 {
		return
	}
	if meta >= 15 {
		e.Set(x, y, z, id, 0)
		e.Set(x, y+1, z, id, 0)
	} else {
		e.Set(x, y, z, id, meta+1)
	}
}
func (e *Engine) Update(x, y, z int32) {
	id := e.W.GetBlock(x, y, z)
	meta := e.W.GetMeta(x, y, z)
	switch id {
	case Farmland:
		e.updateFarmland(x, y, z, meta)
	case Wheat, Carrots, Potatoes:
		e.updateCrops(x, y, z, id, meta)
	case Cactus, SugarCane:
		e.updateColumn(x, y, z, id, meta)
	case Sapling:
		if !e.CanPlace(id, x, y, z) {
			e.breakUnsupported(x, y, z, id, meta)
			return
		}
		if e.W.CropSkyLight(x, y+1, z) >= 9 && e.random(7) == 0 {
			e.growSapling(x, y, z, meta)
		}
	case 2:
		if e.W.CropSkyLight(x, y+1, z) < 4 {
			e.Set(x, y, z, 3, 0)
			return
		}
		if e.W.CropSkyLight(x, y, z) < 9 {
			return
		}
		for i := 0; i < 4; i++ {
			xx := x + int32(e.random(3)-1)
			yy := y + int32(e.random(5)-3)
			zz := z + int32(e.random(3)-1)
			if e.W.GetBlock(xx, yy, zz) == 3 && e.W.GetMeta(xx, yy, zz) == 0 && e.W.CropSkyLight(xx, yy+1, zz) >= 4 && e.W.CropSkyLight(xx, yy+2, zz) >= 9 {
				e.Set(xx, yy, zz, 2, 0)
			}
		}
	}
}
func (e *Engine) growSapling(x, y, z, meta int32) bool {
	if meta&8 == 0 {
		e.Set(x, y, z, Sapling, meta|8)
		return true
	}
	changes, ok := e.W.GrowSapling(x, y, z, uint32(e.random(1<<30)))
	if ok {
		for _, c := range changes {
			e.Changes = append(e.Changes, Change{c.X, c.Y, c.Z, c.ID, c.Meta})
		}
	}
	return ok
}

func (e *Engine) BoneMeal(x, y, z int32) bool {
	id, meta := e.W.GetBlock(x, y, z), e.W.GetMeta(x, y, z)
	if IsCrop(id) {
		if meta >= 7 {
			return false
		}
		inc := int32(e.random(4) + 2)
		if meta+inc > 7 {
			inc = 7 - meta
		}
		e.Set(x, y, z, id, meta+inc)
		return true
	}
	if id == Sapling {
		if e.random(100) >= 45 {
			return true
		}
		e.growSapling(x, y, z, meta)
		return true
	}
	if id == 2 {
		for i := 0; i < 32; i++ {
			xx := x + int32(e.random(9)-4)
			zz := z + int32(e.random(9)-4)
			yy := y + 1 + int32(e.random(3)-1)
			if yy <= 0 || yy >= world.Height || e.W.GetBlock(xx, yy, zz) != 0 {
				continue
			}
			ground := e.W.GetBlock(xx, yy-1, zz)
			if ground != 2 && ground != 3 {
				continue
			}
			if e.random(8) == 0 {
				if e.random(3) == 0 {
					e.Set(xx, yy, zz, 37, 0)
				} else {
					e.Set(xx, yy, zz, 38, int32(e.random(9)))
				}
			} else {
				e.Set(xx, yy, zz, 31, 1)
			}
		}
		return true
	}

	if id == SugarCane {
		baseY := y
		for baseY > 0 && e.W.GetBlock(x, baseY-1, z) == SugarCane {
			baseY--
		}
		if !e.CanPlace(SugarCane, x, baseY, z) {
			return false
		}
		top := baseY
		for top+1 < world.Height && e.W.GetBlock(x, top+1, z) == SugarCane {
			top++
		}
		for added := 0; added < 2 && top-baseY < 2 && top+1 < world.Height && e.W.GetBlock(x, top+1, z) == 0; added++ {
			top++
			e.Set(x, top, z, SugarCane, 0)
		}
		return true
	}
	return false
}

func (e *Engine) NeighbourChanged(x, y, z int32) {
	seen := make(map[[3]int32]bool, 32)
	queue := [][3]int32{{x, y, z}, {x, y + 1, z}, {x, y - 1, z}, {x + 1, y, z}, {x - 1, y, z}, {x, y, z + 1}, {x, y, z - 1}}
	for len(queue) > 0 && len(seen) < 48 {
		p := queue[0]
		queue = queue[1:]
		if p[1] <= 0 || p[1] >= world.Height || seen[p] {
			continue
		}
		seen[p] = true
		id := e.W.GetBlock(p[0], p[1], p[2])
		meta := e.W.GetMeta(p[0], p[1], p[2])
		if id == Farmland {
			if block.SolidSupport(e.W.GetBlock(p[0], p[1]+1, p[2])) {
				e.Set(p[0], p[1], p[2], 3, 0)
				queue = append(queue, [3]int32{p[0], p[1] + 1, p[2]})
			}
		} else if id == Sapling || IsCrop(id) || id == Cactus || id == SugarCane {
			if !e.CanPlace(id, p[0], p[1], p[2]) {
				e.breakUnsupported(p[0], p[1], p[2], id, meta)
				queue = append(queue, [3]int32{p[0], p[1] + 1, p[2]})
			}
		}
	}
}
func (e *Engine) breakUnsupported(x, y, z, id, meta int32) {
	if !e.Set(x, y, z, 0, 0) {
		return
	}
	switch id {
	case Wheat, Carrots, Potatoes:
		drops, _ := item.FarmingDrops(id, meta, e.RNG)
		for _, d := range drops {
			e.drop(x, y, z, d.ID, d.Damage, d.Count)
		}
	case Sapling:
		e.drop(x, y, z, Sapling, meta&7, 1)
	case SugarCane:
		e.drop(x, y, z, CaneItem, 0, 1)
	case Cactus:
		e.drop(x, y, z, Cactus, 0, 1)
	}
}
