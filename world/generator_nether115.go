//   _____            _             _____
//  / ____|          | |           / ____|
// | |     ___  _ __ | |_ _ __ ___| |     __ _ _ __ _ __ ___
// | |    / _ \| '_ \| __| '__/ _ \ |    / _` | '__| '__/ _ \
// | |___| (_) | | | | |_| | | (_) | |___| (_| | |  | | | (_) |
//  \_____\___/|_| |_|\__|_|  \___/ \_____\__,_|_|  |_|  \___/
// author: vk.com/kamacyta

package world

import (
	"math"
	"sync"
)

const (
	BlockObsidian   = 49
	BlockFire       = 51
	BlockNetherrack = 87
	BlockSoulSand   = 88
	BlockGlowstone  = 89
	BlockPortal     = 90
	BlockQuartzOre  = 153
	BlockMagma      = 213

	netherLavaLevel = 32
	netherHeight    = 128
)

type netherGenerator115 struct {
	seed int64
	once sync.Once
	impl *hellGenerator115
}

func (g *netherGenerator115) Name() string   { return "nether" }
func (g *netherGenerator115) Version() int32 { return 1 }
func (g *netherGenerator115) Seed() int64    { return g.seed }

func (g *netherGenerator115) source() *hellGenerator115 {
	g.once.Do(func() { g.impl = newHellGenerator115(g.seed) })
	return g.impl
}

func (g *netherGenerator115) Generate(c *Chunk) {
	g.source().generateChunk(c)
}

func (g *netherGenerator115) Populate(w *World, cx, cz int32) {
	g.source().populateChunk(w, cx, cz)
}

type hellGenerator115 struct {
	seed          int64
	lperlinNoise1 *perlinNoise115
	lperlinNoise2 *perlinNoise115
	perlinNoise1  *perlinNoise115
	perlinNoise2  *perlinNoise115
	perlinNoise3  *perlinNoise115
	scaleNoise    *perlinNoise115
	depthNoise    *perlinNoise115
}

func newHellGenerator115(seed int64) *hellGenerator115 {
	rng := newMTRandom(uint32(seed))
	return &hellGenerator115{
		seed:          seed,
		lperlinNoise1: newPerlinNoise115(rng, 16),
		lperlinNoise2: newPerlinNoise115(rng, 16),
		perlinNoise1:  newPerlinNoise115(rng, 8),
		perlinNoise2:  newPerlinNoise115(rng, 4),
		perlinNoise3:  newPerlinNoise115(rng, 4),
		scaleNoise:    newPerlinNoise115(rng, 10),
		depthNoise:    newPerlinNoise115(rng, 16),
	}
}

func (h *hellGenerator115) sampleHeights(ox, oy, oz, xs, ys, zs int) []float64 {
	const (
		s = 684.412
		v = 2053.236
	)
	_ = h.scaleNoise.region3D(ox, oy, oz, xs, 1, zs, 1.0, 0.0, 1.0)
	_ = h.depthNoise.region3D(ox, oy, oz, xs, 1, zs, 100.0, 0.0, 100.0)
	pnr := h.perlinNoise1.region3D(ox, oy, oz, xs, ys, zs, s/80.0, v/60.0, s/80.0)
	ar := h.lperlinNoise1.region3D(ox, oy, oz, xs, ys, zs, s, v, s)
	br := h.lperlinNoise2.region3D(ox, oy, oz, xs, ys, zs, s, v, s)

	yoffs := make([]float64, ys)
	for y := 0; y < ys; y++ {
		val := math.Cos(float64(y)*math.Pi*6.0/float64(ys)) * 2.0
		dd := float64(y)
		if y > ys/2 {
			dd = float64(ys - 1 - y)
		}
		if dd < 4.0 {
			dd = 4.0 - dd
			val -= dd * dd * dd * 10.0
		}
		yoffs[y] = val
	}

	out := make([]float64, xs*ys*zs)
	p := 0
	for x := 0; x < xs; x++ {
		for z := 0; z < zs; z++ {
			for y := 0; y < ys; y++ {
				yval := yoffs[y]
				bb := ar[p] / 512.0
				cc := br[p] / 512.0
				t := (pnr[p]/10.0 + 1.0) / 2.0
				var val float64
				if t < 0 {
					val = bb
				} else if t > 1 {
					val = cc
				} else {
					val = bb + (cc-bb)*t
				}
				val -= yval
				if y > ys-4 {
					slide := float64(y-(ys-4)) / 3.0
					val = val*(1.0-slide) - 10.0*slide
				}
				out[p] = val
				p++
			}
		}
	}
	return out
}

