//   _____            _             _____
//  / ____|          | |           / ____|
// | |     ___  _ __ | |_ _ __ ___| |     __ _ _ __ _ __ ___
// | |    / _ \| '_ \| __| '__/ _ \ |    / _` | '__| '__/ _ \
// | |___| (_) | | | | |_| | | (_) | |___| (_| | |  | | | (_) |
//  \_____\___/|_| |_|\__|_|  \___/ \_____\__,_|_|  |_|  \___/
// author: vk.com/kamacyta

package world

func decoratorOriginFlower115(w *World, rng *mtRandom, cx, cz int32) (int32, int32, int32) {
	x := cx*16 + int32(rng.Uint32()&15)
	z := cz*16 + int32(rng.Uint32()&15)
	h := aboveTopSolidGeneratedY115(w, x, z)
	bound := h + 32
	y := int32(0)
	if bound > 0 {
		y = int32(rng.Uint32() % uint32(bound))
	}
	return x, y, z
}

func decoratorOriginHeight2x115(w *World, rng *mtRandom, cx, cz int32) (int32, int32, int32) {
	x := cx*16 + int32(rng.Uint32()&15)
	z := cz*16 + int32(rng.Uint32()&15)
	h := aboveTopSolidGeneratedY115(w, x, z)
	y := int32(0)
	if h > 0 {
		y = int32(rng.Uint32() % uint32(h*2))
	}
	return x, y, z
}

func flowerCanSurvive115(w *World, x, y, z int32) bool {
	if y < 1 || y >= Height || w.GetGeneratedBlock(x, y, z) != BlockAir {
		return false
	}
	below := w.GetGeneratedBlock(x, y-1, z)
	return below == BlockGrass || below == BlockDirt
}

func placeFlowerFeature115(w *World, rng *mtRandom, ox, oy, oz, id, meta int32) bool {
	placed := false
	for i := 0; i < 64; i++ {
		za, zb := rng.Uint32(), rng.Uint32()
		ya, yb := rng.Uint32(), rng.Uint32()
		xa, xb := rng.Uint32(), rng.Uint32()
		x := ox + int32(xa&7) - int32(xb&7)
		y := oy + int32(ya&3) - int32(yb&3)
		z := oz + int32(za&7) - int32(zb&7)
		if flowerCanSurvive115(w, x, y, z) {
			w.SetGeneratedBlock(x, y, z, id, meta)
			placed = true
		}
	}
	return placed
}

func descendPlantOrigin115(w *World, x, y, z int32) int32 {
	if y >= Height {
		y = Height - 1
	}
	for y > 0 {
		id := w.GetGeneratedBlock(x, y, z)
		if id != BlockAir && id != BlockLeaves && id != BlockLeaves2 {
			break
		}
		y--
	}
	return y + 1
}

func grassCanSurvive115(w *World, x, y, z int32) bool {
	if y < 1 || y >= Height || w.GetGeneratedBlock(x, y, z) != BlockAir {
		return false
	}
	below := w.GetGeneratedBlock(x, y-1, z)
	return below == BlockGrass || below == BlockDirt
}

func placeTallGrassFeature115(w *World, rng *mtRandom, ox, oy, oz int32, meta int32) bool {
	oy = descendPlantOrigin115(w, ox, oy, oz)
	placed := false
	for i := 0; i < 90; i++ {
		za, zb := rng.Uint32(), rng.Uint32()
		ya, yb := rng.Uint32(), rng.Uint32()
		xa, xb := rng.Uint32(), rng.Uint32()
		x := ox + int32(xa%8) - int32(xb%8)
		y := oy + int32(ya&3) - int32(yb&3)
		z := oz + int32(za%8) - int32(zb%8)
		if grassCanSurvive115(w, x, y, z) {
			w.SetGeneratedBlock(x, y, z, BlockTallGrass, meta)
			placed = true
		}
	}
	return placed
}

func deadBushCanSurvive115(w *World, x, y, z int32) bool {
	if y < 1 || y >= Height || w.GetGeneratedBlock(x, y, z) != BlockAir {
		return false
	}
	support := w.GetGeneratedBlock(x, y-1, z)
	return support == BlockSand || support == BlockDirt || support == BlockGrass
}

