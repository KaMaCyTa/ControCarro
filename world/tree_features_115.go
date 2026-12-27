//   _____            _             _____
//  / ____|          | |           / ____|
// | |     ___  _ __ | |_ _ __ ___| |     __ _ _ __ _ __ ___
// | |    / _ \| '_ \| __| '__/ _ \ |    / _` | '__| '__/ _ \
// | |___| (_) | | | | |_| | | (_) | |___| (_| | |  | | | (_) |
//  \_____\___/|_| |_|\__|_|  \___/ \_____\__,_|_|  |_|  \___/
// author: vk.com/kamacyta

package world

import "math"

type treeFeature115 uint8

const (
	treeOak115 treeFeature115 = iota
	treeFancyOak115
	treeBirch115
	treeTallBirch115
	treeSpruce115
	treePine115
	treeAcacia115
	treeSwamp115
	treeHugeMushroom115
	treeRoofed115
	treeMegaPine115
	treeMegaSpruce115
	treeGroundBush115
	treeJungle115
	treeMegaJungle115
)

func decoratorTreeCount115(rng *mtRandom, density float32) int {
	if density <= 0 {
		return 0
	}

	gate := rng.Uint32() % 10
	roll := rng.Uint32()
	if gate == 0 {

		return int(float32(float64(roll)*(1.0/4294967296.0)) * density)
	}
	if density < 1 {
		if float32(float64(roll)*(1.0/4294967296.0)) < density {
			return 1
		}
		return 0
	}

	count := int(density)
	extra := int(roll%10) - 7
	if extra > 0 {
		count += extra
	}
	return count
}

func treeDensity115(biome byte) float32 {

	if biome == 132 {
		return 1
	}
	switch baseBiome115(int(biome)) {
	case int(BiomePlains):
		return 0.05
	case int(BiomeForest), int(BiomeForestHills), int(BiomeBirchForest), int(BiomeBirchForestHills):
		return 10
	case int(BiomeRoofedForest):

		return -999
	case int(BiomeTaiga), int(BiomeTaigaHills), int(BiomeColdTaiga), int(BiomeColdTaigaHills), int(BiomeMegaTaiga), int(BiomeMegaTaigaHills):
		return 10
	case int(BiomeJungle), int(BiomeJungleHills):
		return 25
	case int(BiomeJungleEdge):
		return 2
	case int(BiomeSwampland):
		return 2
	case int(BiomeSavanna), int(BiomeSavannaPlateau):
		return 1
	case int(BiomeMesaPlateauF):

		return 5
	case int(BiomeExtremeHillsPlus):
		return 3
	case int(BiomeIcePlains), int(BiomeIceMountains):
		if biome != 140 {
			return 0.01
		}
		return 0
	default:
		return 0
	}
}

func baseBiomeTreeFeature115(rng *mtRandom) treeFeature115 {

	if rng.Uint32()%10 == 0 {
		return treeFancyOak115
	}
	return treeOak115
}

