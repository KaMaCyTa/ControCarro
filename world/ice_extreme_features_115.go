//   _____            _             _____
//  / ____|          | |           / ____|
// | |     ___  _ __ | |_ _ __ ___| |     __ _ _ __ _ __ ___
// | |    / _ \| '_ \| __| '__/ _ \ |    / _` | '__| '__/ _ \
// | |___| (_) | | | | |_| | | (_) | |___| (_| | |  | | | (_) |
//  \_____\___/|_| |_|\__|_|  \___/ \_____\__,_|_|  |_|  \___/
// author: vk.com/kamacyta

package world

import "math"

func populateIceSpikesPreDecoration115(w *World, rng *mtRandom, cx, cz int32, biome byte) {
	if biome != BiomeIcePlains+128 {
		return
	}
	for i := 0; i < 3; i++ {
		x := cx*16 + int32(rng.Uint32()&15)
		z := cz*16 + int32(rng.Uint32()&15)
		y := aboveTopSolidGeneratedY115(w, x, z)
		placeIceSpikeFeature115(w, rng, x, y, z)
	}
	for i := 0; i < 2; i++ {
		x := cx*16 + int32(rng.Uint32()&15)
		z := cz*16 + int32(rng.Uint32()&15)
		y := aboveTopSolidGeneratedY115(w, x, z)
		placeIcePatchFeature115(w, rng, x, y, z, 4)
	}
}

func descendThroughAir115(w *World, x, y, z int32) int32 {
	for y > 2 && w.GetGeneratedBlock(x, y, z) == BlockAir {
		y--
	}
	return y
}

func placeIcePatchFeature115(w *World, rng *mtRandom, x, y, z int32, radiusParam int) bool {
	y = descendThroughAir115(w, x, y, z)
	if w.GetGeneratedBlock(x, y, z) != BlockSnow {
		return false
	}
	radius := 2
	if radiusParam > 2 {
		radius += int(rng.Uint32() % uint32(radiusParam-2))
	}
	r2 := radius * radius
	for bx := x - int32(radius); bx <= x+int32(radius); bx++ {
		for bz := z - int32(radius); bz <= z+int32(radius); bz++ {
			dx, dz := int(bx-x), int(bz-z)
			if dx*dx+dz*dz > r2 {
				continue
			}
			for by := y - 1; by <= y+1; by++ {
				if by < 0 || by >= Height {
					continue
				}
				switch w.GetGeneratedBlock(bx, by, bz) {
				case BlockDirt, BlockGrass, BlockSnow:
					w.SetGeneratedBlock(bx, by, bz, BlockPackedIce, 0)
				}
			}
		}
	}
	return true
}

func iceSpikeReplaceable115(id int32, root bool) bool {
	switch id {
	case BlockAir, BlockDirt, BlockSnow, BlockIce:
		return true
	case BlockPackedIce:
		return root
	default:
		return false
	}
}

func placeIceSpikeFeature115(w *World, rng *mtRandom, x, y, z int32) bool {
	y = descendThroughAir115(w, x, y, z)
	if w.GetGeneratedBlock(x, y, z) != BlockSnow {
		return false
	}
	y += int32(rng.Uint32() & 3)
	height := 7 + int(rng.Uint32()&3)
	radius := height/4 + int(rng.Uint32()&1)
	if radius > 1 && rng.Uint32()%60 == 0 {
		y += 10 + int32(rng.Uint32()%30)
	}

	for layer := 0; layer < height; layer++ {
		f := float32(1-float32(layer)/float32(height)) * float32(radius)
		r := int(math.Ceil(float64(f)))
		f2 := f * f
		for dx := -r; dx <= r; dx++ {
			ax := float32(absInt115(dx)) - 0.25
			for dz := -r; dz <= r; dz++ {
				az := float32(absInt115(dz)) - 0.25
				if dx != 0 || dz != 0 {
					if ax*ax+az*az > f2 {
						continue
					}
				}
				edge := dx == -r || dx == r || dz == -r || dz == r
				if edge && rng.Float32() > 0.75 {
					continue
				}
				px, pz := x+int32(dx), z+int32(dz)
				py := y + int32(layer)
				if py >= 0 && py < Height && iceSpikeReplaceable115(w.GetGeneratedBlock(px, py, pz), false) {
					w.SetGeneratedBlock(px, py, pz, BlockPackedIce, 0)
				}
				if layer != 0 && r > 1 {
					py = y - int32(layer)
					if py >= 0 && py < Height && iceSpikeReplaceable115(w.GetGeneratedBlock(px, py, pz), false) {
						w.SetGeneratedBlock(px, py, pz, BlockPackedIce, 0)
					}
				}
			}
		}
	}

	rootRadius := radius - 1
	if rootRadius < 0 {
		rootRadius = 0
	} else if rootRadius > 1 {
		rootRadius = 1
	}
	for dx := -rootRadius; dx <= rootRadius; dx++ {
		for dz := -rootRadius; dz <= rootRadius; dz++ {
			px, pz := x+int32(dx), z+int32(dz)
			py := y - 1
			budget := 50
			if absInt115(dx) == 1 && absInt115(dz) == 1 {
				budget = int(rng.Uint32() % 5)
			}
			for py > 50 {
				id := w.GetGeneratedBlock(px, py, pz)
				if !iceSpikeReplaceable115(id, true) {
					break
				}
				w.SetGeneratedBlock(px, py, pz, BlockPackedIce, 0)
				py--
				budget--
				if budget <= 0 {
					py -= int32(rng.Uint32()%5 + 1)
					budget = int(rng.Uint32() % 5)
				}
			}
		}
	}
	return true
}

func absInt115(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

func populateExtremeHillsPostDecoration115(w *World, rng *mtRandom, cx, cz int32, biome byte) {
	base := byte(baseBiome115(int(biome)))
	if base != BiomeExtremeHills && base != BiomeExtremeHillsEdge && base != BiomeExtremeHillsPlus {
		return
	}
	emeralds := int(rng.Uint32()%6) + 3
	for i := 0; i < emeralds; i++ {
		x := cx*16 + int32(rng.Uint32()&15)
		y := int32(rng.Uint32()%28) + 4
		z := cz*16 + int32(rng.Uint32()&15)
		if w.GetGeneratedBlock(x, y, z) == BlockStone {
			w.SetGeneratedBlock(x, y, z, BlockEmeraldOre, 0)
		}
	}
	for i := 0; i < 7; i++ {
		x := cx*16 + int32(rng.Uint32()&15)
		y := int32(rng.Uint32() & 31)
		z := cz*16 + int32(rng.Uint32()&15)
		placeOreVeinV2(w, rng, x, y, z, BlockMonsterEgg, 0, 8)
	}
}