func placeDeadBushFeature115(w *World, rng *mtRandom, ox, oy, oz int32) bool {
	oy = descendPlantOrigin115(w, ox, oy, oz)
	placed := false
	for i := 0; i < 4; i++ {
		za, zb := rng.Uint32(), rng.Uint32()
		ya, yb := rng.Uint32(), rng.Uint32()
		xa, xb := rng.Uint32(), rng.Uint32()
		x := ox + int32(xa&7) - int32(xb&7)
		y := oy + int32(ya&3) - int32(yb&3)
		z := oz + int32(za&7) - int32(zb&7)
		if deadBushCanSurvive115(w, x, y, z) {
			w.SetGeneratedBlock(x, y, z, BlockDeadBush, 0)
			placed = true
		}
	}
	return placed
}

func placeWaterlilyFeature115(w *World, rng *mtRandom, ox, oy, oz int32) bool {
	placed := false
	for i := 0; i < 10; i++ {
		za, zb := rng.Uint32(), rng.Uint32()
		ya, yb := rng.Uint32(), rng.Uint32()
		xa, xb := rng.Uint32(), rng.Uint32()
		x := ox + int32(xa&7) - int32(xb&7)
		y := oy + int32(ya&3) - int32(yb&3)
		z := oz + int32(za&7) - int32(zb&7)
		if y < 1 || y >= Height || w.GetGeneratedBlock(x, y, z) != BlockAir {
			continue
		}
		below := w.GetGeneratedBlock(x, y-1, z)
		if below == BlockWater || below == BlockWaterFlowing {
			w.SetGeneratedBlock(x, y, z, BlockWaterLily, 0)
			placed = true
		}
	}
	return placed
}

func mushroomCanSurvive115(w *World, x, y, z int32) bool {
	if y < 1 || y >= Height || w.GetGeneratedBlock(x, y, z) != BlockAir {
		return false
	}
	support := w.GetGeneratedBlock(x, y-1, z)
	return support == BlockGrass || support == BlockDirt || support == BlockMycelium
}

func placeMushroomFeature115(w *World, rng *mtRandom, ox, oy, oz, id int32) bool {
	placed := false
	for i := 0; i < 64; i++ {
		za, zb := rng.Uint32(), rng.Uint32()
		ya, yb := rng.Uint32(), rng.Uint32()
		xa, xb := rng.Uint32(), rng.Uint32()
		x := ox + int32(xa&7) - int32(xb&7)
		y := oy + int32(ya&3) - int32(yb&3)
		z := oz + int32(za&7) - int32(zb&7)
		if mushroomCanSurvive115(w, x, y, z) {
			w.SetGeneratedBlock(x, y, z, id, 0)
			placed = true
		}
	}
	return placed
}

func waterAdjacentBelow115(w *World, x, y, z int32) bool {
	by := y - 1
	if by < 0 {
		return false
	}
	return w.GetGeneratedBlock(x-1, by, z) == BlockWater || w.GetGeneratedBlock(x-1, by, z) == BlockWaterFlowing ||
		w.GetGeneratedBlock(x+1, by, z) == BlockWater || w.GetGeneratedBlock(x+1, by, z) == BlockWaterFlowing ||
		w.GetGeneratedBlock(x, by, z-1) == BlockWater || w.GetGeneratedBlock(x, by, z-1) == BlockWaterFlowing ||
		w.GetGeneratedBlock(x, by, z+1) == BlockWater || w.GetGeneratedBlock(x, by, z+1) == BlockWaterFlowing
}

func placeReedsFeature115(w *World, rng *mtRandom, ox, oy, oz int32) bool {
	placed := false
	for i := 0; i < 20; i++ {
		xa, xb := rng.Uint32(), rng.Uint32()
		za, zb := rng.Uint32(), rng.Uint32()
		x := ox + int32(xa&7) - int32(xb&7)
		z := oz + int32(za&7) - int32(zb&7)
		y := oy
		if y < 1 || y >= Height || w.GetGeneratedBlock(x, y, z) != BlockAir || !waterAdjacentBelow115(w, x, y, z) {
			continue
		}

		support := w.GetGeneratedBlock(x, y-1, z)
		if support != BlockGrass && support != BlockDirt && support != BlockSand && support != BlockSugarCane {
			continue
		}
		inner := 1 + int(rng.Uint32()%3)
		height := 2 + rng.Intn(inner)
		for dy := 0; dy < height; dy++ {
			py := y + int32(dy)
			if py >= Height || w.GetGeneratedBlock(x, py, z) != BlockAir {
				break
			}
			below := w.GetGeneratedBlock(x, py-1, z)
			if dy > 0 && below != BlockSugarCane {
				break
			}
			w.SetGeneratedBlock(x, py, z, BlockSugarCane, 0)
			placed = true
		}
	}
	return placed
}