func biomeTreeFeature115(biome byte, rng *mtRandom) treeFeature115 {

	if biome == 155 || biome == 156 {
		if rng.Uint32()&0x08000000 != 0 {
			return treeTallBirch115
		}
		return treeBirch115
	}

	base := byte(baseBiome115(int(biome)))
	switch base {
	case BiomePlains:

		if rng.Uint32()%3 == 0 {
			return treeFancyOak115
		}
		return treeOak115

	case BiomeForest, BiomeForestHills:

		if rng.Uint32()%5 == 0 {
			return treeBirch115
		}
		return baseBiomeTreeFeature115(rng)

	case BiomeRoofedForest:

		if rng.Uint32()%3 == 0 {
			return treeRoofed115
		}
		if rng.Uint32()%5 == 0 {
			return treeBirch115
		}
		return baseBiomeTreeFeature115(rng)

	case BiomeBirchForest, BiomeBirchForestHills:

		return treeBirch115

	case BiomeTaiga, BiomeTaigaHills, BiomeColdTaiga, BiomeColdTaigaHills:

		if rng.Uint32()%3 == 0 {
			return treePine115
		}
		return treeSpruce115

	case BiomeMegaTaiga, BiomeMegaTaigaHills:

		if rng.Uint32()%3 == 0 {
			if biome == 160 || biome == 161 {
				return treeMegaSpruce115
			}
			if rng.Uint32()%13 != 0 {
				return treeMegaPine115
			}
			return treeMegaSpruce115
		}
		if rng.Uint32()%3 == 0 {
			return treePine115
		}
		return treeSpruce115

	case BiomeJungle, BiomeJungleHills, BiomeJungleEdge:

		if rng.Uint32()%10 == 0 {
			return treeFancyOak115
		}
		if rng.Uint32()&1 == 0 {
			return treeGroundBush115
		}
		if base == BiomeJungleEdge {
			return treeJungle115
		}
		if rng.Uint32()%10 == 0 {
			return treeMegaJungle115
		}
		return treeJungle115

	case BiomeExtremeHills, BiomeExtremeHillsEdge, BiomeExtremeHillsPlus:

		if rng.Uint32()%3 != 0 {
			return treeSpruce115
		}
		return baseBiomeTreeFeature115(rng)
	case BiomeIcePlains, BiomeIceMountains:

		return treeSpruce115
	case BiomeMesa, BiomeMesaPlateauF, BiomeMesaPlateau:

		return treeOak115
	case BiomeSwampland:
		if rng.Uint32()%20 == 0 {
			return treeHugeMushroom115
		}
		return treeSwamp115
	case BiomeSavanna, BiomeSavannaPlateau:

		if rng.Uint32()%5 == 0 {
			return treeOak115
		}
		return treeAcacia115
	default:
		return baseBiomeTreeFeature115(rng)
	}
}

func placeTreeFeature115(w *World, rng *mtRandom, kind treeFeature115, x, y, z int32) bool {
	switch kind {
	case treeOak115:
		return placeClassicTree115(w, rng, x, y, z, 0, 5+int32(rng.Intn(3)))
	case treeFancyOak115:
		return placeFancyOak115(w, rng, x, y, z)
	case treeBirch115:

		return placeClassicTree115(w, rng, x, y, z, 2, 5+int32(rng.Intn(3)))
	case treeTallBirch115:

		height := 5 + int32(rng.Intn(3))
		height += int32(rng.Intn(7))
		return placeClassicTree115(w, rng, x, y, z, 2, height)
	case treeSpruce115:
		return placeSpruceTree115(w, rng, x, y, z)
	case treePine115:
		return placePineTree115(w, rng, x, y, z)
	case treeAcacia115:
		return placeSavannaTree115(w, rng, x, y, z)
	case treeSwamp115:
		return placeSwampTree115(w, rng, x, y, z)
	case treeHugeMushroom115:
		return placeHugeMushroom115(w, rng, x, y, z, -1)
	case treeRoofed115:
		return placeRoofTree115(w, rng, x, y, z)
	case treeMegaPine115:
		return placeMegaPineTree115(w, rng, x, y, z, false)
	case treeMegaSpruce115:
		return placeMegaPineTree115(w, rng, x, y, z, true)
	case treeGroundBush115:
		return placeGroundBush115(w, rng, x, y, z)
	case treeJungle115:
		return placeJungleTree115(w, rng, x, y, z)
	case treeMegaJungle115:
		return placeMegaJungleTree115(w, rng, x, y, z)
	default:
		return false
	}
}

func placeClassicTree115(w *World, rng *mtRandom, x, y, z, meta, height int32) bool {
	return placeClassicTreeNative115(w, rng, x, y, z, height, classicTreeConfig115{
		logMeta: meta, leavesMeta: meta,
	})
}

func placeSpruceTree115(w *World, rng *mtRandom, x, y, z int32) bool {
	height := int32(6 + rng.Intn(4))
	if !canGrowTreeV2(w, x, y, z, height, 3) {
		return false
	}
	topSize := height - (1 + int32(rng.Intn(2)))
	leafRadiusLimit := int32(2 + rng.Intn(2))
	trunkHeight := height - int32(rng.Intn(3))

	w.SetGeneratedBlock(x, y-1, z, BlockDirt, 0)
	for dy := int32(0); dy < trunkHeight; dy++ {
		if treeReplaceableV2(w.GetGeneratedBlock(x, y+dy, z)) {
			w.SetGeneratedBlock(x, y+dy, z, BlockLog, 1)
		}
	}

	radius := int32(rng.Intn(2))
	maxRadius := int32(1)
	minRadius := int32(0)
	for layer := int32(0); layer <= topSize; layer++ {
		yy := y + height - layer
		for xx := x - radius; xx <= x+radius; xx++ {
			xOff := abs32(xx - x)
			for zz := z - radius; zz <= z+radius; zz++ {
				zOff := abs32(zz - z)
				if xOff == radius && zOff == radius && radius > 0 {
					continue
				}
				if treeReplaceableV2(w.GetGeneratedBlock(xx, yy, zz)) {
					w.SetGeneratedBlock(xx, yy, zz, BlockLeaves, 1)
				}
			}
		}
		if radius >= maxRadius {
			radius = minRadius
			minRadius = 1
			maxRadius++
			if maxRadius > leafRadiusLimit {
				maxRadius = leafRadiusLimit
			}
		} else {
			radius++
		}
	}
	return true
}

