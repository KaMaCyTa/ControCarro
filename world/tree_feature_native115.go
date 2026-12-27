//   _____            _             _____
//  / ____|          | |           / ____|
// | |     ___  _ __ | |_ _ __ ___| |     __ _ _ __ _ __ ___
// | |    / _ \| '_ \| __| '__/ _ \ |    / _` | '__| '__/ _ \
// | |___| (_) | | | | |_| | | (_) | |___| (_| | |  | | | (_) |
//  \_____\___/|_| |_|\__|_|  \___/ \_____\__,_|_|  |_|  \___/
// author: vk.com/kamacyta

package world

type classicTreeConfig115 struct {
	logMeta    int32
	leavesMeta int32
	jungle     bool
}

func canPrepareClassicTree115(w *World, x, y, z, height int32) bool {
	if y < 1 || y+height+1 >= Height {
		return false
	}
	ground := w.GetGeneratedBlock(x, y-1, z)
	if ground != BlockGrass && ground != BlockDirt {
		return false
	}

	for yy := y; yy <= y+height+1; yy++ {
		radius := int32(1)
		if yy == y {
			radius = 0
		} else if yy >= y+height-1 {
			radius = 2
		}
		for xx := x - radius; xx <= x+radius; xx++ {
			for zz := z - radius; zz <= z+radius; zz++ {
				if yy < 0 || yy >= Height || !treeReplaceableV2(w.GetGeneratedBlock(xx, yy, zz)) {
					return false
				}
			}
		}
	}
	return true
}

func classicCrown115(w *World, rng *mtRandom, x, y, z, height, leavesMeta int32) {

	for yy := y + height - 3; yy <= y+height; yy++ {
		yOff := yy - (y + height)
		radius := int32(1 - yOff/2)
		for xx := x - radius; xx <= x+radius; xx++ {
			dx := abs32(xx - x)
			for zz := z - radius; zz <= z+radius; zz++ {
				dz := abs32(zz - z)
				if dx == radius && dz == radius {
					if yOff == 0 || rng.Uint32()&1 == 0 {
						continue
					}
				}
				if treeReplaceableV2(w.GetGeneratedBlock(xx, yy, zz)) {
					w.SetGeneratedBlock(xx, yy, zz, BlockLeaves, leavesMeta)
				}
			}
		}
	}
}

func classicTreeVine115(w *World, rng *mtRandom, x, y, z, dx, dz, meta int32, probability float32) {

	if rng.Float32() >= probability {
		return
	}
	px, pz := x+dx, z+dz
	if w.GetGeneratedBlock(px, y, pz) == BlockAir {
		w.SetGeneratedBlock(px, y, pz, BlockVine, meta)
	}
}

func fallenDirection115(facing uint32) (dx, dz, axisMeta int32) {
	switch facing {
	case 2:
		return 0, -1, 8
	case 3:
		return 0, 1, 8
	case 4:
		return -1, 0, 4
	default:
		return 1, 0, 4
	}
}

func placeFallenClassicTrunk115(w *World, rng *mtRandom, x, y, z, height, logMeta int32) {

	facing := 2 + rng.Uint32()&3
	distance := int32(2 + (rng.Uint32() & 1))
	dx, dz, axis := fallenDirection115(facing)
	sx, sz := x+dx*distance, z+dz*distance
	sy := w.HighestGeneratedBlock(sx, sz) + 1
	if sy > y+1 {
		return
	}
	length := height - 2
	if length < 1 {
		return
	}

	unsupported := 0
	for i := int32(0); i < length; i++ {
		px, pz := sx+dx*i, sz+dz*i
		if !treeReplaceableV2(w.GetGeneratedBlock(px, sy, pz)) {
			return
		}
		below := w.GetGeneratedBlock(px, sy-1, pz)
		if below == BlockAir || below == BlockLeaves || below == BlockLeaves2 || below == BlockVine {
			unsupported++
			if unsupported > 2 {
				return
			}
		} else {
			unsupported = 0
		}
	}

	for i := int32(0); i < length; i++ {
		px, pz := sx+dx*i, sz+dz*i
		w.SetGeneratedBlock(px, sy, pz, BlockLog, logMeta|axis)
		if rng.Uint32()%10 == 0 && w.GetGeneratedBlock(px, sy+1, pz) == BlockAir {
			id := int32(BlockBrownMushroom)
			if rng.Float32() < 0.5 {
				id = BlockRedMushroom
			}
			w.SetGeneratedBlock(px, sy+1, pz, id, 0)
		}
	}
}

func placeClassicTreeNative115(w *World, rng *mtRandom, x, y, z, height int32, cfg classicTreeConfig115) bool {
	if !canPrepareClassicTree115(w, x, y, z, height) {
		return false
	}
	w.SetGeneratedBlock(x, y-1, z, BlockDirt, 0)

	fallen := rng.Uint32()%80 == 0
	vineProbability := float32(0.75)
	if cfg.logMeta == 2 {
		vineProbability = 0
	}
	if !fallen && cfg.logMeta != 2 {
		if cfg.jungle {
			vineProbability = float32(1.0 / 3.0)
		} else if rng.Uint32()%12 == 0 {
			vineProbability = 1
		} else {
			vineProbability = 0
		}
	}

	trunkHeight := height
	if fallen {
		placeFallenClassicTrunk115(w, rng, x, y, z, height, cfg.logMeta)
		trunkHeight = 1
	}
	for dy := int32(0); dy < trunkHeight; dy++ {
		py := y + dy
		id := w.GetGeneratedBlock(x, py, z)
		if id != BlockAir && id != BlockLeaves && id != BlockLeaves2 && id != BlockGrass && id != BlockDirt {
			continue
		}
		w.SetGeneratedBlock(x, py, z, BlockLog, cfg.logMeta)
		if vineProbability > 0 {
			classicTreeVine115(w, rng, x, py, z, -1, 0, 8, vineProbability)
			classicTreeVine115(w, rng, x, py, z, 1, 0, 2, vineProbability)
			classicTreeVine115(w, rng, x, py, z, 0, -1, 1, vineProbability)
			classicTreeVine115(w, rng, x, py, z, 0, 1, 4, vineProbability)
		}
	}
	if fallen {

		return true
	}

	classicCrown115(w, rng, x, y, z, height, cfg.leavesMeta)
	if cfg.jungle {
		for yy := y + height - 3; yy <= y+height; yy++ {
			yOff := yy - (y + height)
			radius := int32(1 - yOff/2)
			for xx := x - radius; xx <= x+radius; xx++ {
				for zz := z - radius; zz <= z+radius; zz++ {
					addJungleVinesAroundLeaf115(w, rng, xx, yy, zz)
				}
			}
		}
		gate := rng.Uint32()
		if height >= 6 && gate%5 == 0 {
			addCocoaPlants115(w, rng, x, y, z, height)
		}
	}
	return true
}
