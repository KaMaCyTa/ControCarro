//   _____            _             _____
//  / ____|          | |           / ____|
// | |     ___  _ __ | |_ _ __ ___| |     __ _ _ __ _ __ ___
// | |    / _ \| '_ \| __| '__/ _ \ |    / _` | '__| '__/ _ \
// | |___| (_) | | | | |_| | | (_) | |___| (_| | |  | | | (_) |
//  \_____\___/|_| |_|\__|_|  \___/ \_____\__,_|_|  |_|  \___/
// author: vk.com/kamacyta

package server

import (
	"math/rand"

	"ControCarro/block"
	"ControCarro/item"
	"ControCarro/world"
)

func (l *Engine) tickNatureAt(x, y, z int32, rng *rand.Rand) {
	if y <= 0 || y >= world.Height-1 {
		return
	}
	id := world.Default.GetBlock(x, y, z)
	switch id {
	case world.BlockLeaves, world.BlockLeaves2:
		l.tickLeafDecay(x, y, z, id, rng)
	case world.BlockGrass, world.BlockMycelium:
		l.tickSoilSpread(x, y, z, id, rng)
	case world.BlockIce, world.BlockSnowLayer:
		l.tickIceSnowMelt(x, y, z, id)
	case world.BlockWater:
		l.tickWaterFreeze(x, y, z, rng)
	}
}

func isWoodLog(id int32) bool {
	return id == world.BlockLog || id == world.BlockLog2
}

func isLeafBlock(id int32) bool {
	return id == world.BlockLeaves || id == world.BlockLeaves2
}

func leafHasNearbyLog(x, y, z int32) bool {
	type node struct {
		x, y, z int32
		dist    int
	}
	visited := make(map[[3]int32]bool, 64)
	queue := []node{{x, y, z, 0}}
	visited[[3]int32{x, y, z}] = true
	dirs := [6][3]int32{{1, 0, 0}, {-1, 0, 0}, {0, 1, 0}, {0, -1, 0}, {0, 0, 1}, {0, 0, -1}}

	for head := 0; head < len(queue); head++ {
		cur := queue[head]
		if cur.dist >= 4 {
			continue
		}
		for _, d := range dirs {
			nx, ny, nz := cur.x+d[0], cur.y+d[1], cur.z+d[2]
			key := [3]int32{nx, ny, nz}
			if visited[key] || ny <= 0 || ny >= world.Height {
				continue
			}
			visited[key] = true
			nid := world.Default.GetBlock(nx, ny, nz)
			if isWoodLog(nid) {
				return true
			}
			if isLeafBlock(nid) {
				queue = append(queue, node{nx, ny, nz, cur.dist + 1})
			}
		}
	}
	return false
}

func (l *Engine) tickLeafDecay(x, y, z, id int32, rng *rand.Rand) {
	meta := world.Default.GetMeta(x, y, z)

	if meta&0x04 != 0 {
		return
	}
	if leafHasNearbyLog(x, y, z) {
		return
	}
	l.applyBlock(nil, x, y, z, world.BlockAir, 0)
	if !l.gameRuleBool("doTileDrops") {
		return
	}
	species := meta & 3
	if id == world.BlockLeaves2 {
		species = (meta & 1) + 4
	}

	saplingChance := 20
	if species == 3 {
		saplingChance = 40
	}
	if rng.Intn(saplingChance) == 0 {
		l.spawnDroppedItem(item.Stack{ID: 6, Damage: species, Count: 1}, float32(x)+0.5, float32(y)+0.3, float32(z)+0.5, 0, 0.08, 0, 0)
	}
	if (species == 0 || species == 5) && rng.Intn(200) == 0 {
		l.spawnDroppedItem(item.Stack{ID: 260, Count: 1}, float32(x)+0.5, float32(y)+0.3, float32(z)+0.5, 0, 0.08, 0, 0)
	}
}

func soilCoveredOpaque(x, y, z int32) bool {
	above := world.Default.GetBlock(x, y+1, z)
	if above == 0 || block.IsFluid(above) || block.Replaceable(above) {
		return false
	}
	return block.SolidSupport(above) && above != 18 && above != 161 && above != 20 && above != 102
}

func (l *Engine) tickSoilSpread(x, y, z, id int32, rng *rand.Rand) {
	if soilCoveredOpaque(x, y, z) {
		l.applyBlock(nil, x, y, z, world.BlockDirt, 0)
		return
	}
	if world.Default.CropSkyLight(x, y+1, z) < 9 {
		return
	}
	for i := 0; i < 4; i++ {
		tx := x + int32(rng.Intn(3)-1)
		ty := y + int32(rng.Intn(5)-3)
		tz := z + int32(rng.Intn(3)-1)
		if ty <= 0 || ty >= world.Height-1 {
			continue
		}
		if world.Default.GetBlock(tx, ty, tz) != world.BlockDirt || world.Default.GetMeta(tx, ty, tz) != 0 {
			continue
		}
		if soilCoveredOpaque(tx, ty, tz) {
			continue
		}
		if world.Default.CropSkyLight(tx, ty+1, tz) >= 4 {
			l.applyBlock(nil, tx, ty, tz, id, 0)
			break
		}
	}
}

func nearbyHeatLight(x, y, z int32) int32 {
	best := int32(0)
	for dx := int32(-3); dx <= 3; dx++ {
		for dy := int32(-2); dy <= 2; dy++ {
			for dz := int32(-3); dz <= 3; dz++ {
				dist := abs32(dx) + abs32(dy) + abs32(dz)
				if dist > 4 {
					continue
				}
				id := world.Default.GetBlock(x+dx, y+dy, z+dz)
				var em int32
				switch id {
				case 50:
					em = 14
				case 10, 11, 51, 89, 91, 124, 169:
					em = 15
				case 62:
					em = 13
				}
				if em-dist > best {
					best = em - dist
				}
			}
		}
	}
	return best
}

func (l *Engine) tickIceSnowMelt(x, y, z, id int32) {
	if nearbyHeatLight(x, y, z) < 12 {
		return
	}
	if id == world.BlockIce {
		l.applyBlock(nil, x, y, z, world.BlockWater, 0)
	} else {
		l.applyBlock(nil, x, y, z, world.BlockAir, 0)
	}
}

func isColdBiome(biome byte) bool {
	switch biome {
	case world.BiomeIcePlains, world.BiomeIceMountains, world.BiomeColdTaiga,
		world.BiomeColdTaigaHills, world.BiomeFrozenRiver, world.BiomeFrozenOcean,
		world.BiomeColdBeach, 140:
		return true
	}
	return false
}

func (l *Engine) tickWaterFreeze(x, y, z int32, rng *rand.Rand) {
	if rng.Intn(4) != 0 {
		return
	}
	if world.Default.GetMeta(x, y, z) != 0 {
		return
	}
	if !isColdBiome(world.Default.BiomeAt(x, z)) {
		return
	}
	if world.Default.HighestBlock(x, z) > y {
		return
	}
	if nearbyHeatLight(x, y, z) >= 10 {
		return
	}

	touchesEdge := false
	for _, d := range [4][2]int32{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
		nid := world.Default.GetBlock(x+d[0], y, z+d[1])
		if nid != world.BlockWater && nid != world.BlockWaterFlowing {
			touchesEdge = true
			break
		}
	}
	if touchesEdge {
		l.applyBlock(nil, x, y, z, world.BlockIce, 0)
	}
}
