//   _____            _             _____
//  / ____|          | |           / ____|
// | |     ___  _ __ | |_ _ __ ___| |     __ _ _ __ _ __ ___
// | |    / _ \| '_ \| __| '__/ _ \ |    / _` | '__| '__/ _ \
// | |___| (_) | | | | |_| | | (_) | |___| (_| | |  | | | (_) |
//  \_____\___/|_| |_|\__|_|  \___/ \_____\__,_|_|  |_|  \___/
// author: vk.com/kamacyta

package world

type biomeProfile115 struct {
	depth, scale float64
	temperature  float64
	top, filler  byte
}

func biomeProfileFor115(id int) biomeProfile115 {
	base := id
	mutated := false
	if base >= 128 {
		base -= 128
		mutated = true
	}
	p := biomeProfile115{depth: 0.1, scale: 0.3, temperature: 0.5, top: BlockGrass, filler: BlockDirt}
	switch base {
	case int(BiomeOcean):
		p.depth, p.scale = -1, 0.4
	case int(BiomePlains):
		p.temperature = 0.8
	case int(BiomeDesert):
		p.depth, p.scale, p.temperature = 0.1, 0.2, 2
		p.top, p.filler = BlockSand, BlockSand
	case int(BiomeExtremeHills):
		p.depth, p.scale, p.temperature = 0.3, 1.5, 0.2
	case int(BiomeForest):
		p.temperature = 0.7
	case int(BiomeTaiga):
		p.depth, p.scale, p.temperature = 0.1, 0.4, 0.25
	case int(BiomeSwampland):
		p.depth, p.scale, p.temperature = -0.2, 0.1, 0.8
	case int(BiomeRiver):
		p.depth, p.scale = -0.5, 0
	case int(BiomeFrozenOcean):
		p.depth, p.scale, p.temperature = -1, 0.5, 0
	case int(BiomeFrozenRiver):
		p.depth, p.scale, p.temperature = -0.5, 0, 0
	case int(BiomeIcePlains):
		p.temperature = 0
	case int(BiomeIceMountains):
		p.depth, p.scale, p.temperature = 0.3, 1.3, 0
	case int(BiomeMushroomIsland):
		p.depth, p.scale, p.temperature = 0.2, 1, 0.9
		p.top = BlockMycelium
	case int(BiomeMushroomShore):
		p.depth, p.scale, p.temperature = -1, 0.1, 0.9
		p.top = BlockMycelium
	case int(BiomeBeach):
		p.depth, p.scale, p.temperature = 0, 0.1, 0.8
		p.top, p.filler = BlockSand, BlockSand
	case int(BiomeDesertHills):
		p.depth, p.scale, p.temperature = 0.3, 0.8, 2
		p.top, p.filler = BlockSand, BlockSand
	case int(BiomeForestHills):
		p.depth, p.scale, p.temperature = 0.3, 0.7, 0.7
	case int(BiomeTaigaHills):
		p.depth, p.scale, p.temperature = 0.3, 0.8, 0.25
	case int(BiomeExtremeHillsEdge):
		p.depth, p.scale, p.temperature = 0.2, 0.8, 0.2
	case int(BiomeJungle):
		p.depth, p.scale, p.temperature = 0.2, 0.4, 1.2
	case int(BiomeJungleHills):
		p.depth, p.scale, p.temperature = 1.8, 0.5, 1.2
	case int(BiomeJungleEdge):
		p.temperature = 0.95
	case int(BiomeDeepOcean):
		p.depth, p.scale = -1.8, 0.1
	case int(BiomeStoneBeach):
		p.depth, p.scale, p.temperature = 0.1, 0.8, 0.2
		p.top, p.filler = BlockStone, BlockStone
	case int(BiomeColdBeach):
		p.depth, p.scale, p.temperature = 0, 0.1, 0.05
		p.top, p.filler = BlockSand, BlockSand
	case int(BiomeBirchForest):
		p.temperature = 0.6
	case int(BiomeBirchForestHills):
		p.depth, p.scale, p.temperature = 0.45, 0.3, 0.6
	case int(BiomeRoofedForest):
		p.temperature = 0.7
	case int(BiomeColdTaiga):
		p.depth, p.scale, p.temperature = 0.1, 0.4, -0.5
	case int(BiomeColdTaigaHills):
		p.depth, p.scale, p.temperature = 0.3, 0.8, -0.5
	case int(BiomeMegaTaiga):
		p.depth, p.scale, p.temperature = 0.1, 0.4, 0.3
	case int(BiomeMegaTaigaHills):
		p.depth, p.scale, p.temperature = 0.3, 0.8, 0.3
	case int(BiomeExtremeHillsPlus):
		p.depth, p.scale, p.temperature = 0.3, 1.5, 0.2
	case int(BiomeSavanna):
		p.depth, p.scale, p.temperature = 0.125, 0.05, 1.2
	case int(BiomeSavannaPlateau):
		p.depth, p.scale, p.temperature = 1.5, 0.025, 1.0
	case int(BiomeMesa):
		p.depth, p.scale, p.temperature = 0.1, 0.2, 2.0
		p.top, p.filler = BlockSand, BlockSand
	case int(BiomeMesaPlateauF), int(BiomeMesaPlateau):
		p.depth, p.scale, p.temperature = 1.5, 0.025, 2.0
		p.top, p.filler = BlockSand, BlockSand
	}
	if mutated {

		if base == int(BiomeMesa) {
			return p
		}
		if base == int(BiomeMesaPlateauF) || base == int(BiomeMesaPlateau) {
			p.depth, p.scale = 0.3, 1.5
			return p
		}
		p.depth += 0.1
		p.scale += 0.2
	}
	return p
}
