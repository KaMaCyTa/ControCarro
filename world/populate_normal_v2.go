//   _____            _             _____
//  / ____|          | |           / ____|
// | |     ___  _ __ | |_ _ __ ___| |     __ _ _ __ _ __ ___
// | |    / _ \| '_ \| __| '__/ _ \ |    / _` | '__| '__/ _ \
// | |___| (_) | | | | |_| | | (_) | |___| (_| | |  | | | (_) |
//  \_____\___/|_| |_|\__|_|  \___/ \_____\__,_|_|  |_|  \___/
// author: vk.com/kamacyta

package world

import "math"

type oreSpec struct {
	id       int32
	meta     int32
	clusters int
	size     int
	minY     int32
	maxY     int32
}

var overworldOres115 = []oreSpec{
	{id: BlockDirt, meta: 0, clusters: 10, size: 33, minY: 0, maxY: 128},
	{id: BlockGravel, meta: 0, clusters: 8, size: 33, minY: 0, maxY: 128},
	{id: BlockStone, meta: 3, clusters: 10, size: 33, minY: 0, maxY: 80},
	{id: BlockStone, meta: 1, clusters: 10, size: 33, minY: 0, maxY: 80},
	{id: BlockStone, meta: 5, clusters: 10, size: 33, minY: 0, maxY: 80},
	{id: BlockCoalOre, meta: 0, clusters: 20, size: 17, minY: 0, maxY: 128},
	{id: BlockIronOre, meta: 0, clusters: 20, size: 9, minY: 0, maxY: 64},
	{id: BlockGoldOre, meta: 0, clusters: 2, size: 9, minY: 0, maxY: 32},
	{id: BlockRedstoneOre, meta: 0, clusters: 8, size: 8, minY: 0, maxY: 16},
	{id: BlockDiamondOre, meta: 0, clusters: 1, size: 8, minY: 0, maxY: 16},
}

var plainsDecorationNoise115 = newPerlinSimplexNoise115(newMTRandom(2345), 1)

func plainsDecorationMode115(cx, cz int32) (special bool, flowers, grass int) {

	x := float64(float32(float32(cx*16+8) * float32(0.005)))
	z := float64(float32(float32(cz*16+8) * float32(0.005)))
	if plainsDecorationNoise115.value2D(x, z) < -0.8 {
		return true, 15, 5
	}
	return false, 4, 10
}

func plainsDecorationCounts115(cx, cz int32) (flowers, grass int) {
	_, flowers, grass = plainsDecorationMode115(cx, cz)
	return flowers, grass
}

func populateNormalV2(w *World, seed int64, cx, cz int32) {

	for dx := int32(-1); dx <= 1; dx++ {
		for dz := int32(-1); dz <= 1; dz++ {
			_ = w.chunkForGenerated(cx+dx, cz+dz)
		}
	}

	rng := populationRandom115(seed, cx, cz)

	centerBiome := w.GeneratedBiome(cx*16+8, cz*16+8)
	populateLakes115(w, seed, cx, cz, centerBiome)

	rng = populationRandom115(seed, cx, cz)

	baseCenterBiome := baseBiome115(int(centerBiome))
	if baseCenterBiome == int(BiomePlains) {
		special, _, _ := plainsDecorationMode115(cx, cz)
		if !special {
			populatePlainsDoublePlants115(w, rng, cx, cz, 7, 2)
		}

		if centerBiome == BiomeSunflowerPlains {
			populatePlainsDoublePlants115(w, rng, cx, cz, 10, 0)
		}
	}

	if baseCenterBiome == int(BiomeSavanna) || baseCenterBiome == int(BiomeSavannaPlateau) {
		populatePlainsDoublePlants115(w, rng, cx, cz, 1, 2)
	}

	populateForestPreDecoration115(w, rng, cx, cz, centerBiome)
	populateMegaTaigaPreDecoration115(w, rng, cx, cz, centerBiome)
	populateIceSpikesPreDecoration115(w, rng, cx, cz, centerBiome)

	populateOresV2(w, rng, cx, cz)
	populateSurfacePatches115(w, rng, cx, cz)
	populateTreesV2(w, rng, cx, cz)

	profile, _ := biomeDecoratorProfileFor115(centerBiome, cx, cz)
	populateBiomeVegetation115(w, rng, cx, cz, centerBiome, profile)
	populateSprings115(w, rng, cx, cz)
	populateJunglePostDecoration115(w, rng, cx, cz, centerBiome)
	populateExtremeHillsPostDecoration115(w, rng, cx, cz, centerBiome)
	populateSnowV2(w, cx, cz)
}