func (h *hellGenerator115) generateChunk(c *Chunk) {
	const (
		chunkW = 4
		chunkH = 16
		xs     = chunkW + 1
		ys     = chunkH + 1
		zs     = chunkW + 1
	)

	dens := h.sampleHeights(int(c.X)*chunkW, 0, int(c.Z)*chunkW, xs, ys, zs)

	for xc := 0; xc < chunkW; xc++ {
		for zc := 0; zc < chunkW; zc++ {
			for yc := 0; yc < chunkH; yc++ {
				const yStep = 1.0 / 8.0
				s000 := dens[((xc+0)*zs+(zc+0))*ys+(yc+0)]
				s010 := dens[((xc+0)*zs+(zc+1))*ys+(yc+0)]
				s100 := dens[((xc+1)*zs+(zc+0))*ys+(yc+0)]
				s110 := dens[((xc+1)*zs+(zc+1))*ys+(yc+0)]

				d00 := (dens[((xc+0)*zs+(zc+0))*ys+(yc+1)] - s000) * yStep
				d01 := (dens[((xc+0)*zs+(zc+1))*ys+(yc+1)] - s010) * yStep
				d10 := (dens[((xc+1)*zs+(zc+0))*ys+(yc+1)] - s100) * yStep
				d11 := (dens[((xc+1)*zs+(zc+1))*ys+(yc+1)] - s110) * yStep

				for y := 0; y < 8; y++ {
					const xzStep = 1.0 / 4.0
					v00 := s000
					v01 := s010
					dx0 := (s100 - s000) * xzStep
					dx1 := (s110 - s010) * xzStep

					wy := yc*8 + y
					for x := 0; x < 4; x++ {
						wx := xc*4 + x
						val := v00
						dz := (v01 - v00) * xzStep
						for z := 0; z < 4; z++ {
							wz := zc*4 + z
							var id byte
							if val > 0.0 {
								id = BlockNetherrack
							} else if wy < netherLavaLevel {
								id = BlockLava
							} else {
								id = BlockAir
							}
							c.blocks[blockIndex(wx, wy, wz)] = id
							val += dz
						}
						v00 += dx0
						v01 += dx1
					}
					s000 += d00
					s010 += d01
					s100 += d10
					s110 += d11
				}
			}
		}
	}

	const surfScale = 1.0 / 32.0
	sandNoise := h.perlinNoise2.region3D(int(c.X)*16, int(c.Z)*16, 0, 16, 16, 1, surfScale, surfScale, 1.0)
	gravelNoise := h.perlinNoise2.region3D(int(c.X)*16, 109, int(c.Z)*16, 16, 1, 16, surfScale, 1.0, surfScale)
	depthNoise := h.perlinNoise3.region3D(int(c.X)*16, int(c.Z)*16, 0, 16, 16, 1, surfScale*2.0, surfScale*2.0, surfScale*2.0)

	rng := populationRandom115(h.seed^0x6e657468, c.X, c.Z)

	for x := 0; x < 16; x++ {
		for z := 0; z < 16; z++ {
			c.setBiome(x, z, BiomeHell)

			sand := sandNoise[x+z*16]+rng.Float64()*0.2 > 0.0
			gravel := gravelNoise[x+z*16]+rng.Float64()*0.2 > 0.0
			runDepth := int(depthNoise[x+z*16]/3.0 + 3.0 + rng.Float64()*0.25)

			run := -1
			top := byte(BlockNetherrack)
			material := byte(BlockNetherrack)

			for y := netherHeight - 1; y >= 0; y-- {
				if y >= netherHeight-1-rng.Intn(5) || y <= rng.Intn(5) {
					c.blocks[blockIndex(x, y, z)] = BlockBedrock
					continue
				}
				old := c.blocks[blockIndex(x, y, z)]
				if old == BlockAir {
					run = -1
				} else if old == BlockNetherrack {
					if run == -1 {
						if runDepth <= 0 {
							top = BlockAir
							material = BlockNetherrack
						} else if y >= netherLavaLevel-4 && y <= netherLavaLevel+1 {
							top = BlockNetherrack
							material = BlockNetherrack
							if gravel {
								top = BlockGravel
								material = BlockNetherrack
							}
							if sand {
								top = BlockSoulSand
								material = BlockSoulSand
							}
						}
						if y < netherLavaLevel && top == BlockAir {
							top = BlockLava
						}
						run = runDepth
						if y >= netherLavaLevel-1 {
							c.blocks[blockIndex(x, y, z)] = top
						} else {
							c.blocks[blockIndex(x, y, z)] = material
						}
					} else if run > 0 {
						run--
						c.blocks[blockIndex(x, y, z)] = material
					}
				}
			}
		}
	}
}

