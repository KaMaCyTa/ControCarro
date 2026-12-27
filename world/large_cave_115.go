//   _____            _             _____
//  / ____|          | |           / ____|
// | |     ___  _ __ | |_ _ __ ___| |     __ _ _ __ _ __ ___
// | |    / _ \| '_ \| __| '__/ _ \ |    / _` | '__| '__/ _ \
// | |___| (_) | | | | |_| | | (_) | |___| (_| | |  | | | (_) |
//  \_____\___/|_| |_|\__|_|  \___/ \_____\__,_|_|  |_|  \___/
// author: vk.com/kamacyta

package world

import "math"

func carveLargeCaves115(c *Chunk, seed int64) {
	root := newMTRandom(uint32(seed))
	xMul := (root.Uint32() >> 1) | 1
	zMul := (root.Uint32() >> 1) | 1

	for sx := c.X - 8; sx <= c.X+8; sx++ {
		for sz := c.Z - 8; sz <= c.Z+8; sz++ {
			s := uint32(sx)*xMul + uint32(sz)*zMul
			s ^= uint32(seed)
			rng := newMTRandom(s)
			addCaveFeature115(c, rng, sx, sz)
		}
	}
}

func addCaveFeature115(c *Chunk, rng *mtRandom, sourceX, sourceZ int32) {

	a := int(rng.Uint32() % 40)
	b := int(rng.Uint32() % uint32(a+1))
	caves := int(rng.Uint32() % uint32(b+1))
	if rng.Uint32()%15 != 0 {
		caves = 0
	}

	for cave := 0; cave < caves; cave++ {
		x := float32(sourceX*16 + int32(rng.Uint32()&15))
		yBound := int(rng.Uint32()%120) + 8
		y := float32(rng.Uint32() % uint32(yBound))
		z := float32(sourceZ*16 + int32(rng.Uint32()&15))

		tunnels := 1
		if rng.Uint32()&3 == 0 {
			addCaveRoom115(c, rng, x, y, z)
			tunnels += int(rng.Uint32() & 3)
		}
		for i := 0; i < tunnels; i++ {
			yaw := rng.Float32() * float32(math.Pi*2)
			pitch := (rng.Float32() - 0.5) * 0.25
			width := rng.Float32()*2 + rng.Float32()

			addCaveTunnel115(c, rng, x, y, z, width, yaw, pitch, 0, 0, 1)
		}
	}
}

func addCaveRoom115(c *Chunk, parent *mtRandom, x, y, z float32) {
	width := 1 + parent.Float32()*6
	addCaveTunnel115(c, parent, x, y, z, width, 0, 0, -1, -1, 0.5)
}

