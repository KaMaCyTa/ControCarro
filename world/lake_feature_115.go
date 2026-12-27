//   _____            _             _____
//  / ____|          | |           / ____|
// | |     ___  _ __ | |_ _ __ ___| |     __ _ _ __ _ __ ___
// | |    / _ \| '_ \| __| '__/ _ \ |    / _` | '__| '__/ _ \
// | |___| (_) | | | | |_| | | (_) | |___| (_| | |  | | | (_) |
//  \_____\___/|_| |_|\__|_|  \___/ \_____\__,_|_|  |_|  \___/
// author: vk.com/kamacyta

package world

func lakeUnit115(raw uint32) float32 {
	return float32(float64(raw) * (1.0 / 4294967296.0))
}

func lakeIndex115(x, y, z int) int { return (x*16+z)*8 + y }

func lakeBoundary115(mask []bool, x, y, z int) bool {
	if mask[lakeIndex115(x, y, z)] {
		return false
	}
	return (x > 0 && mask[lakeIndex115(x-1, y, z)]) ||
		(x < 15 && mask[lakeIndex115(x+1, y, z)]) ||
		(z > 0 && mask[lakeIndex115(x, y, z-1)]) ||
		(z < 15 && mask[lakeIndex115(x, y, z+1)]) ||
		(y > 0 && mask[lakeIndex115(x, y-1, z)]) ||
		(y < 7 && mask[lakeIndex115(x, y+1, z)])
}

func lakeLiquid115(id int32) bool {
	switch id {
	case BlockWater, BlockWaterFlowing, BlockLava, BlockLavaFlowing:
		return true
	default:
		return false
	}
}

func lakeSolid115(id int32) bool {
	switch id {
	case BlockAir, BlockWater, BlockWaterFlowing, BlockLava, BlockLavaFlowing,
		BlockTallGrass, BlockDoublePlant, BlockDandelion, BlockRedFlower,
		BlockDeadBush, BlockSnowLayer, BlockVine:
		return false
	default:
		return true
	}
}

func placeLakeFeature115(w *World, rng *mtRandom, px, py, pz int32, liquid int32) bool {

	ox, oz := px-8, pz-8
	for py > 1 && w.GetGeneratedBlock(ox+8, py, oz+8) == BlockAir {
		py--
	}
	py -= 4
	if py < 0 {
		return false
	}

	mask := make([]bool, 16*8*16)
	blobs := 4 + int(rng.Uint32()&3)
	for n := 0; n < blobs; n++ {
		sx := lakeUnit115(rng.Uint32())*6 + 3
		sy := lakeUnit115(rng.Uint32())*4 + 2
		sz := lakeUnit115(rng.Uint32())*6 + 3
		cx := lakeUnit115(rng.Uint32())*(16-sx-2) + 1 + sx*0.5
		cy := lakeUnit115(rng.Uint32())*(8-sy-4) + 2 + sy*0.5
		cz := lakeUnit115(rng.Uint32())*(16-sz-2) + 1 + sz*0.5

		for x := 1; x < 15; x++ {
			dx := (float32(x) - cx) / (sx * 0.5)
			dx2 := dx * dx
			for z := 1; z < 15; z++ {
				dz := (float32(z) - cz) / (sz * 0.5)
				dxz2 := dx2 + dz*dz
				if dxz2 >= 1 {
					continue
				}
				for y := 1; y < 7; y++ {
					dy := (float32(y) - cy) / (sy * 0.5)
					if dxz2+dy*dy < 1 {
						mask[lakeIndex115(x, y, z)] = true
					}
				}
			}
		}
	}

	for x := 0; x < 16; x++ {
		for z := 0; z < 16; z++ {
			for y := 0; y < 8; y++ {
				if !lakeBoundary115(mask, x, y, z) {
					continue
				}
				id := w.GetGeneratedBlock(ox+int32(x), py+int32(y), oz+int32(z))
				if y >= 4 {
					if lakeLiquid115(id) {
						return false
					}
				} else if !lakeSolid115(id) && id != liquid {
					return false
				}
			}
		}
	}

	for x := 0; x < 16; x++ {
		for z := 0; z < 16; z++ {
			for y := 0; y < 8; y++ {
				if !mask[lakeIndex115(x, y, z)] {
					continue
				}
				id := int32(BlockAir)
				if y < 4 {
					id = liquid
				}
				w.SetGeneratedBlock(ox+int32(x), py+int32(y), oz+int32(z), id, 0)
			}
		}
	}

	for x := 0; x < 16; x++ {
		for z := 0; z < 16; z++ {
			for y := 4; y < 8; y++ {
				if !mask[lakeIndex115(x, y, z)] {
					continue
				}
				bx, by, bz := ox+int32(x), py+int32(y)-1, oz+int32(z)
				if by >= 0 && w.GetGeneratedBlock(bx, by, bz) == BlockDirt && w.GetGeneratedBlock(bx, by+1, bz) == BlockAir {
					w.SetGeneratedBlock(bx, by, bz, BlockGrass, 0)
				}
			}
		}
	}

	if liquid == BlockLava || liquid == BlockLavaFlowing {
		for x := 0; x < 16; x++ {
			for z := 0; z < 16; z++ {
				for y := 0; y < 8; y++ {
					if !lakeBoundary115(mask, x, y, z) {
						continue
					}
					if y >= 4 && rng.Uint32()&1 == 0 {
						continue
					}
					bx, by, bz := ox+int32(x), py+int32(y), oz+int32(z)
					if lakeSolid115(w.GetGeneratedBlock(bx, by, bz)) {
						w.SetGeneratedBlock(bx, by, bz, BlockStone, 0)
					}
				}
			}
		}
	}
	return true
}

func populateLakes115(w *World, seed int64, cx, cz int32, biome byte) {
	rng := populationRandom115(seed, cx, cz)
	base := byte(baseBiome115(int(biome)))

	waterPlaced := false
	if base != BiomeDesert && base != BiomeDesertHills && rng.Uint32()&3 == 0 {
		x := cx*16 + 3 + int32(rng.Uint32()%9)
		y := int32(rng.Uint32() & 127)
		z := cz*16 + 3 + int32(rng.Uint32()%9)
		placeLakeFeature115(w, rng, x, y, z, BlockWater)
		waterPlaced = true
	}
	if waterPlaced {
		return
	}

	if rng.Uint32()&7 != 0 {
		return
	}
	x := cx*16 + 3 + int32(rng.Uint32()%9)
	bound := int32(rng.Uint32()%120) + 8
	y := int32(rng.Uint32() % uint32(bound))
	z := cz*16 + 3 + int32(rng.Uint32()%9)
	if y < 60 {
		return
	}
	if y >= 64 && rng.Uint32()%10 != 0 {
		return
	}
	placeLakeFeature115(w, rng, x, y, z, BlockLava)
}
