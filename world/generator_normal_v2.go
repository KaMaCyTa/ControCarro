//   _____            _             _____
//  / ____|          | |           / ____|
// | |     ___  _ __ | |_ _ __ ___| |     __ _ _ __ _ __ ___
// | |    / _ \| '_ \| __| '__/ _ \ |    / _` | '__| '__/ _ \
// | |___| (_) | | | | |_| | | (_) | |___| (_| | |  | | | (_) |
//  \_____\___/|_| |_|\__|_|  \___/ \_____\__,_|_|  |_|  \___/
// author: vk.com/kamacyta

package world

import "math"

const (
	terrainSaltContinent int64 = 0x10101
	terrainSaltDetail    int64 = 0x20202
	terrainSaltMountain  int64 = 0x30303
	terrainSaltErosion   int64 = 0x40404
	terrainSaltRiver     int64 = 0x50505
	terrainSaltTemp      int64 = 0x60606
	terrainSaltRain      int64 = 0x70707
)

type climateSample struct {
	continent float64
	detail    float64
	mountain  float64
	erosion   float64
	river     float64
	temp      float64
	rain      float64
}

func climateAtV2(seed int64, x, z int32) climateSample {
	fx, fz := float64(x), float64(z)
	return climateSample{
		continent: signedFBM(seed+terrainSaltContinent, fx, fz, 5, 760),
		detail:    signedFBM(seed+terrainSaltDetail, fx, fz, 4, 110),
		mountain:  signedFBM(seed+terrainSaltMountain, fx, fz, 4, 360),
		erosion:   signedFBM(seed+terrainSaltErosion, fx, fz, 3, 260),
		river:     signedFBM(seed+terrainSaltRiver, fx, fz, 3, 420),
		temp:      fbm(seed+terrainSaltTemp, fx, fz, 3, 900),
		rain:      fbm(seed+terrainSaltRain, fx, fz, 3, 850),
	}
}

func biomeAtV2(seed int64, x, z int32) byte {
	c := climateAtV2(seed, x, z)

	if c.continent < -0.48 {
		if c.temp < 0.22 {
			return BiomeFrozenOcean
		}
		return BiomeDeepOcean
	}
	if c.continent < -0.20 {
		if c.temp < 0.20 {
			return BiomeFrozenOcean
		}
		return BiomeOcean
	}

	if math.Abs(c.river) < 0.032 && c.mountain < 0.58 {
		if c.temp < 0.23 {
			return BiomeFrozenRiver
		}
		return BiomeRiver
	}

	if c.continent < -0.13 {
		if c.temp < 0.25 {
			return BiomeColdBeach
		}
		return BiomeBeach
	}

	if c.mountain > 0.38 && c.continent > 0.02 {
		if c.temp < 0.25 {
			return BiomeIceMountains
		}
		return BiomeExtremeHills
	}

	if c.temp < 0.38 {
		if c.rain > 0.54 {
			return BiomeColdTaiga
		}
		return BiomeIcePlains
	}
	if c.temp < 0.47 {
		return BiomeTaiga
	}

	if c.rain < 0.44 && c.temp > 0.52 {
		return BiomeDesert
	}
	if c.rain > 0.60 && c.temp > 0.52 && c.continent < 0.22 {
		return BiomeSwampland
	}
	if c.rain > 0.54 {
		if noiseHash(seed+0x7272, x>>4, z>>4) > 0.58 {
			return BiomeBirchForest
		}
		return BiomeForest
	}
	return BiomePlains
}

func terrainHeightAtV2(seed int64, x, z int32) int32 {
	c := climateAtV2(seed, x, z)
	biome := biomeAtV2(seed, x, z)

	var h float64
	switch biome {
	case BiomeDeepOcean, BiomeFrozenOcean:
		h = 45 + (c.continent+1)*8 + c.detail*3
	case BiomeOcean:
		h = 51 + (c.continent+0.48)*14 + c.detail*3
	case BiomeRiver, BiomeFrozenRiver:
		h = 59 + c.detail*1.5
	case BiomeBeach, BiomeColdBeach:
		h = 61.5 + c.detail*2.0
	case BiomeSwampland:
		h = 62.5 + c.detail*1.4
	default:
		h = 66 + c.continent*12 + c.detail*5 - c.erosion*2
	}

	if biome == BiomeExtremeHills || biome == BiomeIceMountains {
		ridge := math.Max(0, c.mountain-0.12)
		h += ridge * (42 + math.Max(0, c.continent)*18)
	} else if c.mountain > 0.42 && c.continent > 0.10 {
		h += (c.mountain - 0.42) * 18
	}

	if h < 3 {
		h = 3
	}
	if h > float64(Height-30) {
		h = float64(Height - 30)
	}
	return int32(math.Round(h))
}

