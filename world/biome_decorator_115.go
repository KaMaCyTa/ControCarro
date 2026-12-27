//   _____            _             _____
//  / ____|          | |           / ____|
// | |     ___  _ __ | |_ _ __ ___| |     __ _ _ __ _ __ ___
// | |    / _ \| '_ \| __| '__/ _ \ |    / _` | '__| '__/ _ \
// | |___| (_) | | | | |_| | | (_) | |___| (_| | |  | | | (_) |
//  \_____\___/|_| |_|\__|_|  \___/ \_____\__,_|_|  |_|  \___/
// author: vk.com/kamacyta

package world

type biomeDecoratorProfile115 struct {
	trees         float32
	flowers       int
	grass         int
	deadBush      int
	waterlily     int
	mushrooms     int
	hugeMushrooms int
	reeds         int
	cacti         int

	flowerForest bool

	taigaGrass  bool
	jungleGrass bool
}

func biomeDecoratorProfileFor115(biome byte, cx, cz int32) (biomeDecoratorProfile115, bool) {

	p := biomeDecoratorProfile115{flowers: 2, grass: 1}

	if biome == BiomeSunflowerPlains || biome == BiomePlains {
		p.trees = 0.05
		p.flowers, p.grass = plainsDecorationCounts115(cx, cz)
		return p, true
	}

	if biome == byte(int(BiomeSavanna)+128) || biome == byte(int(BiomeSavannaPlateau)+128) {
		p.trees = 2
		p.flowers = 2
		p.grass = 5
		return p, true
	}

	if biome == 132 {
		p.trees = 1
		p.flowers = 100
		p.grass = 1
		p.flowerForest = true
		return p, true
	}

	switch baseBiome115(int(biome)) {
	case int(BiomeForest), int(BiomeForestHills):
		p.trees = 10
		p.grass = 0
		return p, true
	case int(BiomeRoofedForest):

		p.trees = -999
		p.grass = 0
		return p, true
	case int(BiomeBirchForest), int(BiomeBirchForestHills):
		p.trees = 10
		p.grass = 0
		return p, true
	case int(BiomeTaiga), int(BiomeTaigaHills), int(BiomeColdTaiga), int(BiomeColdTaigaHills):
		p.trees = 10
		p.grass = 1
		p.mushrooms = 1
		p.taigaGrass = true
		return p, true
	case int(BiomeMegaTaiga), int(BiomeMegaTaigaHills):

		p.trees = 10
		p.grass = 7
		p.deadBush = 1
		p.mushrooms = 3
		p.taigaGrass = true
		return p, true
	case int(BiomeJungle), int(BiomeJungleHills):
		p.trees = 25
		p.flowers = 4
		p.grass = 25
		p.jungleGrass = true
		return p, true
	case int(BiomeJungleEdge):
		p.trees = 2
		p.flowers = 4
		p.grass = 25
		p.jungleGrass = true
		return p, true
	case int(BiomeSwampland):
		p.trees = 2
		p.flowers = 1
		p.grass = 5
		p.deadBush = 1
		p.waterlily = 4
		p.mushrooms = 8
		p.reeds = 10
		return p, true
	case int(BiomeSavanna), int(BiomeSavannaPlateau):

		p.trees = 1
		p.flowers = 4
		p.grass = 20
		return p, true
	case int(BiomeDesert), int(BiomeDesertHills):

		p.trees = -999
		p.deadBush = 2
		p.reeds = 50
		p.cacti = 10
		return p, true
	case int(BiomeMesa), int(BiomeMesaPlateauF), int(BiomeMesaPlateau):

		p.trees = -999
		if biome == BiomeMesaPlateauF || biome == 166 {
			p.trees = 5
		}
		p.flowers = 0
		p.deadBush = 20
		p.reeds = 3
		p.cacti = 5
		return p, true
	case int(BiomeMushroomIsland), int(BiomeMushroomShore):

		p.trees = -100
		p.flowers = -100
		p.grass = -100
		p.mushrooms = 1
		p.hugeMushrooms = 1
		return p, true
	case int(BiomeBeach), int(BiomeStoneBeach):

		p.trees = -999
		return p, true
	case int(BiomeExtremeHillsPlus):

		p.trees = 3
		return p, true
	case int(BiomeIcePlains), int(BiomeIceMountains):

		if biome != 140 {
			p.trees = 0.01
		}
		return p, true
	default:

		return p, true
	}
}

func flowerForestMeta115(x, z int32) int32 {
	n := plainsDecorationNoise115.value2D(float64(float32(x)*float32(1.0/48.0)), float64(float32(z)*float32(1.0/48.0)))
	v := float32((n + 1.0) * 0.5)
	if v < 0 {
		v = 0
	}
	meta := int32(v * 9)
	if v > float32(0.9999) {
		meta = 8
	}

	if byte(meta) == 1 {
		meta = 0
	}
	return meta
}

func biomeFlowerState115(biome byte, rng *mtRandom, x, z int32, flowerForest bool) (id, meta int32) {
	if flowerForest {
		return BlockRedFlower, flowerForestMeta115(x, z)
	}
	if baseBiome115(int(biome)) == int(BiomeSwampland) {
		return BlockRedFlower, 1
	}
	if baseBiome115(int(biome)) != int(BiomePlains) {
		return BlockDandelion, 0
	}

	nx := float64(float32(float32(x) * float32(0.005)))
	nz := float64(float32(float32(z) * float32(0.005)))
	noise := plainsDecorationNoise115.value2D(nx, nz)
	raw := rng.Uint32()
	if noise < -0.8 {
		return BlockRedFlower, int32(4 + (raw & 3))
	}

	if raw%3 == 0 {
		return BlockDandelion, 0
	}
	switch rng.Uint32() % 3 {
	case 0:
		return BlockRedFlower, 0
	case 1:
		return BlockRedFlower, 3
	default:
		return BlockRedFlower, 8
	}
}