func (h *hellGenerator115) populateChunk(w *World, cx, cz int32) {
	for dx := int32(-1); dx <= 1; dx++ {
		for dz := int32(-1); dz <= 1; dz++ {
			_ = w.chunkForGenerated(cx+dx, cz+dz)
		}
	}
	rng := populationRandom115(h.seed^0x48454c4c, cx, cz)
	baseX := cx * 16
	baseZ := cz * 16

	for i := 0; i < 8; i++ {
		x := baseX + int32(rng.Intn(16))
		y := int32(rng.Intn(120) + 4)
		z := baseZ + int32(rng.Intn(16))
		placeHellSpring(w, x, y, z, false)
	}

	fireCount := rng.Intn(rng.Intn(10)+1) + 1
	for i := 0; i < fireCount; i++ {
		x := baseX + int32(rng.Intn(16))
		y := int32(rng.Intn(120) + 4)
		z := baseZ + int32(rng.Intn(16))
		placeHellFire(w, rng, x, y, z)
	}

	glowPass1 := rng.Intn(rng.Intn(10) + 1)
	for i := 0; i < glowPass1; i++ {
		x := baseX + int32(rng.Intn(16))
		y := int32(rng.Intn(120) + 4)
		z := baseZ + int32(rng.Intn(16))
		placeGlowstoneCluster(w, rng, x, y, z)
	}
	for i := 0; i < 10; i++ {
		x := baseX + int32(rng.Intn(16))
		y := int32(rng.Intn(128))
		z := baseZ + int32(rng.Intn(16))
		placeGlowstoneCluster(w, rng, x, y, z)
	}

	if rng.Intn(2) == 0 {
		x := baseX + int32(rng.Intn(16))
		y := int32(rng.Intn(128))
		z := baseZ + int32(rng.Intn(16))
		placeHellMushroom(w, rng, x, y, z, BlockBrownMushroom)
	}
	if rng.Intn(2) == 0 {
		x := baseX + int32(rng.Intn(16))
		y := int32(rng.Intn(128))
		z := baseZ + int32(rng.Intn(16))
		placeHellMushroom(w, rng, x, y, z, BlockRedMushroom)
	}

	for i := 0; i < 16; i++ {
		x := baseX + int32(rng.Intn(16))
		y := int32(rng.Intn(108) + 10)
		z := baseZ + int32(rng.Intn(16))
		placeNetherVein(w, rng, x, y, z, BlockQuartzOre, 14)
	}

	for i := 0; i < 16; i++ {
		x := baseX + int32(rng.Intn(16))
		y := int32(rng.Intn(108) + 10)
		z := baseZ + int32(rng.Intn(16))
		placeHellSpring(w, x, y, z, true)
	}

	for i := 0; i < 4; i++ {
		x := baseX + int32(rng.Intn(16))
		y := int32(rng.Intn(10) + 27)
		z := baseZ + int32(rng.Intn(16))
		placeNetherVein(w, rng, x, y, z, BlockMagma, 28)
	}
}

