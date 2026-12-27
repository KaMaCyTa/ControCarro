//   _____            _             _____
//  / ____|          | |           / ____|
// | |     ___  _ __ | |_ _ __ ___| |     __ _ _ __ _ __ ___
// | |    / _ \| '_ \| __| '__/ _ \ |    / _` | '__| '__/ _ \
// | |___| (_) | | | | |_| | | (_) | |___| (_| | |  | | | (_) |
//  \_____\___/|_| |_|\__|_|  \___/ \_____\__,_|_|  |_|  \___/
// author: vk.com/kamacyta

package world

import "math"

func placeGroundBush115(w *World, rng *mtRandom, x, y, z int32) bool {

	for y > 1 {
		id := w.GetGeneratedBlock(x, y, z)
		if id != BlockAir && id != BlockLeaves && id != BlockLeaves2 {
			break
		}
		y--
	}
	ground := w.GetGeneratedBlock(x, y, z)
	if ground != BlockGrass && ground != BlockDirt {
		return false
	}
	y++
	w.SetGeneratedBlock(x, y, z, BlockLog, 3)

	for layer := int32(0); layer < 3; layer++ {
		yy := y + layer
		radius := int32(2 - layer)
		for xx := x - radius; xx <= x+radius; xx++ {
			for zz := z - radius; zz <= z+radius; zz++ {
				dx, dz := abs32(xx-x), abs32(zz-z)
				if dx == radius && dz == radius && radius != 0 && rng.Uint32()&1 == 0 {
					continue
				}
				if treeReplaceableV2(w.GetGeneratedBlock(xx, yy, zz)) {
					w.SetGeneratedBlock(xx, yy, zz, BlockLeaves, 3)
				}
			}
		}
	}
	return true
}

func addJungleVinesAroundLeaf115(w *World, rng *mtRandom, x, y, z int32) {
	if w.GetGeneratedBlock(x, y, z) != BlockLeaves {
		return
	}

	type vinePos struct{ x, z, meta int32 }
	for _, p := range []vinePos{
		{x - 1, z, 8},
		{x + 1, z, 2},
		{x, z - 1, 1},
		{x, z + 1, 4},
	} {
		if rng.Uint32()&3 == 0 && w.GetGeneratedBlock(p.x, y, p.z) == BlockAir {
			w.SetGeneratedBlock(p.x, y, p.z, BlockVine, p.meta)
		}
	}
}

func cocoaPos115(x, y, z int32, dir int) (int32, int32, int32) {
	switch dir & 3 {
	case 0:
		return x - 1, y, z
	case 1:
		return x + 1, y, z
	case 2:
		return x, y, z - 1
	default:
		return x, y, z + 1
	}
}

func addCocoaPlants115(w *World, rng *mtRandom, x, y, z, height int32) {

	for dir := 0; dir < 4; dir++ {
		if rng.Uint32()&3 != 0 {
			continue
		}
		cx, cy, cz := cocoaPos115(x, y+height-5, z, dir)
		if w.GetGeneratedBlock(cx, cy, cz) == BlockAir {
			age := int32(rng.Uint32() % 3)
			w.SetGeneratedBlock(cx, cy, cz, BlockCocoa, int32(dir)|(age<<2))
		}
	}
	for dir := 0; dir < 4; dir++ {
		if rng.Uint32()%3 != 0 {
			continue
		}
		cx, cy, cz := cocoaPos115(x, y+height-4, z, dir)
		if w.GetGeneratedBlock(cx, cy, cz) == BlockAir {
			age := int32(rng.Uint32() % 3)
			w.SetGeneratedBlock(cx, cy, cz, BlockCocoa, int32(dir)|(age<<2))
		}
	}
}

func placeJungleTree115(w *World, rng *mtRandom, x, y, z int32) bool {
	height := int32(4 + rng.Intn(7))
	return placeClassicTreeNative115(w, rng, x, y, z, height, classicTreeConfig115{
		logMeta: 3, leavesMeta: 3, jungle: true,
	})
}

func megaTreeHeight115(rng *mtRandom, baseHeight, interval int32) int32 {
	height := baseHeight + int32(rng.Uint32()%3)
	if interval >= 2 {
		height += int32(rng.Uint32() % uint32(interval))
	}
	return height
}

