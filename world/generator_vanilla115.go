//   _____            _             _____
//  / ____|          | |           / ____|
// | |     ___  _ __ | |_ _ __ ___| |     __ _ _ __ _ __ ___
// | |    / _ \| '_ \| __| '__/ _ \ |    / _` | '__| '__/ _ \
// | |___| (_) | | | | |_| | | (_) | |___| (_| | |  | | | (_) |
//  \_____\___/|_| |_|\__|_|  \___/ \_____\__,_|_|  |_|  \___/
// author: vk.com/kamacyta

package world

import "math"

type vanillaGenerator115 struct {
	seed int64

	lperlin1 *perlinNoise115
	lperlin2 *perlinNoise115
	blend    *perlinNoise115
	surface  *perlinSimplexNoise115
	scale    *perlinNoise115
	depth    *perlinNoise115
	forest   *perlinNoise115

	layers biomeLayers115
	mesa   mesaSurface115
	pows   [25]float64
}

func newVanillaGenerator115(seed int64) *vanillaGenerator115 {
	r := newMTRandom(uint32(seed))
	g := &vanillaGenerator115{seed: seed}

	g.lperlin1 = newPerlinNoise115(r, 16)
	g.lperlin2 = newPerlinNoise115(r, 16)
	g.blend = newPerlinNoise115(r, 8)
	g.surface = newPerlinSimplexNoise115(r, 4)
	g.scale = newPerlinNoise115(r, 10)
	g.depth = newPerlinNoise115(r, 16)
	g.forest = newPerlinNoise115(r, 8)
	g.layers = newBiomeLayers115(seed)

	g.mesa = newMesaSurface115(uint32(seed))
	for dz := -2; dz <= 2; dz++ {
		for dx := -2; dx <= 2; dx++ {
			g.pows[(dx+2)+(dz+2)*5] = 10.0 / math.Sqrt(float64(dx*dx+dz*dz)+0.2)
		}
	}
	return g
}

func (g *vanillaGenerator115) generate(c *Chunk) {
	for i := range c.blocks {
		c.blocks[i] = BlockAir
	}
	for i := range c.meta {
		c.meta[i] = 0
	}

	full := g.layers.zoomed.area(int(c.X)*16, int(c.Z)*16, 16, 16)
	for z := 0; z < 16; z++ {
		for x := 0; x < 16; x++ {
			id := full[x+z*16]
			if id < 0 || id > 255 {
				id = int(BiomePlains)
			}
			c.setBiome(x, z, byte(id))
		}
	}

	density := g.density(c.X, c.Z)
	g.fillBaseTerrain(c, density)
	g.buildSurfaces(c, full)

	carveLargeCaves115(c, g.seed)
}