func placeHellSpring(w *World, x, y, z int32, hidden bool) {
	if y <= 2 || y >= netherHeight-2 {
		return
	}
	if w.GetGeneratedBlock(x, y+1, z) != BlockNetherrack {
		return
	}
	cur := w.GetGeneratedBlock(x, y, z)
	if cur != BlockAir && cur != BlockNetherrack {
		return
	}
	rockCount, airCount := 0, 0
	dirs := [5][3]int32{{-1, 0, 0}, {1, 0, 0}, {0, 0, -1}, {0, 0, 1}, {0, -1, 0}}
	for _, d := range dirs {
		id := w.GetGeneratedBlock(x+d[0], y+d[1], z+d[2])
		if id == BlockNetherrack {
			rockCount++
		} else if id == BlockAir {
			airCount++
		}
	}
	if (!hidden && rockCount == 4 && airCount == 1) || (hidden && rockCount == 5) {
		w.SetGeneratedBlock(x, y, z, BlockLava, 0)
	}
}

func placeHellFire(w *World, rng *mtRandom, x, y, z int32) {
	for i := 0; i < 64; i++ {
		px := x + int32(rng.Intn(8)-rng.Intn(8))
		py := y + int32(rng.Intn(4)-rng.Intn(4))
		pz := z + int32(rng.Intn(8)-rng.Intn(8))
		if py <= 1 || py >= netherHeight-2 {
			continue
		}
		if w.GetGeneratedBlock(px, py, pz) == BlockAir && w.GetGeneratedBlock(px, py-1, pz) == BlockNetherrack {
			w.SetGeneratedBlock(px, py, pz, BlockFire, 0)
		}
	}
}

func placeGlowstoneCluster(w *World, rng *mtRandom, x, y, z int32) {
	if y <= 4 || y >= netherHeight-3 {
		return
	}
	if w.GetGeneratedBlock(x, y, z) != BlockAir || w.GetGeneratedBlock(x, y+1, z) != BlockNetherrack {
		return
	}
	w.SetGeneratedBlock(x, y, z, BlockGlowstone, 0)
	dirs := [6][3]int32{{-1, 0, 0}, {1, 0, 0}, {0, -1, 0}, {0, 1, 0}, {0, 0, -1}, {0, 0, 1}}
	for i := 0; i < 450; i++ {
		px := x + int32(rng.Intn(8)-rng.Intn(8))
		py := y - int32(rng.Intn(12))
		pz := z + int32(rng.Intn(8)-rng.Intn(8))
		if py <= 2 || py >= netherHeight-2 || w.GetGeneratedBlock(px, py, pz) != BlockAir {
			continue
		}
		neighbors := 0
		for _, d := range dirs {
			if w.GetGeneratedBlock(px+d[0], py+d[1], pz+d[2]) == BlockGlowstone {
				neighbors++
			}
		}
		if neighbors == 1 {
			w.SetGeneratedBlock(px, py, pz, BlockGlowstone, 0)
		}
	}
}

func placeHellMushroom(w *World, rng *mtRandom, x, y, z, blockID int32) {
	for i := 0; i < 24; i++ {
		px := x + int32(rng.Intn(8)-rng.Intn(8))
		py := y + int32(rng.Intn(4)-rng.Intn(4))
		pz := z + int32(rng.Intn(8)-rng.Intn(8))
		if py <= 2 || py >= netherHeight-2 {
			continue
		}
		if w.GetGeneratedBlock(px, py, pz) == BlockAir {
			below := w.GetGeneratedBlock(px, py-1, pz)
			if below == BlockNetherrack || below == BlockSoulSand {
				w.SetGeneratedBlock(px, py, pz, blockID, 0)
			}
		}
	}
}