type surfaceProfile struct {
	top         byte
	filler      byte
	fillerDepth int32
	sandstone   bool
}

func surfaceForBiome(biome byte, height int32) surfaceProfile {
	switch biome {
	case BiomeDesert, BiomeBeach, BiomeColdBeach:
		return surfaceProfile{top: BlockSand, filler: BlockSand, fillerDepth: 4, sandstone: true}
	case BiomeOcean, BiomeDeepOcean, BiomeFrozenOcean, BiomeRiver, BiomeFrozenRiver:
		return surfaceProfile{top: BlockSand, filler: BlockSand, fillerDepth: 3, sandstone: true}
	case BiomeExtremeHills, BiomeIceMountains:
		if height > 86 {
			return surfaceProfile{top: BlockStone, filler: BlockStone, fillerDepth: 4}
		}
		return surfaceProfile{top: BlockGrass, filler: BlockDirt, fillerDepth: 4}
	default:
		return surfaceProfile{top: BlockGrass, filler: BlockDirt, fillerDepth: 4}
	}
}

func generateNormalV2(c *Chunk, seed int64) {
	baseX, baseZ := c.X*16, c.Z*16

	for lx := 0; lx < 16; lx++ {
		for lz := 0; lz < 16; lz++ {
			wx, wz := baseX+int32(lx), baseZ+int32(lz)
			biome := biomeAtV2(seed, wx, wz)
			height := terrainHeightAtV2(seed, wx, wz)
			profile := surfaceForBiome(biome, height)
			c.setBiome(lx, lz, biome)

			bedrockDepth := 1 + int32(noiseHash(seed+0xBED, wx, wz)*5)
			for y := int32(0); y <= height; y++ {
				id := byte(BlockStone)
				switch {
				case y < bedrockDepth:
					id = BlockBedrock
				case y == height:
					id = profile.top
				case y > height-profile.fillerDepth:
					id = profile.filler
				case profile.sandstone && y > height-profile.fillerDepth-3:
					id = BlockSandstone
				}
				c.blocks[blockIndex(lx, int(y), lz)] = id
			}

			if height < SeaLevel {
				for y := height + 1; y <= SeaLevel; y++ {
					id := byte(BlockWater)
					if y == SeaLevel && (biome == BiomeFrozenOcean || biome == BiomeFrozenRiver) {
						id = BlockIce
					}
					c.blocks[blockIndex(lx, int(y), lz)] = id
				}
			}
		}
	}

	carveCavesV2(c, seed)
	carveRavinesV2(c, seed)
}

func carveable(id byte) bool {
	switch id {
	case BlockStone, BlockDirt, BlockGrass, BlockSand, BlockGravel, BlockSandstone,
		BlockCoalOre, BlockIronOre, BlockGoldOre, BlockRedstoneOre, BlockLapisOre, BlockDiamondOre, BlockEmeraldOre:
		return true
	default:
		return false
	}
}

