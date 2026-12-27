//   _____            _             _____
//  / ____|          | |           / ____|
// | |     ___  _ __ | |_ _ __ ___| |     __ _ _ __ _ __ ___
// | |    / _ \| '_ \| __| '__/ _ \ |    / _` | '__| '__/ _ \
// | |___| (_) | | | | |_| | | (_) | |___| (_| | |  | | | (_) |
//  \_____\___/|_| |_|\__|_|  \___/ \_____\__,_|_|  |_|  \___/
// author: vk.com/kamacyta

package world

func generatedWater115(id int32) bool { return id == BlockWater || id == BlockWaterFlowing }

func populateSurfacePatches115(w *World, rng *mtRandom, cx, cz int32) {
	for i := 0; i < 3; i++ {
		x, z := cx*16+int32(rng.Uint32()&15), cz*16+int32(rng.Uint32()&15)
		y := w.HighestGeneratedBlock(x, z)
		placeSandFeature115(w, rng, x, y, z, BlockSand, 7)
	}
	{
		x, z := cx*16+int32(rng.Uint32()&15), cz*16+int32(rng.Uint32()&15)
		y := w.HighestGeneratedBlock(x, z)
		placeClayFeature115(w, rng, x, y, z, 4)
	}
	{
		x, z := cx*16+int32(rng.Uint32()&15), cz*16+int32(rng.Uint32()&15)
		y := w.HighestGeneratedBlock(x, z)
		placeSandFeature115(w, rng, x, y, z, BlockGravel, 6)
	}
}

func placeClayFeature115(w *World, rng *mtRandom, x, y, z int32, radiusParam int) bool {
	if y < 0 || y >= Height || !generatedWater115(w.GetGeneratedBlock(x, y, z)) {
		return false
	}
	r := 2
	if radiusParam > 2 {
		r += int(rng.Uint32() % uint32(radiusParam-2))
	}
	r2 := r * r
	for bx := x - int32(r); bx <= x+int32(r); bx++ {
		for bz := z - int32(r); bz <= z+int32(r); bz++ {
			dx, dz := int(bx-x), int(bz-z)
			if dx*dx+dz*dz > r2 {
				continue
			}
			for by := y - 1; by <= y+1; by++ {
				if by < 0 || by >= Height {
					continue
				}
				id := w.GetGeneratedBlock(bx, by, bz)
				if id == BlockDirt || id == BlockClay {
					w.SetGeneratedBlock(bx, by, bz, BlockClay, 0)
				}
			}
		}
	}
	return true
}

func placeSandFeature115(w *World, rng *mtRandom, x, y, z, state int32, radiusParam int) bool {
	if y < 0 || y >= Height || !generatedWater115(w.GetGeneratedBlock(x, y, z)) {
		return false
	}
	r := 2
	if radiusParam > 2 {
		r += int(rng.Uint32() % uint32(radiusParam-2))
	}
	r2 := r * r
	for bx := x - int32(r); bx <= x+int32(r); bx++ {
		for bz := z - int32(r); bz <= z+int32(r); bz++ {
			dx, dz := int(bx-x), int(bz-z)
			if dx*dx+dz*dz > r2 {
				continue
			}
			for by := y - 2; by <= y+2; by++ {
				if by < 0 || by >= Height {
					continue
				}
				id := w.GetGeneratedBlock(bx, by, bz)
				if id == BlockDirt || id == BlockGrass {
					w.SetGeneratedBlock(bx, by, bz, state, 0)
				}
			}
		}
	}
	return true
}

func placeSpringFeature115(w *World, x, y, z, liquid int32) bool {
	if y <= 0 || y+1 >= Height {
		return false
	}
	if w.GetGeneratedBlock(x, y+1, z) != BlockStone || w.GetGeneratedBlock(x, y-1, z) != BlockStone {
		return false
	}
	cur := w.GetGeneratedBlock(x, y, z)
	if cur != BlockAir && cur != BlockStone {
		return false
	}
	stone, air := 0, 0
	for _, p := range [][2]int32{{-1, 0}, {1, 0}, {0, -1}, {0, 1}} {
		id := w.GetGeneratedBlock(x+p[0], y, z+p[1])
		if id == BlockStone {
			stone++
		}
		if id == BlockAir {
			air++
		}
	}
	if stone == 3 && air == 1 {
		w.SetGeneratedBlock(x, y, z, liquid, 0)
		return true
	}
	return false
}

func populateSprings115(w *World, rng *mtRandom, cx, cz int32) {
	for i := 0; i < 50; i++ {
		zRaw := rng.Uint32()
		outer := rng.Uint32()%120 + 8
		yRaw := rng.Uint32()
		xRaw := rng.Uint32()
		x := cx*16 + int32(xRaw&15)
		z := cz*16 + int32(zRaw&15)
		y := int32(yRaw % outer)
		placeSpringFeature115(w, x, y, z, BlockWaterFlowing)
	}
	for i := 0; i < 20; i++ {
		zRaw := rng.Uint32()
		outer := rng.Uint32()%112 + 8
		middleRaw := rng.Uint32()
		innerRaw := rng.Uint32()
		xRaw := rng.Uint32()
		middle := middleRaw%outer + 8
		x := cx*16 + int32(xRaw&15)
		z := cz*16 + int32(zRaw&15)
		y := int32(innerRaw % middle)
		placeSpringFeature115(w, x, y, z, BlockLavaFlowing)
	}
}