type populationRNG interface {
	Intn(int) int
	Float64() float64
}

func populateOresV2(w *World, rng *mtRandom, cx, cz int32) {

	for i, ore := range overworldOres115 {
		populateOreDepthSpan115(w, rng, cx, cz, ore)
		if i == 1 && rng.Uint32()&15 == 0 {
			populateOreDepthSpan115(w, rng, cx, cz, oreSpec{
				id: BlockGravel, meta: 0, clusters: 80, size: 33, minY: 0, maxY: 50,
			})
		}
	}

	x := cx*16 + int32(rng.Uint32()&15)
	y := int32(rng.Uint32()%16 + rng.Uint32()%16)
	z := cz*16 + int32(rng.Uint32()&15)
	placeOreVeinV2(w, rng, x, y, z, BlockLapisOre, 0, 7)
}

func populateOreDepthSpan115(w *World, rng *mtRandom, cx, cz int32, ore oreSpec) {
	span := ore.maxY - ore.minY
	if span <= 0 {
		return
	}
	for i := 0; i < ore.clusters; i++ {
		x := cx*16 + int32(rng.Uint32()&15)
		z := cz*16 + int32(rng.Uint32()&15)
		y := ore.minY + int32(rng.Uint32()%uint32(span))
		placeOreVeinV2(w, rng, x, y, z, ore.id, ore.meta, ore.size)
	}
}

func placeOreVeinV2(w *World, rng *mtRandom, x, y, z int32, id, meta int32, size int) {

	if size <= 0 {
		return
	}
	const invU32 = float64(1.0 / 4294967296.0)
	pi115 := float32(3.1415927410125732)
	angle := float32(float64(rng.Uint32())*invU32) * pi115
	sinA := float32(math.Sin(float64(angle)))
	cosA := float32(math.Cos(float64(angle)))
	sz := float32(size)

	x1 := float32(x) + 8 + sinA*sz*0.125
	x2 := float32(x) + 8 - sinA*sz*0.125
	z1 := float32(z) + 8 + cosA*sz*0.125
	z2 := float32(z) + 8 - cosA*sz*0.125
	y1 := float32(y + int32(rng.Uint32()%3) - 2)
	y2 := float32(y + int32(rng.Uint32()%3) - 2)
	invSize := float32(1.0) / sz

	for step := 0; step < size; step++ {
		t := float32(step) * invSize
		cx := x1 + (x2-x1)*t
		cy := y1 + (y2-y1)*t
		cz := z1 + (z2-z1)*t

		sinT := float32(math.Sin(float64(t * pi115)))
		randomScale := float32(float64(rng.Uint32()) * invU32)
		diameter := randomScale*sz*float32(0.0625)*(sinT+1) + 1
		radius := diameter * 0.5
		radius2 := radius * radius

		minX := int32(math.Floor(float64(cx - radius)))
		maxX := int32(math.Floor(float64(cx + radius)))
		minY := int32(math.Floor(float64(cy - radius)))
		maxY := int32(math.Floor(float64(cy + radius)))
		minZ := int32(math.Floor(float64(cz - radius)))
		maxZ := int32(math.Floor(float64(cz + radius)))

		for bx := minX; bx <= maxX; bx++ {
			dx := float32(bx) + 0.5 - cx
			dx2 := dx * dx
			if dx2 >= radius2 {
				continue
			}
			for by := minY; by <= maxY; by++ {
				if by < 0 || by >= Height {
					continue
				}
				dy := float32(by) + 0.5 - cy
				dxy2 := dx2 + dy*dy
				if dxy2 >= radius2 {
					continue
				}
				for bz := minZ; bz <= maxZ; bz++ {
					dz := float32(bz) + 0.5 - cz
					if dxy2+dz*dz >= radius2 {
						continue
					}

					if w.GetGeneratedBlock(bx, by, bz) == BlockStone {
						w.SetGeneratedBlock(bx, by, bz, id, meta)
					}
				}
			}
		}
	}
}

