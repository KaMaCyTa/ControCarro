//   _____            _             _____
//  / ____|          | |           / ____|
// | |     ___  _ __ | |_ _ __ ___| |     __ _ _ __ _ __ ___
// | |    / _ \| '_ \| __| '__/ _ \ |    / _` | '__| '__/ _ \
// | |___| (_) | | | | |_| | | (_) | |___| (_| | |  | | | (_) |
//  \_____\___/|_| |_|\__|_|  \___/ \_____\__,_|_|  |_|  \___/
// author: vk.com/kamacyta

package world

import "math"

func isRoofedForest115(biome byte) bool {
	return baseBiome115(int(biome)) == int(BiomeRoofedForest)
}

func populateForestPreDecoration115(w *World, rng *mtRandom, cx, cz int32, biome byte) {
	base := byte(baseBiome115(int(biome)))
	if base != BiomeForest && base != BiomeForestHills && base != BiomeRoofedForest {
		return
	}

	if base == BiomeRoofedForest {
		populateRoofedForestDense115(w, rng, cx, cz, biome)
	}
	populateForestDoublePlants115(w, rng, cx, cz, biome)
}

func populateRoofedForestDense115(w *World, rng *mtRandom, cx, cz int32, biome byte) {
	for gx := int32(1); gx < 17; gx += 4 {
		for gz := int32(1); gz < 17; gz += 4 {
			x := cx*16 + gx + int32(rng.Uint32()%3)
			z := cz*16 + gz + int32(rng.Uint32()%3)
			y := aboveTopSolidGeneratedY115(w, x, z)
			if rng.Uint32()%20 == 0 {
				placeHugeMushroom115(w, rng, x, y, z, -1)
				continue
			}
			kind := biomeTreeFeature115(biome, rng)
			placeTreeFeature115(w, rng, kind, x, y, z)
		}
	}
}

func populateForestDoublePlants115(w *World, rng *mtRandom, cx, cz int32, biome byte) {
	offset := int32(-3)
	if biome == 132 {
		offset = -1
	}
	count := int32(rng.Uint32()%5) + offset
	for i := int32(0); i < count; i++ {
		var subtype byte = 5
		switch rng.Uint32() % 3 {
		case 0:
			subtype = 1
		case 1:
			subtype = 4
		}

		for try := 0; try < 4; try++ {
			x := cx*16 + int32(rng.Uint32()&15)
			z := cz*16 + int32(rng.Uint32()&15)
			bound := aboveTopSolidGeneratedY115(w, x, z) + 32
			y := int32(0)
			if bound > 0 {
				y = int32(rng.Uint32() % uint32(bound))
			}
			if placeDoublePlantFeature115(w, rng, x, y, z, subtype) {
				break
			}
		}
	}
}

func megaTaigaSubtype115(biome byte) int {
	base := baseBiome115(int(biome))
	if base != int(BiomeMegaTaiga) && base != int(BiomeMegaTaigaHills) {
		return 0
	}

	if biome == 160 || biome == 161 {
		return 2
	}
	return 1
}

func populateMegaTaigaPreDecoration115(w *World, rng *mtRandom, cx, cz int32, biome byte) {
	if megaTaigaSubtype115(biome) == 0 {
		return
	}
	count := int(rng.Uint32() % 3)
	for i := 0; i < count; i++ {
		x := cx*16 + int32(rng.Uint32()&15)
		z := cz*16 + int32(rng.Uint32()&15)
		y := aboveTopSolidGeneratedY115(w, x, z)
		placeBlockBlob115(w, rng, x, y, z, BlockMossStone, 0, 0)
	}

	x := cx*16 + int32(rng.Uint32()&15)
	z := cz*16 + int32(rng.Uint32()&15)
	y := aboveTopSolidGeneratedY115(w, x, z)
	placeDoublePlantFeature115(w, rng, x, y, z, 3)
}

func megaTaigaSurface115(biome byte, noise float64) (id, meta byte, special bool) {
	if megaTaigaSubtype115(biome) == 0 {
		return 0, 0, false
	}
	if float32(noise) > float32(1.75) {
		return BlockDirt, 1, true
	}
	if float64(float32(noise)) > -0.95 {
		return BlockDirt, 2, true
	}
	return BlockGrass, 0, true
}