func addCaveTunnel115(c *Chunk, parent *mtRandom, x, y, z, width, yaw, pitch float32, step, dist int, yScale float32) {

	rng := newMTRandom(parent.Uint32() >> 1)

	xMid := float32(c.X*16 + 8)
	zMid := float32(c.Z*16 + 8)
	pitchVel, yawVel := float32(0), float32(0)

	if dist <= 0 {
		const maxDist = 8*16 - 16
		dist = maxDist - int(rng.Uint32()%uint32(maxDist/4))
	}
	singleStep := false
	if step == -1 {
		step = dist / 2
		singleStep = true
	}
	if dist < 2 {
		return
	}
	splitPoint := int(rng.Uint32()%uint32(dist/2)) + dist/4
	steep := rng.Uint32()%6 == 0

	for ; step < dist; step++ {
		rad := float32(1.5) + float32(math.Sin(float64(float32(step)*float32(math.Pi)/float32(dist))))*width
		yRad := rad * yScale

		cosPitch := float32(math.Cos(float64(pitch)))
		x += float32(math.Cos(float64(yaw))) * cosPitch
		y += float32(math.Sin(float64(pitch)))
		z += float32(math.Sin(float64(yaw))) * cosPitch

		if steep {
			pitch *= 0.92
		} else {
			pitch *= 0.7
		}
		pitch += pitchVel * 0.1
		yaw += yawVel * 0.1
		pitchVel *= 0.9
		yawVel *= 0.75
		pitchVel += (rng.Float32() - rng.Float32()) * rng.Float32() * 2
		yawVel += (rng.Float32() - rng.Float32()) * rng.Float32() * 4

		if !singleStep && step == splitPoint && width > 1 && dist > 0 {
			childWidth := rng.Float32()*0.5 + 0.5
			addCaveTunnel115(c, rng, x, y, z, childWidth, yaw-float32(math.Pi/2), pitch/3, step, dist, 1)
			childWidth = rng.Float32()*0.5 + 0.5
			addCaveTunnel115(c, rng, x, y, z, childWidth, yaw+float32(math.Pi/2), pitch/3, step, dist, 1)
			return
		}
		if !singleStep && rng.Uint32()&3 == 0 {
			continue
		}

		dx := x - xMid
		dz := z - zMid
		remaining := float32(dist - step)
		reach := width + 18
		if dx*dx+dz*dz-remaining*remaining > reach*reach {
			return
		}
		if x < xMid-16-rad*2 || z < zMid-16-rad*2 || x > xMid+16+rad*2 || z > zMid+16+rad*2 {
			if singleStep {
				break
			}
			continue
		}

		x0 := int(math.Floor(float64(x-rad))) - int(c.X)*16 - 1
		x1 := int(math.Floor(float64(x+rad))) - int(c.X)*16 + 1
		y0 := int(math.Floor(float64(y-yRad))) - 1
		y1 := int(math.Floor(float64(y+yRad))) + 1
		z0 := int(math.Floor(float64(z-rad))) - int(c.Z)*16 - 1
		z1 := int(math.Floor(float64(z+rad))) - int(c.Z)*16 + 1
		if x0 < 0 {
			x0 = 0
		}
		if x1 > 16 {
			x1 = 16
		}
		if y0 < 1 {
			y0 = 1
		}
		if y1 > 120 {
			y1 = 120
		}
		if z0 < 0 {
			z0 = 0
		}
		if z1 > 16 {
			z1 = 16
		}
		if x0 >= x1 || y0 >= y1 || z0 >= z1 {
			if singleStep {
				break
			}
			continue
		}

		water := false
		for xx := x0; xx < x1 && !water; xx++ {
			for zz := z0; zz < z1 && !water; zz++ {
				for yy := y1 + 1; yy >= y0-1; yy-- {
					if yy < 0 || yy >= Height {
						continue
					}
					id := c.blocks[blockIndex(xx, yy, zz)]
					if id == BlockWater || id == BlockWaterFlowing {
						water = true
						break
					}
					if yy != y0-1 && xx != x0 && xx != x1-1 && zz != z0 && zz != z1-1 {
						yy = y0
					}
				}
			}
		}
		if water {
			if singleStep {
				break
			}
			continue
		}

		for xx := x0; xx < x1; xx++ {
			nx := (float32(int32(xx)+c.X*16) + 0.5 - x) / rad
			for zz := z0; zz < z1; zz++ {
				nz := (float32(int32(zz)+c.Z*16) + 0.5 - z) / rad
				if nx*nx+nz*nz >= 1 {
					continue
				}
				hadSurface := false
				for yy := y1 - 1; yy >= y0; yy-- {
					ny := (float32(yy) + 0.5 - y) / yRad
					if ny <= -0.7 || nx*nx+ny*ny+nz*nz >= 1 {
						continue
					}
					idx := blockIndex(xx, yy, zz)
					id := c.blocks[idx]
					if id == BlockGrass || id == BlockMycelium {
						hadSurface = true
					}
					above := byte(BlockAir)
					if yy+1 < Height {
						above = c.blocks[blockIndex(xx, yy+1, zz)]
					}
					if !caveDiggable115(id, above) {
						continue
					}
					if yy < 10 {
						c.setBlock(xx, yy, zz, BlockLava, 0)
					} else {
						c.setBlock(xx, yy, zz, BlockAir, 0)
						if hadSurface && yy > 0 {
							below := blockIndex(xx, yy-1, zz)
							if c.blocks[below] == BlockDirt {
								c.setBlock(xx, yy-1, zz, caveTopBlock115(c.getBiome(xx, zz)), 0)
							}
						}
					}
				}
			}
		}
		if singleStep {
			break
		}
	}
}

func caveDiggable115(id, above byte) bool {
	switch id {
	case BlockStone, BlockDirt, BlockGrass, BlockHardenedClay, BlockStainedClay,
		BlockSandstone, 179, BlockMycelium, 243:
		return true
	case BlockSand:
		return above != BlockWater
	default:
		return false
	}
}

func caveTopBlock115(biome byte) byte {
	switch baseBiome115(int(biome)) {
	case int(BiomeMushroomIsland), int(BiomeMushroomShore):
		return BlockMycelium
	case int(BiomeDesert), int(BiomeDesertHills), int(BiomeBeach):
		return BlockSand
	default:
		return BlockGrass
	}
}