func populateTreesV2(w *World, rng *mtRandom, cx, cz int32) {

	biome := w.GeneratedBiome(cx*16+8, cz*16+8)
	density := treeDensity115(biome)
	attempts := decoratorTreeCount115(rng, density)
	for i := 0; i < attempts; i++ {
		kind := biomeTreeFeature115(biome, rng)

		x := cx*16 + 1 + int32(rng.Uint32()%14)
		z := cz*16 + 1 + int32(rng.Uint32()%14)
		y := highestPlantableYV2(w, x, z)
		if y < 1 {
			continue
		}
		placeTreeFeature115(w, rng, kind, x, y, z)
	}
}

func aboveTopSolidGeneratedY115(w *World, x, z int32) int32 {
	for y := int32(Height - 1); y >= 0; y-- {
		id := w.GetGeneratedBlock(x, y, z)
		switch id {
		case BlockAir, BlockTallGrass, BlockDoublePlant, BlockSnowLayer, BlockDandelion, BlockRedFlower, BlockDeadBush:
			continue
		default:
			return y + 1
		}
	}
	return 0
}

func highestPlantableYV2(w *World, x, z int32) int32 {
	for y := w.HighestGeneratedBlock(x, z); y > 0; y-- {
		id := w.GetGeneratedBlock(x, y, z)
		if id == BlockGrass || id == BlockDirt {
			return y + 1
		}
		if id != BlockAir && id != BlockSnowLayer && id != BlockTallGrass && id != BlockDoublePlant && id != BlockDandelion && id != BlockRedFlower && id != BlockDeadBush {
			return -1
		}
	}
	return -1
}

func treeReplaceableV2(id int32) bool {
	switch id {
	case BlockAir, BlockLeaves, BlockLeaves2, BlockTallGrass, BlockDoublePlant, BlockSnowLayer, BlockDandelion, BlockRedFlower, BlockDeadBush:
		return true
	default:
		return false
	}
}

func canGrowTreeV2(w *World, x, y, z int32, height, radius int32) bool {
	if y < 1 || y+height+2 >= Height {
		return false
	}
	ground := w.GetGeneratedBlock(x, y-1, z)
	if ground != BlockGrass && ground != BlockDirt {
		return false
	}
	for yy := y; yy <= y+height+1; yy++ {
		r := int32(0)
		if yy >= y+height-2 {
			r = radius
		}
		for dx := -r; dx <= r; dx++ {
			for dz := -r; dz <= r; dz++ {
				if !treeReplaceableV2(w.GetGeneratedBlock(x+dx, yy, z+dz)) {
					return false
				}
			}
		}
	}
	return true
}

func placeBroadleafTreeV2(w *World, rng populationRNG, x, y, z int32, woodMeta int32) bool {
	height := int32(4 + rng.Intn(3))
	if !canGrowTreeV2(w, x, y, z, height, 2) {
		return false
	}
	w.SetGeneratedBlock(x, y-1, z, BlockDirt, 0)
	for yy := y + height - 3; yy <= y+height; yy++ {
		layer := yy - (y + height)
		r := int32(1 - layer/2)
		if r < 1 {
			r = 1
		}
		if r > 2 {
			r = 2
		}
		for dx := -r; dx <= r; dx++ {
			for dz := -r; dz <= r; dz++ {
				if r == 2 && abs32(dx) == 2 && abs32(dz) == 2 && rng.Intn(2) == 0 {
					continue
				}
				if treeReplaceableV2(w.GetGeneratedBlock(x+dx, yy, z+dz)) {
					w.SetGeneratedBlock(x+dx, yy, z+dz, BlockLeaves, woodMeta)
				}
			}
		}
	}
	for dy := int32(0); dy < height; dy++ {
		w.SetGeneratedBlock(x, y+dy, z, BlockLog, woodMeta)
	}
	return true
}