func placeMegaJungleDoubleLeafLayer115(w *World, x, y, z, radius int32) {

	r2 := radius * radius
	for dx := -radius; dx <= radius+1; dx++ {
		for dz := -radius; dz <= radius+1; dz++ {
			d00 := dx*dx + dz*dz
			d10 := (dx-1)*(dx-1) + dz*dz
			d11 := (dx-1)*(dx-1) + (dz-1)*(dz-1)
			d01 := dx*dx + (dz-1)*(dz-1)
			if d00 > r2 && d10 > r2 && d11 > r2 && d01 > r2 {
				continue
			}
			if treeReplaceableV2(w.GetGeneratedBlock(x+dx, y, z+dz)) {
				w.SetGeneratedBlock(x+dx, y, z+dz, BlockLeaves, 3)
			}
		}
	}
}

func placeMegaJungleSingleLeafLayer115(w *World, x, y, z, radius int32) {
	r2 := radius * radius
	for dx := -radius; dx <= radius; dx++ {
		for dz := -radius; dz <= radius; dz++ {
			if dx*dx+dz*dz > r2 {
				continue
			}
			if treeReplaceableV2(w.GetGeneratedBlock(x+dx, y, z+dz)) {
				w.SetGeneratedBlock(x+dx, y, z+dz, BlockLeaves, 3)
			}
		}
	}
}

func placeMegaJungleCrown115(w *World, x, y, z, radius int32) {

	placeMegaJungleDoubleLeafLayer115(w, x, y-2, z, radius+3)
	placeMegaJungleDoubleLeafLayer115(w, x, y-1, z, radius+2)
	placeMegaJungleDoubleLeafLayer115(w, x, y, z, radius+1)
}

func placeMegaJungleTree115(w *World, rng *mtRandom, x, y, z int32) bool {
	height := megaTreeHeight115(rng, 10, 20)
	if y < 1 || y+height+3 >= Height {
		return false
	}
	for _, g := range [][2]int32{{0, 0}, {1, 0}, {0, 1}, {1, 1}} {
		id := w.GetGeneratedBlock(x+g[0], y-1, z+g[1])
		if id != BlockGrass && id != BlockDirt {
			return false
		}
	}

	for dy := int32(0); dy <= height+1; dy++ {
		r := int32(2)
		if dy == 0 {
			r = 1
		}
		for dx := -r; dx <= r+1; dx++ {
			for dz := -r; dz <= r+1; dz++ {
				if !treeReplaceableV2(w.GetGeneratedBlock(x+dx, y+dy, z+dz)) {
					return false
				}
			}
		}
	}
	for _, g := range [][2]int32{{0, 0}, {1, 0}, {0, 1}, {1, 1}} {
		w.SetGeneratedBlock(x+g[0], y-1, z+g[1], BlockDirt, 0)
	}

	placeMegaJungleCrown115(w, x, y+height, z, 2)

	branchY := y + height - 2 - int32(rng.Uint32()&3)
	for branchY > y+height/2 {
		angle := rng.Float32() * float32(2*math.Pi)
		cosA := float32(math.Cos(float64(angle)))
		sinA := float32(math.Sin(float64(angle)))
		endX, endZ := x, z
		for step := int32(0); step < 5; step++ {
			px := x + int32(cosA*float32(step)+1.5)
			pz := z + int32(sinA*float32(step)+1.5)
			py := branchY - 3 + step/2
			endX, endZ = px, pz
			if treeReplaceableV2(w.GetGeneratedBlock(px, py, pz)) {
				w.SetGeneratedBlock(px, py, pz, BlockLog, 3)
			}
		}

		crownWord := rng.Uint32()
		layers := int32(2 + (crownWord & 1))
		startY := branchY + 1 - layers
		for r := layers; r >= 1; r-- {
			placeMegaJungleSingleLeafLayer115(w, endX, startY+(layers-r), endZ, r)
		}
		branchY -= 2 + int32(rng.Uint32()&3)
	}

	for dy := int32(0); dy < height; dy++ {
		for _, g := range [][2]int32{{0, 0}, {1, 0}, {0, 1}, {1, 1}} {
			px, pz := x+g[0], z+g[1]
			if treeReplaceableV2(w.GetGeneratedBlock(px, y+dy, pz)) {
				w.SetGeneratedBlock(px, y+dy, pz, BlockLog, 3)
			}
		}

		if dy > 0 {
			if rng.Uint32()%3 != 0 && w.GetGeneratedBlock(x-1, y+dy, z) == BlockAir {
				w.SetGeneratedBlock(x-1, y+dy, z, BlockVine, 8)
			}
			if rng.Uint32()%3 != 0 && w.GetGeneratedBlock(x+2, y+dy, z+1) == BlockAir {
				w.SetGeneratedBlock(x+2, y+dy, z+1, BlockVine, 2)
			}
			if rng.Uint32()%3 != 0 && w.GetGeneratedBlock(x, y+dy, z-1) == BlockAir {
				w.SetGeneratedBlock(x, y+dy, z-1, BlockVine, 1)
			}
			if rng.Uint32()%3 != 0 && w.GetGeneratedBlock(x+1, y+dy, z+2) == BlockAir {
				w.SetGeneratedBlock(x+1, y+dy, z+2, BlockVine, 4)
			}
		}
	}
	return true
}