func placePumpkinFeature115(w *World, rng *mtRandom, ox, oy, oz int32) bool {
	placed := false
	for i := 0; i < 64; i++ {
		xa, xb := rng.Uint32(), rng.Uint32()
		za, zb := rng.Uint32(), rng.Uint32()
		ya, yb := rng.Uint32(), rng.Uint32()
		x := ox + int32(xa&7) - int32(xb&7)
		y := oy + int32(ya&3) - int32(yb&3)
		z := oz + int32(za&7) - int32(zb&7)
		if y < 1 || y >= Height || w.GetGeneratedBlock(x, y, z) != BlockAir {
			continue
		}

		if w.GetGeneratedBlock(x, y-1, z) != BlockGrass {
			continue
		}
		w.SetGeneratedBlock(x, y, z, BlockPumpkin, int32(rng.Uint32()&3))
		placed = true
	}
	return placed
}

func populateDecoratorMushroom115(w *World, rng *mtRandom, cx, cz int32, id int32) {
	x, y, z := decoratorOriginHeight2x115(w, rng, cx, cz)
	placeMushroomFeature115(w, rng, x, y, z, id)
}

func populateBiomeVegetation115(w *World, rng *mtRandom, cx, cz int32, biome byte, p biomeDecoratorProfile115) {

	for i := 0; i < p.hugeMushrooms; i++ {
		x := cx*16 + int32(rng.Uint32()&15)
		z := cz*16 + int32(rng.Uint32()&15)
		y := aboveTopSolidGeneratedY115(w, x, z)
		placeHugeMushroom115(w, rng, x, y, z, -1)
	}

	for i := 0; i < p.flowers; i++ {
		x, y, z := decoratorOriginFlower115(w, rng, cx, cz)
		id, meta := biomeFlowerState115(biome, rng, x, z, p.flowerForest)
		placeFlowerFeature115(w, rng, x, y, z, id, meta)
	}

	for i := 0; i < p.grass; i++ {
		x, y, z := decoratorOriginHeight2x115(w, rng, cx, cz)
		meta := int32(1)
		if p.taigaGrass {
			if rng.Uint32()%5 == 0 {
				meta = 2
			}
		} else if p.jungleGrass {

			if rng.Uint32()&3 == 0 {
				meta = 2
			}
		}
		placeTallGrassFeature115(w, rng, x, y, z, meta)
	}

	for i := 0; i < p.deadBush; i++ {
		x, y, z := decoratorOriginHeight2x115(w, rng, cx, cz)
		placeDeadBushFeature115(w, rng, x, y, z)
	}

	for i := 0; i < p.waterlily; i++ {
		x, y, z := decoratorOriginHeight2x115(w, rng, cx, cz)
		placeWaterlilyFeature115(w, rng, x, y, z)
	}

	for i := 0; i < p.mushrooms; i++ {
		if rng.Uint32()&3 == 0 {
			populateDecoratorMushroom115(w, rng, cx, cz, BlockBrownMushroom)
		}
		if rng.Uint32()&7 == 0 {
			populateDecoratorMushroom115(w, rng, cx, cz, BlockRedMushroom)
		}
	}
	if rng.Uint32()&3 == 0 {
		populateDecoratorMushroom115(w, rng, cx, cz, BlockBrownMushroom)
	}
	if rng.Uint32()&7 == 0 {
		populateDecoratorMushroom115(w, rng, cx, cz, BlockRedMushroom)
	}

	for i := 0; i < p.reeds; i++ {
		x, y, z := decoratorOriginHeight2x115(w, rng, cx, cz)
		placeReedsFeature115(w, rng, x, y, z)
	}
	for i := 0; i < 10; i++ {
		x, y, z := decoratorOriginHeight2x115(w, rng, cx, cz)
		placeReedsFeature115(w, rng, x, y, z)
	}

	if rng.Uint32()&31 == 0 {

		zRaw := rng.Uint32()
		xRaw := rng.Uint32()
		x := cx*16 + int32(xRaw&15)
		z := cz*16 + int32(zRaw&15)
		h := aboveTopSolidGeneratedY115(w, x, z)
		y := int32(0)
		if h > 0 {
			y = int32(rng.Uint32() % uint32(h))
		}
		placePumpkinFeature115(w, rng, x, y, z)
	}

	for i := 0; i < p.cacti; i++ {
		x, y, z := decoratorOriginHeight2x115(w, rng, cx, cz)
		placeCactusFeature115(w, rng, x, y, z)
	}
}