func placeSpruceTreeV2(w *World, rng populationRNG, x, y, z int32) bool {
	height := int32(6 + rng.Intn(4))
	if !canGrowTreeV2(w, x, y, z, height, 2) {
		return false
	}
	w.SetGeneratedBlock(x, y-1, z, BlockDirt, 0)
	leafStart := y + height - int32(4+rng.Intn(2))
	for yy := leafStart; yy <= y+height; yy++ {
		d := y + height - yy
		r := int32(1)
		if d >= 2 && d%2 == 0 {
			r = 2
		}
		if yy == y+height {
			r = 0
		}
		for dx := -r; dx <= r; dx++ {
			for dz := -r; dz <= r; dz++ {
				if treeReplaceableV2(w.GetGeneratedBlock(x+dx, yy, z+dz)) {
					w.SetGeneratedBlock(x+dx, yy, z+dz, BlockLeaves, 1)
				}
			}
		}
	}
	for dy := int32(0); dy < height; dy++ {
		w.SetGeneratedBlock(x, y+dy, z, BlockLog, 1)
	}
	return true
}

func populatePlainsDoubleGrass115(w *World, rng *mtRandom, cx, cz int32) {
	populatePlainsDoublePlants115(w, rng, cx, cz, 7, 2)
}

func populatePlainsDoublePlants115(w *World, rng *mtRandom, cx, cz int32, count int, subtype byte) {
	for i := 0; i < count; i++ {
		x := cx*16 + int32(rng.Uint32()&15)
		z := cz*16 + int32(rng.Uint32()&15)

		bound := aboveTopSolidGeneratedY115(w, x, z) + 32
		y := int32(0)
		if bound > 0 {
			y = int32(rng.Uint32() % uint32(bound))
		}
		placeDoublePlantFeature115(w, rng, x, y, z, subtype)
	}
}

func placeDoublePlantFeature115(w *World, rng *mtRandom, originX, originY, originZ int32, subtype byte) bool {
	placed := false
	for attempt := 0; attempt < 64; attempt++ {
		zA := rng.Uint32()
		zB := rng.Uint32()
		yA := rng.Uint32()
		yB := rng.Uint32()
		xA := rng.Uint32()
		xB := rng.Uint32()

		x := originX + int32(xA&7) - int32(xB&7)
		y := originY + int32(yA&3) - int32(yB&3)
		z := originZ + int32(zA&7) - int32(zB&7)
		if y < 1 || y >= Height-1 {
			continue
		}
		if w.GetGeneratedBlock(x, y, z) != BlockAir || w.GetGeneratedBlock(x, y+1, z) != BlockAir {
			continue
		}
		below := w.GetGeneratedBlock(x, y-1, z)
		if below != BlockGrass && below != BlockDirt {
			continue
		}
		w.SetGeneratedBlock(x, y, z, BlockDoublePlant, int32(subtype&7))
		w.SetGeneratedBlock(x, y+1, z, BlockDoublePlant, int32((subtype&7)|8))
		placed = true
	}
	return placed
}

func placeCactusFeature115(w *World, rng *mtRandom, originX, originY, originZ int32) {
	for attempt := 0; attempt < 10; attempt++ {
		zA := rng.Uint32()
		zB := rng.Uint32()
		yA := rng.Uint32()
		yB := rng.Uint32()
		xA := rng.Uint32()
		xB := rng.Uint32()

		x := originX + int32(xA&7) - int32(xB&7)
		y := originY + int32(yA&3) - int32(yB&3)
		z := originZ + int32(zA&7) - int32(zB&7)
		if y < 1 || y >= Height || w.GetGeneratedBlock(x, y, z) != BlockAir {
			continue
		}

		bound := 1 + int(rng.Uint32()%3)
		height := 1 + rng.Intn(bound)
		for dy := 0; dy < height; dy++ {
			py := y + int32(dy)
			if !canPlaceCactus115(w, x, py, z) {
				break
			}
			w.SetGeneratedBlock(x, py, z, BlockCactus, 0)
		}
	}
}

func canPlaceCactus115(w *World, x, y, z int32) bool {
	if y < 1 || y >= Height || w.GetGeneratedBlock(x, y, z) != BlockAir {
		return false
	}
	below := w.GetGeneratedBlock(x, y-1, z)
	if below != BlockSand && below != BlockCactus {
		return false
	}
	return w.GetGeneratedBlock(x+1, y, z) == BlockAir &&
		w.GetGeneratedBlock(x-1, y, z) == BlockAir &&
		w.GetGeneratedBlock(x, y, z+1) == BlockAir &&
		w.GetGeneratedBlock(x, y, z-1) == BlockAir
}