func placePineTree115(w *World, rng *mtRandom, x, y, z int32) bool {
	height := int32(7 + rng.Intn(5))
	bareTrunk := height - int32(rng.Intn(2)) - 3
	crownHeight := height - bareTrunk
	maxRadius := int32(1 + rng.Intn(int(crownHeight+1)))
	if !canGrowTreeV2(w, x, y, z, height, maxRadius) {
		return false
	}
	w.SetGeneratedBlock(x, y-1, z, BlockDirt, 0)

	radius := int32(0)
	for layer := int32(0); layer <= crownHeight; layer++ {
		yy := y + height - layer
		for xx := x - radius; xx <= x+radius; xx++ {
			xOff := abs32(xx - x)
			for zz := z - radius; zz <= z+radius; zz++ {
				zOff := abs32(zz - z)
				if radius > 0 && xOff == radius && zOff == radius {
					continue
				}
				if treeReplaceableV2(w.GetGeneratedBlock(xx, yy, zz)) {
					w.SetGeneratedBlock(xx, yy, zz, BlockLeaves, 1)
				}
			}
		}
		if radius >= 1 && layer == 1 {
			radius--
		} else if radius < maxRadius {
			radius++
		}
	}

	for dy := int32(0); dy < height-1; dy++ {
		if treeReplaceableV2(w.GetGeneratedBlock(x, y+dy, z)) {
			w.SetGeneratedBlock(x, y+dy, z, BlockLog, 1)
		}
	}
	return true
}

func placeSavannaTree115(w *World, rng *mtRandom, x, y, z int32) bool {
	height := int32(5 + rng.Intn(3) + rng.Intn(3))
	if y < 1 || y+height+2 >= Height {
		return false
	}
	ground := w.GetGeneratedBlock(x, y-1, z)
	if ground != BlockGrass && ground != BlockDirt {
		return false
	}

	for yy := y; yy <= y+height+1; yy++ {
		radius := int32(0)
		if yy >= y+height-1 {
			radius = 2
		}
		for dx := -radius; dx <= radius; dx++ {
			for dz := -radius; dz <= radius; dz++ {
				if !treeReplaceableV2(w.GetGeneratedBlock(x+dx, yy, z+dz)) {
					return false
				}
			}
		}
	}

	w.SetGeneratedBlock(x, y-1, z, BlockDirt, 0)

	dir := int32(rng.Uint32() & 3)
	bendStart := height - int32(rng.Uint32()&3) - 1
	bendLength := int32(3 - rng.Intn(3))

	dx4 := [4]int32{0, 1, 0, -1}
	dz4 := [4]int32{-1, 0, 1, 0}

	tx, tz := x, z
	topY := y
	left := bendLength
	for dy := int32(0); dy < height; dy++ {
		yy := y + dy
		if dy >= bendStart && left > 0 {
			tx += dx4[dir]
			tz += dz4[dir]
			left--
		}
		id := w.GetGeneratedBlock(tx, yy, tz)
		if treeReplaceableV2(id) {
			w.SetGeneratedBlock(tx, yy, tz, BlockLog2, 0)
			topY = yy
		}
	}

	placeAcaciaCrown115(w, tx, topY, tz, true)

	dir2 := int32(rng.Uint32() & 3)
	if dir2 != dir {
		branchStart := bendStart - 2 - int32(rng.Uint32()&1)
		branchLength := int32(1 + rng.Intn(3))
		bx, bz := x, z
		branchTopY := int32(0)
		for dy, moved := branchStart, int32(0); dy < height && moved < branchLength; dy++ {
			if dy < 1 {
				continue
			}
			bx += dx4[dir2]
			bz += dz4[dir2]
			yy := y + dy
			if treeReplaceableV2(w.GetGeneratedBlock(bx, yy, bz)) {
				w.SetGeneratedBlock(bx, yy, bz, BlockLog2, 0)
				branchTopY = yy
			}
			moved++
		}
		if branchTopY != 0 {
			placeAcaciaCrown115(w, bx, branchTopY, bz, false)
		}
	} else {

	}
	return true
}