func carveEllipsoidInChunk(c *Chunk, seed int64, wx, wy, wz, rx, ry, rz float64) {
	minX := int32(math.Floor(wx - rx))
	maxX := int32(math.Ceil(wx + rx))
	minY := int32(math.Floor(wy - ry))
	maxY := int32(math.Ceil(wy + ry))
	minZ := int32(math.Floor(wz - rz))
	maxZ := int32(math.Ceil(wz + rz))
	chunkMinX, chunkMaxX := c.X*16, c.X*16+15
	chunkMinZ, chunkMaxZ := c.Z*16, c.Z*16+15
	if minX < chunkMinX {
		minX = chunkMinX
	}
	if maxX > chunkMaxX {
		maxX = chunkMaxX
	}
	if minZ < chunkMinZ {
		minZ = chunkMinZ
	}
	if maxZ > chunkMaxZ {
		maxZ = chunkMaxZ
	}
	if minY < 2 {
		minY = 2
	}
	if maxY > 125 {
		maxY = 125
	}
	if minX > maxX || minZ > maxZ || minY > maxY {
		return
	}

	for x := minX; x <= maxX; x++ {
		dx := (float64(x) + 0.5 - wx) / rx
		for z := minZ; z <= maxZ; z++ {
			dz := (float64(z) + 0.5 - wz) / rz
			if dx*dx+dz*dz >= 1 {
				continue
			}
			lx, lz := int(x-chunkMinX), int(z-chunkMinZ)
			surface := int32(127)
			for sy := 127; sy > 0; sy-- {
				id := c.blocks[blockIndex(lx, sy, lz)]
				if id != BlockAir && id != BlockWater && id != BlockWaterFlowing {
					surface = int32(sy)
					break
				}
			}
			for y := minY; y <= maxY; y++ {
				dy := (float64(y) + 0.5 - wy) / ry
				if dx*dx+dy*dy+dz*dz >= 1 || y >= surface-3 {
					continue
				}
				idx := blockIndex(lx, int(y), lz)
				if !carveable(c.blocks[idx]) {
					continue
				}
				if y < 10 {
					c.blocks[idx] = BlockLava
				} else {
					c.blocks[idx] = BlockAir
				}
			}
		}
	}
}

func carveCavesV2(c *Chunk, seed int64) {

	for sx := c.X - 2; sx <= c.X+2; sx++ {
		for sz := c.Z - 2; sz <= c.Z+2; sz++ {
			rng := newGenRand(seed, 0xCA6E5, sx, sz)
			if rng.Intn(7) != 0 {
				continue
			}
			branches := 1 + rng.Intn(3)
			for b := 0; b < branches; b++ {
				x := float64(sx*16 + int32(rng.Intn(16)))
				z := float64(sz*16 + int32(rng.Intn(16)))

				maxY := 112
				y := float64(8 + rng.Intn(8+rng.Intn(maxY-7)))
				yaw := rng.Float64() * math.Pi * 2
				pitch := (rng.Float64() - 0.5) * 0.22
				length := 28 + rng.Intn(48)
				scale := 1.15 + rng.Float64()*1.75
				if rng.Intn(10) == 0 {
					scale *= 1.7 + rng.Float64()*1.5
				}
				for step := 0; step < length; step++ {
					wave := math.Sin(float64(step) * math.Pi / float64(length))
					r := 1.05 + wave*scale
					carveEllipsoidInChunk(c, seed, x, y, z, r, r*0.72, r)
					x += math.Cos(yaw) * math.Cos(pitch)
					z += math.Sin(yaw) * math.Cos(pitch)
					y += math.Sin(pitch)
					yaw += (rng.Float64() - 0.5) * 0.24
					pitch = pitch*0.75 + (rng.Float64()-0.5)*0.10
				}
			}
		}
	}
}

func carveRavinesV2(c *Chunk, seed int64) {
	for sx := c.X - 4; sx <= c.X+4; sx++ {
		for sz := c.Z - 4; sz <= c.Z+4; sz++ {
			rng := newGenRand(seed, 0xA11CE, sx, sz)
			if rng.Intn(52) != 0 {
				continue
			}
			x := float64(sx*16 + int32(rng.Intn(16)))
			z := float64(sz*16 + int32(rng.Intn(16)))
			y := float64(22 + rng.Intn(48))
			yaw := rng.Float64() * math.Pi * 2
			pitch := (rng.Float64() - 0.5) * 0.08
			length := 52 + rng.Intn(48)
			width := 2.2 + rng.Float64()*2.2
			for step := 0; step < length; step++ {
				wave := math.Sin(float64(step) * math.Pi / float64(length))
				rx := 1.4 + wave*width
				ry := 2.2 + wave*width*1.7
				carveEllipsoidInChunk(c, seed, x, y, z, rx, ry, rx)
				x += math.Cos(yaw) * 1.35
				z += math.Sin(yaw) * 1.35
				y += math.Sin(pitch)
				yaw += (rng.Float64() - 0.5) * 0.08
				pitch = pitch*0.92 + (rng.Float64()-0.5)*0.025
			}
		}
	}
}