func placeNetherVein(w *World, rng *mtRandom, x, y, z, oreID int32, size int) {
	angle := rng.Float64() * math.Pi
	x0 := float64(x) + math.Sin(angle)*float64(size)/8.0
	x1 := float64(x) - math.Sin(angle)*float64(size)/8.0
	z0 := float64(z) + math.Cos(angle)*float64(size)/8.0
	z1 := float64(z) - math.Cos(angle)*float64(size)/8.0
	y0 := float64(y) + float64(rng.Intn(3)-2)
	y1 := float64(y) + float64(rng.Intn(3)-2)

	for i := 0; i < size; i++ {
		t := float64(i) / float64(size)
		cx := x0 + (x1-x0)*t
		cy := y0 + (y1-y0)*t
		cz := z0 + (z1-z0)*t
		r := rng.Float64() * float64(size) / 16.0
		hr := (math.Sin(t*math.Pi)+1.0)*r + 1.0
		vr := (math.Sin(t*math.Pi)+1.0)*r + 1.0

		minX := int32(math.Floor(cx - hr/2.0))
		maxX := int32(math.Floor(cx + hr/2.0))
		minY := int32(math.Floor(cy - vr/2.0))
		maxY := int32(math.Floor(cy + vr/2.0))
		minZ := int32(math.Floor(cz - hr/2.0))
		maxZ := int32(math.Floor(cz + hr/2.0))

		for bx := minX; bx <= maxX; bx++ {
			dx := (float64(bx) + 0.5 - cx) / (hr / 2.0)
			if dx*dx >= 1.0 {
				continue
			}
			for by := minY; by <= maxY; by++ {
				if by <= 4 || by >= netherHeight-5 {
					continue
				}
				dy := (float64(by) + 0.5 - cy) / (vr / 2.0)
				if dx*dx+dy*dy >= 1.0 {
					continue
				}
				for bz := minZ; bz <= maxZ; bz++ {
					dz := (float64(bz) + 0.5 - cz) / (hr / 2.0)
					if dx*dx+dy*dy+dz*dz < 1.0 && w.GetGeneratedBlock(bx, by, bz) == BlockNetherrack {
						w.SetGeneratedBlock(bx, by, bz, oreID, 0)
					}
				}
			}
		}
	}
}

func (w *World) FindSafeNetherSpawn(cx, cz, radius int32) (int32, int32, int32) {
	for r := int32(0); r <= radius; r += 2 {
		for dx := -r; dx <= r; dx += 2 {
			for dz := -r; dz <= r; dz += 2 {
				if r > 0 && abs32w(dx) != r && abs32w(dz) != r {
					continue
				}
				x, z := cx+dx, cz+dz
				for y := int32(34); y <= 105; y++ {
					floor := w.GetBlock(x, y-1, z)
					if floor == BlockAir || floor == BlockLava || floor == BlockLavaFlowing || floor == BlockFire {
						continue
					}
					if w.GetBlock(x, y, z) == BlockAir && w.GetBlock(x, y+1, z) == BlockAir {
						return x, y, z
					}
				}
			}
		}
	}

	for dx := int32(-1); dx <= 1; dx++ {
		for dz := int32(-1); dz <= 1; dz++ {
			w.SetBlock(cx+dx, 63, cz+dz, BlockNetherrack, 0)
			w.SetBlock(cx+dx, 64, cz+dz, BlockAir, 0)
			w.SetBlock(cx+dx, 65, cz+dz, BlockAir, 0)
			w.SetBlock(cx+dx, 66, cz+dz, BlockAir, 0)
		}
	}
	return cx, 64, cz
}

func abs32w(v int32) int32 {
	if v < 0 {
		return -v
	}
	return v
}