func placeAcaciaLeaf115(w *World, x, y, z int32) {
	if y < 0 || y >= Height {
		return
	}
	if treeReplaceableV2(w.GetGeneratedBlock(x, y, z)) {
		w.SetGeneratedBlock(x, y, z, BlockLeaves2, 0)
	}
}

func placeAcaciaCrown115(w *World, x, y, z int32, main bool) {
	if main {
		for dx := int32(-3); dx <= 3; dx++ {
			for dz := int32(-3); dz <= 3; dz++ {
				if abs32(dx) == 3 && abs32(dz) == 3 {
					continue
				}
				placeAcaciaLeaf115(w, x+dx, y, z+dz)
			}
		}
		for dx := int32(-1); dx <= 1; dx++ {
			for dz := int32(-1); dz <= 1; dz++ {
				placeAcaciaLeaf115(w, x+dx, y+1, z+dz)
			}
		}
		placeAcaciaLeaf115(w, x+2, y+1, z)
		placeAcaciaLeaf115(w, x-2, y+1, z)
		placeAcaciaLeaf115(w, x, y+1, z+2)
		placeAcaciaLeaf115(w, x, y+1, z-2)
		return
	}

	for dx := int32(-2); dx <= 2; dx++ {
		for dz := int32(-2); dz <= 2; dz++ {
			if abs32(dx) == 2 && abs32(dz) == 2 {
				continue
			}
			placeAcaciaLeaf115(w, x+dx, y, z+dz)
		}
	}
	for dx := int32(-1); dx <= 1; dx++ {
		for dz := int32(-1); dz <= 1; dz++ {
			placeAcaciaLeaf115(w, x+dx, y+1, z+dz)
		}
	}
}

type fancyFoliageCoord115 struct {
	x, y, z int32
	branchY int32
}

func placeFancyOak115(w *World, rng *mtRandom, x, y, z int32) bool {
	height := int32(5 + rng.Intn(12))
	if y < 1 || y+height+2 >= Height {
		return false
	}
	ground := w.GetGeneratedBlock(x, y-1, z)
	if ground != BlockGrass && ground != BlockDirt {
		return false
	}

	top := fancyPos115{x, y + height - 1, z}
	if obstruction := fancyCheckLine115(w, fancyPos115{x, y, z}, top); obstruction >= 0 {
		if obstruction < 6 {
			return false
		}
		height = obstruction
	}
	if height < 1 {
		return false
	}

	w.SetGeneratedBlock(x, y-1, z, BlockDirt, 0)
	trunkHeight := int32(float32(height) * float32(0.618))
	if trunkHeight >= height {
		trunkHeight = height - 1
	}

	d := float32(height) * float32(1.0/13.0)
	nodesPerLayer := int(float32(1.382) + d*d)
	if nodesPerLayer < 1 {
		nodesPerLayer = 1
	}

	leafDistance := int32(4)
	leafStart := height - leafDistance
	trunkTopY := y + trunkHeight
	nodes := make([]fancyFoliageCoord115, 0, 1+nodesPerLayer*int(height))
	if leafStart >= 0 {
		nodes = append(nodes, fancyFoliageCoord115{x: x, y: y + leafStart, z: z, branchY: trunkTopY})
	}

	for layer := leafStart; layer >= 0; layer-- {
		shape := fancyTreeShape115(height, layer)
		if shape < 0 {
			continue
		}
		candidateY := y + layer - 1
		for i := 0; i < nodesPerLayer; i++ {
			radial := float32(shape) * (rng.Float32() + float32(0.328))
			angle := float64(rng.Float32()) * (2 * math.Pi)
			dx := int32(float32(math.Sin(angle))*radial + float32(0.5))
			dz := int32(float32(math.Cos(angle))*radial + float32(0.5))
			node := fancyPos115{x + dx, candidateY, z + dz}
			leafTop := fancyPos115{node.x, node.y + leafDistance, node.z}
			if fancyCheckLine115(w, node, leafTop) != -1 {
				continue
			}

			hdx, hdz := float64(node.x-x), float64(node.z-z)
			branchY := int32(float32(node.y) - float32(math.Sqrt(hdx*hdx+hdz*hdz))*float32(0.381))
			if branchY > trunkTopY {
				branchY = trunkTopY
			}
			branchBase := fancyPos115{x, branchY, z}
			if fancyCheckLine115(w, branchBase, node) == -1 {
				nodes = append(nodes, fancyFoliageCoord115{x: node.x, y: node.y, z: node.z, branchY: branchY})
			}
		}
	}

	for _, node := range nodes {
		fancyFoliageCluster115(w, node)
	}
	fancyLimb115(w, fancyPos115{x, y, z}, fancyPos115{x, trunkTopY, z}, 0)
	for _, node := range nodes {

		if float32(node.branchY-y) >= float32(height)*float32(0.2) {
			fancyLimb115(w, fancyPos115{x, node.branchY, z}, fancyPos115{node.x, node.y, node.z}, 0)
		}
	}
	return true
}