func (g *vanillaGenerator115) density(cx, cz int32) []float64 {
	const (
		xSize = 5
		ySize = 17
		zSize = 5
	)
	x := int(cx) * 4
	z := int(cz) * 4

	rawBiomes := g.layers.raw.area(x-2, z-2, xSize+5, zSize+5)

	const s = 684.412
	scaleNoise := g.scale.region2D(x, z, xSize, zSize, 1.121, 1.121)
	depthNoise := g.depth.region2D(x, z, xSize, zSize, 200.0, 200.0)
	blend := g.blend.region3D(x, 0, z, xSize, ySize, zSize, s/80.0, s/160.0, s/80.0)
	a := g.lperlin1.region3D(x, 0, z, xSize, ySize, zSize, s, s, s)
	b := g.lperlin2.region3D(x, 0, z, xSize, ySize, zSize, s, s, s)

	_ = scaleNoise

	out := make([]float64, xSize*ySize*zSize)
	p, pp := 0, 0
	for xx := 0; xx < xSize; xx++ {
		for zz := 0; zz < zSize; zz++ {
			center := biomeProfileFor115(rawBiomes[(xx+2)+(zz+2)*(xSize+5)])
			avgScale, avgDepth, weight := 0.0, 0.0, 0.0
			for bx := -2; bx <= 2; bx++ {
				for bz := -2; bz <= 2; bz++ {
					bp := biomeProfileFor115(rawBiomes[(xx+bx+2)+(zz+bz+2)*(xSize+5)])
					w := g.pows[(bx+2)+(bz+2)*5] / (bp.depth + 2.0)
					if bp.depth > center.depth {
						w *= 0.5
					}
					avgScale += bp.scale * w
					avgDepth += bp.depth * w
					weight += w
				}
			}
			avgScale /= weight
			avgDepth /= weight
			avgScale = avgScale*0.9 + 0.1
			avgDepth = (avgDepth*4.0 - 1.0) / 8.0

			rdepth := depthNoise[pp] / 8000.0
			if rdepth < 0 {
				rdepth = -rdepth * 0.3
			}
			rdepth = rdepth*3.0 - 2.0
			if rdepth < 0 {
				rdepth /= 2.0
				if rdepth < -1.0 {
					rdepth = -1.0
				}
				rdepth /= 1.4
				rdepth /= 2.0
			} else {
				if rdepth > 1.0 {
					rdepth = 1.0
				}
				rdepth /= 8.0
			}
			pp++

			for yy := 0; yy < ySize; yy++ {
				depth := avgDepth + rdepth*0.2
				depth = depth * float64(ySize) / 16.0
				yCenter := float64(ySize)/2.0 + depth*4.0
				yOffs := (float64(yy) - yCenter) * 12.0 * 128.0 / 128.0 / avgScale
				if yOffs < 0 {
					yOffs *= 4.0
				}
				bb := a[p] / 512.0
				cc := b[p] / 512.0
				mix := (blend[p]/10.0 + 1.0) / 2.0
				val := bb
				if mix > 1.0 {
					val = cc
				} else if mix >= 0.0 {
					val = bb + (cc-bb)*mix
				}
				val -= yOffs
				if yy > ySize-4 {
					slide := float64(yy-(ySize-4)) / 3.0
					val = val*(1.0-slide) + -10.0*slide
				}
				out[p] = val
				p++
			}
		}
	}
	return out
}

func densityIndex115(x, z, y int) int { return (x*5+z)*17 + y }

func (g *vanillaGenerator115) fillBaseTerrain(c *Chunk, density []float64) {
	for xc := 0; xc < 4; xc++ {
		for zc := 0; zc < 4; zc++ {
			for yc := 0; yc < 16; yc++ {
				s0 := density[densityIndex115(xc, zc, yc)]
				s1 := density[densityIndex115(xc, zc+1, yc)]
				s2 := density[densityIndex115(xc+1, zc, yc)]
				s3 := density[densityIndex115(xc+1, zc+1, yc)]
				s0a := (density[densityIndex115(xc, zc, yc+1)] - s0) / 8.0
				s1a := (density[densityIndex115(xc, zc+1, yc+1)] - s1) / 8.0
				s2a := (density[densityIndex115(xc+1, zc, yc+1)] - s2) / 8.0
				s3a := (density[densityIndex115(xc+1, zc+1, yc+1)] - s3) / 8.0

				for yi := 0; yi < 8; yi++ {
					x0, x1 := s0, s1
					x0a := (s2 - s0) / 4.0
					x1a := (s3 - s1) / 4.0
					y := yc*8 + yi
					for xi := 0; xi < 4; xi++ {
						val := x0
						za := (x1 - x0) / 4.0
						x := xc*4 + xi
						for zi := 0; zi < 4; zi++ {
							z := zc*4 + zi
							id := byte(BlockAir)
							if val > 0 {
								id = BlockStone
							} else if y < SeaLevel {
								id = BlockWater
							}
							c.blocks[blockIndex(x, y, z)] = id
							val += za
						}
						x0 += x0a
						x1 += x1a
					}
					s0 += s0a
					s1 += s1a
					s2 += s2a
					s3 += s3a
				}
			}
		}
	}
}