func placeBlockBlob115(w *World, rng *mtRandom, x, y, z int32, id, meta int32, radius int32) bool {
	if y < 4 {
		return false
	}

	for y > 3 {
		below := w.GetGeneratedBlock(x, y-1, z)
		if below == BlockGrass || below == BlockDirt || below == BlockStone {
			break
		}
		y--
	}
	if y <= 3 {
		return false
	}

	for pass := 0; pass < 3; pass++ {
		rx := radius + int32(rng.Uint32()&1)
		ry := radius + int32(rng.Uint32()&1)
		rz := radius + int32(rng.Uint32()&1)
		threshold := (float64(rx+ry+rz)/3.0 + 0.5)
		threshold *= threshold
		for bx := x - rx; bx <= x+rx; bx++ {
			for by := y - ry; by <= y+ry; by++ {
				if by < 0 || by >= Height {
					continue
				}
				for bz := z - rz; bz <= z+rz; bz++ {
					dx, dy, dz := float64(bx-x), float64(by-y), float64(bz-z)
					if dx*dx+dy*dy+dz*dz <= threshold {
						w.SetGeneratedBlock(bx, by, bz, id, meta)
					}
				}
			}
		}

		bound := uint32(2 + 2*radius)
		if bound == 0 {
			bound = 1
		}
		x += int32(rng.Uint32()%bound) - radius - 1
		y -= int32(rng.Uint32() & 1)
		z += int32(rng.Uint32()%bound) - radius - 1
	}
	return true
}

var horizontalDX115 = [4]int32{0, 1, 0, -1}
var horizontalDZ115 = [4]int32{-1, 0, 1, 0}

func canGrowRoofTree115(w *World, x, y, z, height int32) bool {
	if y < 1 || y+height+2 >= Height {
		return false
	}
	for dx := int32(0); dx <= 1; dx++ {
		for dz := int32(0); dz <= 1; dz++ {
			ground := w.GetGeneratedBlock(x+dx, y-1, z+dz)
			if ground != BlockGrass && ground != BlockDirt {
				return false
			}
		}
	}
	for yy := y; yy <= y+height+1; yy++ {
		r := int32(1)
		if yy == y {
			r = 0
		} else if yy >= y+height-1 {
			r = 2
		}
		for dx := -r; dx <= r+1; dx++ {
			for dz := -r; dz <= r+1; dz++ {
				if !treeReplaceableV2(w.GetGeneratedBlock(x+dx, yy, z+dz)) {
					return false
				}
			}
		}
	}
	return true
}

func canGrowTwoByTwoTree115(w *World, x, y, z, height, crownRadius int32) bool {
	if y < 1 || y+height+2 >= Height {
		return false
	}
	for dx := int32(0); dx <= 1; dx++ {
		for dz := int32(0); dz <= 1; dz++ {
			ground := w.GetGeneratedBlock(x+dx, y-1, z+dz)
			if ground != BlockGrass && ground != BlockDirt {
				return false
			}
		}
	}
	for yy := y; yy <= y+height+1; yy++ {
		r := int32(0)
		if yy >= y+height-2 {
			r = crownRadius
		}
		for dx := -r; dx <= r+1; dx++ {
			for dz := -r; dz <= r+1; dz++ {
				id := w.GetGeneratedBlock(x+dx, yy, z+dz)
				if !treeReplaceableV2(id) {
					return false
				}
			}
		}
	}
	return true
}

func placeLeaf2IfReplaceable115(w *World, x, y, z int32, meta int32) {
	if y >= 0 && y < Height && treeReplaceableV2(w.GetGeneratedBlock(x, y, z)) {
		w.SetGeneratedBlock(x, y, z, BlockLeaves2, meta)
	}
}

func placeRoofTreeVine115(w *World, rng *mtRandom, x, y, z, dx, dz, meta int32, enabled bool) {
	if !enabled || rng.Uint32()%7 == 0 {
		return
	}
	px, pz := x+dx, z+dz
	if w.GetGeneratedBlock(px, y, pz) == BlockAir {
		w.SetGeneratedBlock(px, y, pz, BlockVine, meta)
	}
}