func populateSugarCaneV2(w *World, rng *mtRandom, cx, cz int32) {
	for i := 0; i < 10; i++ {
		x := cx*16 + int32(rng.Intn(16))
		z := cz*16 + int32(rng.Intn(16))
		y := w.HighestGeneratedBlock(x, z)
		ground := w.GetGeneratedBlock(x, y, z)
		if ground != BlockGrass && ground != BlockDirt && ground != BlockSand {
			continue
		}
		nearWater := w.GetGeneratedBlock(x+1, y, z) == BlockWater || w.GetGeneratedBlock(x-1, y, z) == BlockWater ||
			w.GetGeneratedBlock(x, y, z+1) == BlockWater || w.GetGeneratedBlock(x, y, z-1) == BlockWater
		if !nearWater || w.GetGeneratedBlock(x, y+1, z) != BlockAir {
			continue
		}
		height := int32(2 + rng.Intn(3))
		for dy := int32(1); dy <= height; dy++ {
			if w.GetGeneratedBlock(x, y+dy, z) != BlockAir {
				break
			}
			w.SetGeneratedBlock(x, y+dy, z, BlockSugarCane, 0)
		}
	}
}

func populateClayV2(w *World, rng *mtRandom, cx, cz int32) {
	for patch := 0; patch < 2; patch++ {
		x := cx*16 + int32(rng.Intn(16))
		z := cz*16 + int32(rng.Intn(16))
		y := w.HighestGeneratedBlock(x, z)
		if w.GetGeneratedBlock(x, y, z) != BlockWater {
			continue
		}

		for y > 1 && w.GetGeneratedBlock(x, y, z) == BlockWater {
			y--
		}
		if w.GetGeneratedBlock(x, y, z) != BlockSand && w.GetGeneratedBlock(x, y, z) != BlockDirt && w.GetGeneratedBlock(x, y, z) != BlockGravel {
			continue
		}
		radius := int32(2 + rng.Intn(2))
		for dx := -radius; dx <= radius; dx++ {
			for dz := -radius; dz <= radius; dz++ {
				if dx*dx+dz*dz > radius*radius {
					continue
				}
				for dy := int32(-1); dy <= 0; dy++ {
					id := w.GetGeneratedBlock(x+dx, y+dy, z+dz)
					if id == BlockSand || id == BlockDirt || id == BlockGravel {
						w.SetGeneratedBlock(x+dx, y+dy, z+dz, BlockClay, 0)
					}
				}
			}
		}
	}
}

func snowCoveredBiome115(biome byte) bool {

	switch baseBiome115(int(biome)) {
	case int(BiomeFrozenOcean), int(BiomeFrozenRiver), int(BiomeIcePlains), int(BiomeIceMountains),
		int(BiomeColdBeach), int(BiomeColdTaiga), int(BiomeColdTaigaHills):
		return true
	default:
		return false
	}
}

func snowLayerSupport115(id int32) bool {

	switch id {
	case BlockGrass, BlockDirt, BlockStone, BlockSand, BlockGravel, BlockSandstone,
		BlockClay, BlockIce, BlockPackedIce, BlockHardenedClay, BlockStainedClay,
		BlockLog, BlockLog2, BlockLeaves, BlockLeaves2:
		return true
	default:
		return false
	}
}

func populateSnowV2(w *World, cx, cz int32) {

	for lx := int32(0); lx < 16; lx++ {
		for lz := int32(0); lz < 16; lz++ {
			x, z := cx*16+lx, cz*16+lz
			biome := w.GeneratedBiome(x, z)
			profile := biomeProfileFor115(int(biome))
			if profile.temperature > 0.15 && !snowCoveredBiome115(biome) {
				continue
			}

			y := w.HighestGeneratedBlock(x, z)
			id := w.GetGeneratedBlock(x, y, z)
			if profile.temperature <= 0.15 && (id == BlockWater || id == BlockWaterFlowing) {
				w.SetGeneratedBlock(x, y, z, BlockIce, 0)
				id = BlockIce
			}
			if snowCoveredBiome115(biome) && y+1 < Height && snowLayerSupport115(id) && w.GetGeneratedBlock(x, y+1, z) == BlockAir {
				w.SetGeneratedBlock(x, y+1, z, BlockSnowLayer, 0)
			}
		}
	}
}

func abs32(v int32) int32 {
	if v < 0 {
		return -v
	}
	return v
}