func (g *vanillaGenerator115) buildSurfaces(c *Chunk, fullBiomes []int) {

	chunkSeed := uint32(c.X)*0x14609048 + uint32(c.Z)*0x07ebe2d5
	r := newMTRandom(chunkSeed)
	noise := g.surface.region2D(float64(c.X*16), float64(c.Z*16), 16, 16, 0.0625, 0.0625, 0.5, 0.5)

	for x := 0; x < 16; x++ {
		for z := 0; z < 16; z++ {
			biomeID := fullBiomes[x+z*16]

			if baseBiome115(biomeID) == int(BiomeSwampland) {
				g.swampSurfacePre115(c, x, z)
			}
			if isMesa115(biomeID) {
				g.mesa.buildSurface(c, x, z, int(c.X)*16+x, int(c.Z)*16+z, byte(biomeID), noise[x+z*16], r, SeaLevel)
				continue
			}
			bp := biomeProfileFor115(biomeID)
			topMeta, fillerMeta := byte(0), byte(0)
			if id, meta, ok := megaTaigaSurface115(byte(biomeID), noise[x+z*16]); ok {
				bp.top = id
				topMeta = meta
			}

			if top, filler, tmeta, fmeta, ok := extremeHillsSurface115(byte(biomeID), noise[x+z*16]); ok {
				bp.top, bp.filler = top, filler
				topMeta, fillerMeta = tmeta, fmeta
			}
			if top, filler, tmeta, fmeta, ok := mutatedSavannaSurface115(byte(biomeID), noise[x+z*16]); ok {
				bp.top, bp.filler = top, filler
				topMeta, fillerMeta = tmeta, fmeta
			}

			runDepth := int(noise[x+z*16]/3.0 + 3.0 + float64(r.Float32())*0.25)
			bedrockDepth := 2 + int(r.Uint32()&3)
			for y := 0; y < bedrockDepth; y++ {
				c.blocks[blockIndex(x, y, z)] = BlockBedrock
			}

			run := -1
			top, filler := bp.top, bp.filler
			for y := 127; y >= bedrockDepth; y-- {
				idx := blockIndex(x, y, z)
				old := c.blocks[idx]
				if old == BlockAir {
					run = -1
					continue
				}
				if old != BlockStone {
					continue
				}
				if run == -1 {
					if runDepth <= 0 {
						top, filler = BlockAir, BlockStone
						topMeta, fillerMeta = 0, 0
					} else if y >= SeaLevel-4 && y <= SeaLevel+1 {
						top, filler = bp.top, bp.filler

					}
					if y < SeaLevel && top == BlockAir {
						if bp.temperature < 0.15 {
							top = BlockIce
						} else {
							top = BlockWater
						}
						topMeta = 0
					}
					run = runDepth
					if y >= SeaLevel-1 {
						c.setBlock(x, y, z, top, topMeta)
					} else {
						c.setBlock(x, y, z, filler, fillerMeta)
					}
				} else if run > 0 {
					run--
					c.setBlock(x, y, z, filler, fillerMeta)
					if run == 0 && filler == BlockSand {
						run = r.Intn(4)
						filler = BlockSandstone
						fillerMeta = 0
					}
				}
			}
		}
	}
}

func (g *vanillaGenerator115) swampSurfacePre115(c *Chunk, x, z int) {
	wx := c.X*16 + int32(x)
	wz := c.Z*16 + int32(z)
	n := float32(plainsDecorationNoise115.value2D(
		float64(float32(wx)*float32(0.25)),
		float64(float32(wz)*float32(0.25)),
	))
	if n <= 0 {
		return
	}
	for y := 127; y >= 0; y-- {
		id := c.getBlock(x, y, z)
		if id == BlockAir {
			continue
		}
		if y == SeaLevel-1 && id != BlockWater {
			c.setBlock(x, y, z, BlockWater, 0)
			if n < float32(0.12) && y+1 < Height {
				c.setBlock(x, y+1, z, BlockWaterLily, 0)
			}
		}
		return
	}
}