func placeRoofTreeLog115(w *World, rng *mtRandom, x, y, z int32, enabled bool, faces [][3]int32) {
	if !treeReplaceableV2(w.GetGeneratedBlock(x, y, z)) {
		return
	}
	w.SetGeneratedBlock(x, y, z, BlockLog2, 1)
	for _, f := range faces {
		placeRoofTreeVine115(w, rng, x, y, z, f[0], f[1], f[2], enabled)
	}
}

func placeRoofTreeLeaves115(w *World, rng *mtRandom, leafX, topY, leafZ, baseX, baseZ int32) {
	leaf := func(x, y, z int32) { placeLeaf2IfReplaceable115(w, x, y, z, 1) }

	for dx := int32(-2); dx <= 0; dx++ {
		for dz := int32(-2); dz <= 0; dz++ {
			leaf(leafX+dx, topY-1, leafZ+dz)
			leaf(leafX+1-dx, topY-1, leafZ+dz)
			leaf(leafX+dx, topY-1, leafZ+1-dz)
			leaf(leafX+1-dx, topY-1, leafZ+1-dz)

			if (dx > -2 || dz > -1) && (dx != -1 || dz != -2) {
				leaf(leafX+dx, topY+1, leafZ+dz)
				leaf(leafX+1-dx, topY+1, leafZ+dz)
				leaf(leafX+dx, topY+1, leafZ+1-dz)
				leaf(leafX+1-dx, topY+1, leafZ+1-dz)
			}
		}
	}

	if rng.Uint32()&0x08000000 != 0 {
		leaf(leafX, topY+2, leafZ)
		leaf(leafX+1, topY+2, leafZ)
		leaf(leafX+1, topY+2, leafZ+1)
		leaf(leafX, topY+2, leafZ+1)
	}

	for dx := int32(-3); dx <= 4; dx++ {
		for dz := int32(-3); dz <= 4; dz++ {
			if (dx == -3 || dx == 4) && (dz == -3 || dz == 4) {
				continue
			}
			if abs32(dx) < 3 || abs32(dz) < 3 {
				leaf(leafX+dx, topY, leafZ+dz)
			}
		}
	}

	for dx := int32(-1); dx <= 2; dx++ {
		for dz := int32(-1); dz <= 2; dz++ {
			if dx >= 0 && dx <= 1 && dz >= 0 && dz <= 1 {
				continue
			}
			if rng.Uint32()%3 != 0 {
				continue
			}
			length := int32(2 + rng.Uint32()%3)
			for l := int32(0); l < length; l++ {
				px, py, pz := baseX+dx, topY-l-1, baseZ+dz
				if treeReplaceableV2(w.GetGeneratedBlock(px, py, pz)) {
					w.SetGeneratedBlock(px, py, pz, BlockLog2, 1)
				}
			}
			for lx := int32(-1); lx <= 1; lx++ {
				for lz := int32(-1); lz <= 1; lz++ {
					leaf(leafX+dx+lx, topY, leafZ+dz+lz)
				}
			}
			for lx := int32(-2); lx <= 2; lx++ {
				for lz := int32(-2); lz <= 2; lz++ {
					if abs32(lx) == 2 && abs32(lz) == 2 {
						continue
					}
					leaf(leafX+dx+lx, topY-1, leafZ+dz+lz)
				}
			}
		}
	}
}