type fancyPos115 struct{ x, y, z int32 }

func fancyTreeShape115(height, layer int32) float32 {
	h := float32(height)
	l := float32(layer)
	if l < h*float32(0.3) {
		return -1
	}
	half := h * float32(0.5)
	dist := half - l
	if dist == 0 {
		return half * float32(0.5)
	}
	if absFloat32(dist) >= half {
		return 0
	}
	return float32(math.Sqrt(float64(half*half-dist*dist))) * float32(0.5)
}

func absFloat32(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}

func fancySteps115(a, b fancyPos115) int32 {
	dx, dy, dz := abs32(b.x-a.x), abs32(b.y-a.y), abs32(b.z-a.z)
	if dy > dx {
		dx = dy
	}
	if dz > dx {
		dx = dz
	}
	return dx
}

func fancyCheckLine115(w *World, from, to fancyPos115) int32 {
	steps := fancySteps115(from, to)
	if steps < 0 {
		return -1
	}
	if steps == 0 {
		if fancyTreeReplaceable115(w.GetGeneratedBlock(from.x, from.y, from.z)) {
			return -1
		}
		return 0
	}
	dx := float32(to.x-from.x) / float32(steps)
	dy := float32(to.y-from.y) / float32(steps)
	dz := float32(to.z-from.z) / float32(steps)
	for i := int32(0); i <= steps; i++ {
		fi := float32(i)
		p := fancyPos115{
			x: from.x + int32(dx*fi+float32(0.5)),
			y: from.y + int32(dy*fi+float32(0.5)),
			z: from.z + int32(dz*fi+float32(0.5)),
		}
		if !fancyTreeReplaceable115(w.GetGeneratedBlock(p.x, p.y, p.z)) {
			return i
		}
	}
	return -1
}

func fancyTreeReplaceable115(id int32) bool {
	switch id {
	case BlockAir, BlockLeaves, BlockLeaves2, BlockTallGrass, BlockDoublePlant, BlockSnowLayer,
		BlockDandelion, BlockRedFlower, BlockDeadBush:
		return true
	default:
		return false
	}
}

func fancyFoliageCluster115(w *World, node fancyFoliageCoord115) {
	for layer := int32(0); layer < 4; layer++ {
		radius := float32(3)
		if layer == 0 || layer == 3 {
			radius = 2
		}
		fancyCrossSection115(w, fancyPos115{node.x, node.y + layer, node.z}, radius)
	}
}

func fancyCrossSection115(w *World, center fancyPos115, radius float32) {
	bound := int32(radius + float32(0.618))
	r2 := float64(radius * radius)
	for dx := -bound; dx <= bound; dx++ {
		ax := float64(abs32(dx)) + 0.5
		for dz := -bound; dz <= bound; dz++ {
			az := float64(abs32(dz)) + 0.5
			if ax*ax+az*az > r2 {
				continue
			}
			x, y, z := center.x+dx, center.y, center.z+dz
			if fancyTreeReplaceable115(w.GetGeneratedBlock(x, y, z)) {
				w.SetGeneratedBlock(x, y, z, BlockLeaves, 0)
			}
		}
	}
}

