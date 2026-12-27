//   _____            _             _____
//  / ____|          | |           / ____|
// | |     ___  _ __ | |_ _ __ ___| |     __ _ _ __ _ __ ___
// | |    / _ \| '_ \| __| '__/ _ \ |    / _` | '__| '__/ _ \
// | |___| (_) | | | | |_| | | (_) | |___| (_| | |  | | | (_) |
//  \_____\___/|_| |_|\__|_|  \___/ \_____\__,_|_|  |_|  \___/
// author: vk.com/kamacyta

package world

const (
	BiomeOcean            byte = 0
	BiomePlains           byte = 1
	BiomeDesert           byte = 2
	BiomeExtremeHills     byte = 3
	BiomeForest           byte = 4
	BiomeTaiga            byte = 5
	BiomeSwampland        byte = 6
	BiomeRiver            byte = 7
	BiomeHell             byte = 8
	BiomeSky              byte = 9
	BiomeFrozenOcean      byte = 10
	BiomeFrozenRiver      byte = 11
	BiomeIcePlains        byte = 12
	BiomeIceMountains     byte = 13
	BiomeMushroomIsland   byte = 14
	BiomeMushroomShore    byte = 15
	BiomeBeach            byte = 16
	BiomeDesertHills      byte = 17
	BiomeForestHills      byte = 18
	BiomeTaigaHills       byte = 19
	BiomeExtremeHillsEdge byte = 20
	BiomeJungle           byte = 21
	BiomeJungleHills      byte = 22
	BiomeJungleEdge       byte = 23
	BiomeDeepOcean        byte = 24
	BiomeStoneBeach       byte = 25
	BiomeColdBeach        byte = 26
	BiomeBirchForest      byte = 27
	BiomeBirchForestHills byte = 28
	BiomeRoofedForest     byte = 29
	BiomeColdTaiga        byte = 30
	BiomeColdTaigaHills   byte = 31
	BiomeMegaTaiga        byte = 32
	BiomeMegaTaigaHills   byte = 33
	BiomeExtremeHillsPlus byte = 34
	BiomeSavanna          byte = 35
	BiomeSavannaPlateau   byte = 36
	BiomeMesa             byte = 37
	BiomeMesaPlateauF     byte = 38
	BiomeMesaPlateau      byte = 39

	BiomeSunflowerPlains byte = 129
)

func biomeIndex(x, z int) int { return (z << 4) | x }

func (c *Chunk) getBiome(x, z int) byte {
	if x < 0 || x > 15 || z < 0 || z > 15 {
		return BiomePlains
	}
	return c.biomes[biomeIndex(x, z)]
}

func (c *Chunk) setBiome(x, z int, biome byte) {
	if x < 0 || x > 15 || z < 0 || z > 15 {
		return
	}
	c.biomes[biomeIndex(x, z)] = biome
	c.encoded = nil
}

func (w *World) GetBiome(x, z int32) byte {
	c := w.chunkFor(x>>4, z>>4)
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.getBiome(int(x&15), int(z&15))
}

func (w *World) GeneratedBiome(x, z int32) byte {
	c := w.chunkForGenerated(x>>4, z>>4)
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.getBiome(int(x&15), int(z&15))
}

func (w *World) SetGeneratedBiome(x, z int32, biome byte) {
	c := w.chunkForGenerated(x>>4, z>>4)
	c.mu.Lock()
	c.setBiome(int(x&15), int(z&15), biome)
	c.mu.Unlock()
}