func placeRoofTree115(w *World, rng *mtRandom, x, y, z int32) bool {
	height := int32(6 + rng.Uint32()%3 + (rng.Uint32() & 1))
	if !canGrowRoofTree115(w, x, y, z, height) {
		return false
	}
	for dx := int32(0); dx <= 1; dx++ {
		for dz := int32(0); dz <= 1; dz++ {
			w.SetGeneratedBlock(x+dx, y-1, z+dz, BlockDirt, 0)
		}
	}

	dir := int32(rng.Uint32() & 3)
	bendStart := height - int32(rng.Uint32()&3)
	bendLeft := int32(2 - rng.Uint32()%3)
	vineEnabled := rng.Uint32()%10 == 0
	leafX, leafZ := x, z

	westNorth := [][3]int32{{-1, 0, 8}, {0, -1, 1}}
	eastNorth := [][3]int32{{1, 0, 2}, {0, -1, 1}}
	eastSouth := [][3]int32{{1, 0, 2}, {0, 1, 4}}
	westSouth := [][3]int32{{-1, 0, 8}, {0, 1, 4}}

	for dy := int32(0); dy < height; dy++ {
		if dy >= bendStart && bendLeft > 0 {
			leafX += horizontalDX115[dir]
			leafZ += horizontalDZ115[dir]
			bendLeft--
		}
		py := y + dy

		if !treeReplaceableV2(w.GetGeneratedBlock(leafX, py, leafZ)) {
			continue
		}
		placeRoofTreeLog115(w, rng, x, py, z, vineEnabled, westNorth)
		placeRoofTreeLog115(w, rng, x+1, py, z, vineEnabled, eastNorth)
		placeRoofTreeLog115(w, rng, x+1, py, z+1, vineEnabled, eastSouth)
		placeRoofTreeLog115(w, rng, x, py, z+1, vineEnabled, westSouth)
	}

	placeRoofTreeLeaves115(w, rng, leafX, y+height-1, leafZ, x, z)
	return true
}

func placeMegaLeafLayer115(w *World, x, y, z, radius int32) {
	for dx := -radius; dx <= radius+1; dx++ {
		for dz := -radius; dz <= radius+1; dz++ {

			if radius > 0 && (dx == -radius || dx == radius+1) && (dz == -radius || dz == radius+1) {
				continue
			}
			if treeReplaceableV2(w.GetGeneratedBlock(x+dx, y, z+dz)) {
				w.SetGeneratedBlock(x+dx, y, z+dz, BlockLeaves, 1)
			}
		}
	}
}

func placeMegaPineTree115(w *World, rng *mtRandom, x, y, z int32, megaSpruce bool) bool {
	height := int32(13 + rng.Intn(3) + rng.Intn(15))
	if !canGrowTwoByTwoTree115(w, x, y, z, height, 4) {
		return false
	}
	for dx := int32(0); dx <= 1; dx++ {
		for dz := int32(0); dz <= 1; dz++ {
			w.SetGeneratedBlock(x+dx, y-1, z+dz, BlockDirt, 0)
		}
	}

	crownRoll := int32(rng.Intn(5))
	crownHeight := int32(3) + crownRoll
	if megaSpruce {
		crownHeight = int32(13) + crownRoll
	}
	if crownHeight > height {
		crownHeight = height
	}
	lastRadius := int32(-1)
	for layer := int32(0); layer <= crownHeight; layer++ {
		yy := y + height - layer
		radius := int32(math.Floor(float64(layer) / float64(crownHeight) * 3.5))
		if layer > 0 && radius == lastRadius && yy&1 == 0 {
			radius++
		}
		placeMegaLeafLayer115(w, x, yy, z, radius)
		lastRadius = radius
	}

	for dy := int32(0); dy < height; dy++ {
		yy := y + dy
		for dx := int32(0); dx <= 1; dx++ {
			for dz := int32(0); dz <= 1; dz++ {
				id := w.GetGeneratedBlock(x+dx, yy, z+dz)
				if treeReplaceableV2(id) {
					w.SetGeneratedBlock(x+dx, yy, z+dz, BlockLog, 1)
				}
			}
		}
	}
	postPlaceMegaPine115(w, rng, x, y, z)
	return true
}

func makePodzolAt115(w *World, x, y, z int32) {
	for dy := int32(2); dy >= -3; dy-- {
		py := y + dy
		if py < 0 || py >= Height {
			continue
		}
		id := w.GetGeneratedBlock(x, py, z)
		if id == BlockGrass || id == BlockDirt {
			w.SetGeneratedBlock(x, py, z, BlockDirt, 2)
			return
		}
		if id != BlockAir && dy < 0 {
			return
		}
	}
}

func placePodzolCircle115(w *World, x, y, z int32) {
	for dx := int32(-2); dx <= 2; dx++ {
		for dz := int32(-2); dz <= 2; dz++ {
			if abs32(dx) == 2 && abs32(dz) == 2 {
				continue
			}
			makePodzolAt115(w, x+dx, y, z+dz)
		}
	}
}

