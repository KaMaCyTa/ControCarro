//   _____            _             _____
//  / ____|          | |           / ____|
// | |     ___  _ __ | |_ _ __ ___| |     __ _ _ __ _ __ ___
// | |    / _ \| '_ \| __| '__/ _ \ |    / _` | '__| '__/ _ \
// | |___| (_) | | | | |_| | | (_) | |___| (_| | |  | | | (_) |
//  \_____\___/|_| |_|\__|_|  \___/ \_____\__,_|_|  |_|  \___/
// author: vk.com/kamacyta

package world

type BlockChange struct{ X, Y, Z, ID, Meta int32 }

type treeSnapshot struct{ x, y, z, id, meta int32 }

func (w *World) GrowSapling(x, y, z int32, seed uint32) ([]BlockChange, bool) {
	if w.GetBlock(x, y, z) != 6 {
		return nil, false
	}
	species := w.GetMeta(x, y, z) & 7
	if species > 5 {
		return nil, false
	}
	baseX, baseZ := x, z
	multi := false
	if species == 1 || species == 3 || species == 5 {
		for _, off := range [][2]int32{{-1, -1}, {-1, 0}, {0, -1}, {0, 0}} {
			ox, oz := x+off[0], z+off[1]
			if w.GetBlock(ox, y, oz) == 6 && w.GetMeta(ox, y, oz)&7 == species &&
				w.GetBlock(ox+1, y, oz) == 6 && w.GetMeta(ox+1, y, oz)&7 == species &&
				w.GetBlock(ox, y, oz+1) == 6 && w.GetMeta(ox, y, oz+1)&7 == species &&
				w.GetBlock(ox+1, y, oz+1) == 6 && w.GetMeta(ox+1, y, oz+1)&7 == species {
				baseX, baseZ, multi = ox, oz, true
				break
			}
		}
	}
	if species == 5 && !multi {
		return nil, false
	}
	kind := treeOak115
	switch species {
	case 0:
		kind = treeOak115
	case 1:
		kind = treeSpruce115
		if multi {
			kind = treeMegaSpruce115
		}
	case 2:
		kind = treeBirch115
	case 3:
		kind = treeJungle115
		if multi {
			kind = treeMegaJungle115
		}
	case 4:
		kind = treeAcacia115
	case 5:
		kind = treeRoofed115
	}

	const radius int32 = 10
	low := y - 1
	if low < 0 {
		low = 0
	}
	high := y + 33
	if high >= Height {
		high = Height - 1
	}
	before := make([]treeSnapshot, 0, (radius*2+3)*(radius*2+3)*(high-low+1))
	for xx := baseX - radius; xx <= baseX+radius+1; xx++ {
		for zz := baseZ - radius; zz <= baseZ+radius+1; zz++ {
			for yy := low; yy <= high; yy++ {
				before = append(before, treeSnapshot{xx, yy, zz, w.GetGeneratedBlock(xx, yy, zz), w.GetGeneratedMeta(xx, yy, zz)})
			}
		}
	}
	originals := make([]treeSnapshot, 0, 4)
	for dx := int32(0); dx <= 1; dx++ {
		for dz := int32(0); dz <= 1; dz++ {
			if !multi && (dx != 0 || dz != 0) {
				continue
			}
			px, pz := baseX+dx, baseZ+dz
			originals = append(originals, treeSnapshot{px, y, pz, 6, w.GetMeta(px, y, pz)})
			w.SetGeneratedBlock(px, y, pz, BlockAir, 0)
		}
	}
	rng := newMTRandom(seed)
	if !placeTreeFeature115(w, rng, kind, baseX, y, baseZ) {
		for _, p := range originals {
			w.SetGeneratedBlock(p.x, p.y, p.z, p.id, p.meta)
		}
		return nil, false
	}
	changes := make([]BlockChange, 0, 220)
	for _, p := range before {
		id, meta := w.GetGeneratedBlock(p.x, p.y, p.z), w.GetGeneratedMeta(p.x, p.y, p.z)
		if p.id != id || p.meta != meta {

			w.SetBlock(p.x, p.y, p.z, id, meta)
			changes = append(changes, BlockChange{p.x, p.y, p.z, id, meta})
		}
	}
	return changes, true
}