func placeMelonFeature115(w *World, rng *mtRandom, ox, oy, oz int32) bool {
	placed := false
	for i := 0; i < 64; i++ {
		za, zb := rng.Uint32(), rng.Uint32()
		ya, yb := rng.Uint32(), rng.Uint32()
		xa, xb := rng.Uint32(), rng.Uint32()

		x := ox + int32(xa&7) - int32(xb&7)
		y := oy + int32(ya&3) - int32(yb&3)
		z := oz + int32(za&7) - int32(zb&7)
		if y < 1 || y >= Height || w.GetGeneratedBlock(x, y, z) != BlockAir {
			continue
		}
		if w.GetGeneratedBlock(x, y-1, z) != BlockGrass {
			continue
		}
		w.SetGeneratedBlock(x, y, z, BlockMelon, 0)
		placed = true
	}
	return placed
}

func vineAttachable115(id int32) bool {
	switch id {
	case BlockAir, BlockWater, BlockWaterFlowing, BlockLava, BlockLavaFlowing,
		BlockLeaves, BlockLeaves2, BlockVine, BlockTallGrass, BlockDoublePlant,
		BlockDandelion, BlockRedFlower, BlockDeadBush, BlockSnowLayer:
		return false
	default:
		return true
	}
}

func placeVinesFeature115(w *World, rng *mtRandom, ox, oy, oz int32) bool {
	x, z := ox, oz
	for y := oy; y < Height; y++ {
		if w.GetGeneratedBlock(x, y, z) == BlockAir {

			type face struct{ dx, dz, meta int32 }
			for _, f := range []face{{0, -1, 1}, {0, 1, 4}, {-1, 0, 8}, {1, 0, 2}} {
				if vineAttachable115(w.GetGeneratedBlock(x+f.dx, y, z+f.dz)) {
					w.SetGeneratedBlock(x, y, z, BlockVine, f.meta)
					break
				}
			}
		} else {
			x = ox + int32(rng.Uint32()&3) - int32(rng.Uint32()&3)
			z = oz + int32(rng.Uint32()&3) - int32(rng.Uint32()&3)
		}
	}
	return true
}

func populateJunglePostDecoration115(w *World, rng *mtRandom, cx, cz int32, biome byte) {
	base := byte(baseBiome115(int(biome)))
	if base != BiomeJungle && base != BiomeJungleHills && base != BiomeJungleEdge {
		return
	}

	x := cx*16 + int32(rng.Uint32()&15)
	z := cz*16 + int32(rng.Uint32()&15)
	h := aboveTopSolidGeneratedY115(w, x, z)
	y := int32(0)
	if h > 0 {
		y = int32(rng.Uint32() % uint32(h*2))
	}
	placeMelonFeature115(w, rng, x, y, z)

	for i := 0; i < 50; i++ {
		vx := cx*16 + 8 + int32(rng.Uint32()&15)
		vz := cz*16 + 8 + int32(rng.Uint32()&15)
		placeVinesFeature115(w, rng, vx, 64, vz)
	}
}
