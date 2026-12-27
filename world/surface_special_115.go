//   _____            _             _____
//  / ____|          | |           / ____|
// | |     ___  _ __ | |_ _ __ ___| |     __ _ _ __ _ __ ___
// | |    / _ \| '_ \| __| '__/ _ \ |    / _` | '__| '__/ _ \
// | |___| (_) | | | | |_| | | (_) | |___| (_| | |  | | | (_) |
//  \_____\___/|_| |_|\__|_|  \___/ \_____\__,_|_|  |_|  \___/
// author: vk.com/kamacyta

package world

func extremeHillsSurface115(biome byte, noise float64) (top, filler, topMeta, fillerMeta byte, ok bool) {
	base := baseBiome115(int(biome))
	if base != int(BiomeExtremeHills) && base != int(BiomeExtremeHillsEdge) && base != int(BiomeExtremeHillsPlus) {
		return 0, 0, 0, 0, false
	}
	top, filler = BlockGrass, BlockDirt
	subtype := 0
	if base == int(BiomeExtremeHillsPlus) {
		subtype = 1
	}
	if biome >= 128 {
		subtype = 2
	}
	n := float32(noise)
	if (n < float32(-0.1) || n > float32(0.2)) && subtype == 2 {
		return BlockGravel, BlockGravel, 0, 0, true
	}
	if n > 1 && subtype != 1 {
		return BlockStone, BlockStone, 0, 0, true
	}
	return top, filler, 0, 0, true
}

func mutatedSavannaSurface115(biome byte, noise float64) (top, filler, topMeta, fillerMeta byte, ok bool) {
	if biome != byte(int(BiomeSavanna)+128) && biome != byte(int(BiomeSavannaPlateau)+128) {
		return 0, 0, 0, 0, false
	}
	n := float32(noise)
	if n > float32(1.75) {
		return BlockStone, BlockStone, 0, 0, true
	}
	if n > float32(-0.5) {
		return BlockDirt, BlockDirt, 1, 0, true
	}
	return BlockGrass, BlockDirt, 0, 0, true
}
