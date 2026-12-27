//   _____            _             _____
//  / ____|          | |           / ____|
// | |     ___  _ __ | |_ _ __ ___| |     __ _ _ __ _ __ ___
// | |    / _ \| '_ \| __| '__/ _ \ |    / _` | '__| '__/ _ \
// | |___| (_) | | | | |_| | | (_) | |___| (_| | |  | | | (_) |
//  \_____\___/|_| |_|\__|_|  \___/ \_____\__,_|_|  |_|  \___/
// author: vk.com/kamacyta

package server

import (
	"math"

	"ControCarro/mobs"
	"ControCarro/mobs/pathfinding"
)

type mobNode = pathfinding.Node

func standableMobNode(m mobs.Mob, n mobNode) bool {
	x, z := float32(n.X)+.5, float32(n.Z)+.5
	if mobHazardAt(x, float32(n.Y), z) {
		return false
	}
	return mobWorldClear(m, x, float32(n.Y), z) && mobSafeFooting(m, x, float32(n.Y), z)
}

func mobWalkableNeighbor(m mobs.Mob, from mobNode, dx, dz int32) (mobNode, bool) {
	for _, dy := range [...]int32{0, 1, -1, -2} {
		n := mobNode{X: from.X + dx, Y: from.Y + dy, Z: from.Z + dz}
		if !standableMobNode(m, n) {
			continue
		}

		if dx != 0 && dz != 0 {
			if !standableMobNode(m, mobNode{X: from.X + dx, Y: from.Y, Z: from.Z}) ||
				!standableMobNode(m, mobNode{X: from.X, Y: from.Y, Z: from.Z + dz}) {
				continue
			}
		}
		return n, true
	}
	return mobNode{}, false
}

func mobFindRoute(m mobs.Mob, goalX, goalZ float32) []mobNode {
	origin := mobNode{X: int32(math.Floor(float64(m.X))), Y: int32(math.Round(float64(m.Y))), Z: int32(math.Floor(float64(m.Z)))}
	gx, gz := int32(math.Floor(float64(goalX))), int32(math.Floor(float64(goalZ)))
	return pathfinding.Find(origin, gx, gz, 192, func(from mobNode, dx, dz int32) (mobNode, bool) {
		return mobWalkableNeighbor(m, from, dx, dz)
	})
}

func mobCanSmoothRoute(m mobs.Mob, n mobNode) bool {
	targetX, targetZ := float32(n.X)+.5, float32(n.Z)+.5
	dx, dz := targetX-m.X, targetZ-m.Z
	d := float32(math.Hypot(float64(dx), float64(dz)))
	if d < .001 || d > 4.5 {
		return false
	}
	probe := m
	count := int(math.Ceil(float64(d / .14)))
	for i := 1; i <= count; i++ {
		x, z := m.X+dx*float32(i)/float32(count), m.Z+dz*float32(i)/float32(count)
		if !tryMobStep(&probe, x, z) {
			return false
		}
		settleMobVertical(&probe)
	}
	return float32(math.Abs(float64(probe.Y-float32(n.Y)))) < .35
}

func nextMobWaypoint3(m mobs.Mob, goalX, goalZ float32) (float32, float32, float32, bool) {
	path := mobFindRoute(m, goalX, goalZ)
	if len(path) == 0 {
		return 0, 0, 0, false
	}

	best := path[0]
	for i := 1; i < len(path) && i < 5; i++ {
		if !mobCanSmoothRoute(m, path[i]) {
			break
		}
		best = path[i]
	}
	return float32(best.X) + .5, float32(best.Y), float32(best.Z) + .5, true
}

func nextMobWaypoint(m mobs.Mob, goalX, goalZ float32) (float32, float32, bool) {
	x, _, z, ok := nextMobWaypoint3(m, goalX, goalZ)
	return x, z, ok
}

func mobLandingBelow(m mobs.Mob, x, y, z float32) (float32, bool) {
	for _, drop := range []float32{.5, 1, 1.5, 2} {
		landingY := y - drop
		if mobWorldClear(m, x, landingY, z) && mobSafeFooting(m, x, landingY, z) {
			return landingY, true
		}
	}
	return 0, false
}

func absMob(x int32) int32 {
	if x < 0 {
		return -x
	}
	return x
}