func fancyLimb115(w *World, from, to fancyPos115, speciesMeta int32) {
	steps := fancySteps115(from, to)
	if steps < 0 {
		return
	}
	if steps == 0 {
		w.SetGeneratedBlock(from.x, from.y, from.z, BlockLog, speciesMeta)
		return
	}
	dx := float32(to.x-from.x) / float32(steps)
	dy := float32(to.y-from.y) / float32(steps)
	dz := float32(to.z-from.z) / float32(steps)
	for i := int32(0); i <= steps; i++ {
		fi := float32(i)
		px := from.x + int32(dx*fi+float32(0.5))
		py := from.y + int32(dy*fi+float32(0.5))
		pz := from.z + int32(dz*fi+float32(0.5))
		meta := speciesMeta
		ax, az := abs32(to.x-from.x), abs32(to.z-from.z)
		if ax >= 1 || az >= 1 {
			if ax >= az {
				meta |= 4
			} else {
				meta |= 8
			}
		}
		w.SetGeneratedBlock(px, py, pz, BlockLog, meta)
	}
}

func placeSwampTree115(w *World, rng *mtRandom, x, y, z int32) bool {
	height := int32(5 + rng.Intn(4))

	for y > 1 && (w.GetGeneratedBlock(x, y-1, z) == BlockWater || w.GetGeneratedBlock(x, y-1, z) == BlockWaterFlowing) {
		y--
	}
	if !canGrowTreeV2(w, x, y, z, height, 3) {
		return false
	}
	w.SetGeneratedBlock(x, y-1, z, BlockDirt, 0)
	for yy := y + height - 3; yy <= y+height; yy++ {
		yOff := yy - (y + height)
		radius := int32(2 - yOff/2)
		if radius > 3 {
			radius = 3
		}
		for dx := -radius; dx <= radius; dx++ {
			for dz := -radius; dz <= radius; dz++ {
				if abs32(dx) == radius && abs32(dz) == radius && yOff != 0 && rng.Intn(2) == 0 {
					continue
				}
				if treeReplaceableV2(w.GetGeneratedBlock(x+dx, yy, z+dz)) {
					w.SetGeneratedBlock(x+dx, yy, z+dz, BlockLeaves, 0)
				}
			}
		}
	}
	for dy := int32(0); dy < height; dy++ {
		id := w.GetGeneratedBlock(x, y+dy, z)
		if treeReplaceableV2(id) || id == BlockWater || id == BlockWaterFlowing {
			w.SetGeneratedBlock(x, y+dy, z, BlockLog, 0)
		}
	}

	for yy := y + height - 3; yy <= y+height; yy++ {
		yOff := yy - (y + height)
		radius := int32(2 - yOff/2)
		if radius > 3 {
			radius = 3
		}
		for dx := -radius; dx <= radius; dx++ {
			for dz := -radius; dz <= radius; dz++ {
				px, pz := x+dx, z+dz
				if w.GetGeneratedBlock(px, yy, pz) != BlockLeaves {
					continue
				}
				if rng.Uint32()&3 == 0 && w.GetGeneratedBlock(px-1, yy, pz) == BlockAir {
					addSwampVine115(w, px-1, yy, pz, 8)
				}
				if rng.Uint32()&3 == 0 && w.GetGeneratedBlock(px+1, yy, pz) == BlockAir {
					addSwampVine115(w, px+1, yy, pz, 2)
				}
				if rng.Uint32()&3 == 0 && w.GetGeneratedBlock(px, yy, pz-1) == BlockAir {
					addSwampVine115(w, px, yy, pz-1, 1)
				}
				if rng.Uint32()&3 == 0 && w.GetGeneratedBlock(px, yy, pz+1) == BlockAir {
					addSwampVine115(w, px, yy, pz+1, 4)
				}
			}
		}
	}
	return true
}

func addSwampVine115(w *World, x, y, z int32, meta int32) {
	if y < 0 || y >= Height || w.GetGeneratedBlock(x, y, z) != BlockAir {
		return
	}
	w.SetGeneratedBlock(x, y, z, BlockVine, meta)
	for n := 0; n < 4; n++ {
		y--
		if y < 0 || w.GetGeneratedBlock(x, y, z) != BlockAir {
			break
		}
		w.SetGeneratedBlock(x, y, z, BlockVine, meta)
	}
}