func postPlaceMegaPine115(w *World, rng *mtRandom, x, y, z int32) {
	placePodzolCircle115(w, x-1, y, z-1)
	placePodzolCircle115(w, x+2, y, z-1)
	placePodzolCircle115(w, x-1, y, z+2)
	placePodzolCircle115(w, x+2, y, z+2)
	for i := 0; i < 5; i++ {
		raw := rng.Uint32()
		xb := int32(raw & 7)
		zb := int32((raw & 0x3f) >> 3)

		if xb != 0 && xb != 7 && zb != 0 && zb != 7 {
			continue
		}
		placePodzolCircle115(w, x+xb-3, y, z+zb-3)
	}
}

func placeHugeMushroom115(w *World, rng *mtRandom, x, y, z int32, mushroomType int) bool {
	if mushroomType < 0 {
		mushroomType = int(rng.Uint32() & 1)
	}
	height := int32((rng.Uint32() % 3) | 4)
	if rng.Uint32()%12 == 0 {
		height *= 2
	}
	if y < 1 || y+height+2 >= Height {
		return false
	}
	ground := w.GetGeneratedBlock(x, y-1, z)
	if ground != BlockGrass && ground != BlockDirt && ground != BlockMycelium {
		return false
	}

	for yy := y; yy <= y+height; yy++ {
		radius := int32(0)
		if yy >= y+height-3 {
			radius = 3
		}
		for dx := -radius; dx <= radius; dx++ {
			for dz := -radius; dz <= radius; dz++ {
				id := w.GetGeneratedBlock(x+dx, yy, z+dz)
				if id != BlockAir && id != BlockLeaves && id != BlockLeaves2 {
					return false
				}
			}
		}
	}

	capID := int32(BlockBrownMushroomBlock)
	capStart := y + height
	if mushroomType == 1 {
		capID = BlockRedMushroomBlock
		capStart = y + height - 3
	}
	topY := y + height
	for yy := capStart; yy <= topY; yy++ {
		radius := int32(1)
		if yy < topY {
			radius = 2
		}
		if mushroomType == 0 {
			radius = 3
		}
		minX, maxX := -radius, radius
		minZ, maxZ := -radius, radius
		for dx := minX; dx <= maxX; dx++ {
			for dz := minZ; dz <= maxZ; dz++ {
				meta, place := hugeMushroomCapState115(dx, dz, minX, maxX, minZ, maxZ, mushroomType, yy, topY)
				if !place {
					continue
				}
				px, pz := x+dx, z+dz
				id := w.GetGeneratedBlock(px, yy, pz)
				if treeReplaceableV2(id) || id == BlockAir {
					w.SetGeneratedBlock(px, yy, pz, capID, meta)
				}
			}
		}
	}
	for dy := int32(0); dy < height; dy++ {
		py := y + dy
		id := w.GetGeneratedBlock(x, py, z)
		if id == BlockAir || id == BlockLeaves || id == BlockLeaves2 {
			w.SetGeneratedBlock(x, py, z, capID, 10)
		}
	}
	return true
}

func hugeMushroomCapState115(dx, dz, minX, maxX, minZ, maxZ int32, mushroomType int, y, topY int32) (int32, bool) {
	meta := int32(5)
	if dx == minX {
		meta--
	} else if dx == maxX {
		meta++
	}
	if dz == minZ {
		meta -= 3
	} else if dz == maxZ {
		meta += 3
	}

	if mushroomType == 0 || y < topY {
		if (dx == minX || dx == maxX) && (dz == minZ || dz == maxZ) {
			return 0, false
		}
		if dx == minX+1 && dz == minZ {
			meta = 1
		} else if dx == minX && dz == minZ+1 {
			meta = 1
		} else if dx == maxX-1 && dz == minZ {
			meta = 3
		} else if dx == maxX && dz == minZ+1 {
			meta = 3
		} else if dx == minX+1 && dz == maxZ {
			meta = 7
		} else if dx == minX && dz == maxZ-1 {
			meta = 7
		} else if dx == maxX-1 && dz == maxZ {
			meta = 9
		} else if dx == maxX && dz == maxZ-1 {
			meta = 9
		}
		if meta == 5 && y < topY {
			return 0, false
		}
	}
	return meta, true
}
