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

	"ControCarro/block"
)

func (w *World) LocalCollisionBoxes(x, y, z int32) []block.AABB {
	id := w.GetBlock(x, y, z)
	meta := w.GetMeta(x, y, z)
	if block.IsDoor(id) && meta&0x08 != 0 && y > 0 && w.GetBlock(x, y-1, z) == id {
		meta = w.GetMeta(x, y-1, z)
	}
	return block.CollisionBoxes(id, meta)
}

func (w *World) PointCollides(x, y, z float64) bool {
	bx := int32(math.Floor(x))
	by := int32(math.Floor(y))
	bz := int32(math.Floor(z))
	lx, ly, lz := x-float64(bx), y-float64(by), z-float64(bz)
	for _, box := range w.LocalCollisionBoxes(bx, by, bz) {
		if lx >= box.MinX && lx < box.MaxX && ly >= box.MinY && ly < box.MaxY && lz >= box.MinZ && lz < box.MaxZ {
			return true
		}
	}
	return false
}

func (w *World) CollisionBoxes(query block.AABB) []block.AABB {
	minX := int32(math.Floor(query.MinX))
	maxX := int32(math.Ceil(query.MaxX)) - 1
	minY := int32(math.Floor(query.MinY))
	maxY := int32(math.Ceil(query.MaxY)) - 1
	minZ := int32(math.Floor(query.MinZ))
	maxZ := int32(math.Ceil(query.MaxZ)) - 1

	if minY < 0 {
		minY = 0
	}
	if maxY >= Height {
		maxY = Height - 1
	}

	out := make([]block.AABB, 0, 8)
	for x := minX; x <= maxX; x++ {
		for y := minY; y <= maxY; y++ {
			for z := minZ; z <= maxZ; z++ {
				for _, local := range w.LocalCollisionBoxes(x, y, z) {
					box := local.Offset(float64(x), float64(y), float64(z))
					if box.Intersects(query) {
						out = append(out, box)
					}
				}
			}
		}
	}
	return out
}

func (w *World) Collides(query block.AABB) bool {
	minX := int32(math.Floor(query.MinX))
	maxX := int32(math.Ceil(query.MaxX)) - 1
	minY := int32(math.Floor(query.MinY))
	maxY := int32(math.Ceil(query.MaxY)) - 1
	minZ := int32(math.Floor(query.MinZ))
	maxZ := int32(math.Ceil(query.MaxZ)) - 1
	if minY < 0 {
		minY = 0
	}
	if maxY >= Height {
		maxY = Height - 1
	}
	for x := minX; x <= maxX; x++ {
		for y := minY; y <= maxY; y++ {
			for z := minZ; z <= maxZ; z++ {
				id := w.GetBlock(x, y, z)
				if id <= 0 || block.IsFluid(id) {
					continue
				}
				meta := w.GetMeta(x, y, z)
				if block.IsDoor(id) && meta&0x08 != 0 && y > 0 && w.GetBlock(x, y-1, z) == id {
					meta = w.GetMeta(x, y-1, z)
				}
				for _, local := range block.CollisionBoxes(id, meta) {
					if local.Offset(float64(x), float64(y), float64(z)).Intersects(query) {
						return true
					}
				}
			}
		}
	}
	return false
}

func (w *World) SuffocatesAtEye(eyeX, eyeY, eyeZ float64, entityBox block.AABB) bool {
	x := int32(math.Floor(eyeX))
	y := int32(math.Floor(eyeY))
	z := int32(math.Floor(eyeZ))
	if y < 0 || y >= Height {
		return false
	}
	id := w.GetBlock(x, y, z)
	if !block.Suffocating(id) {
		return false
	}
	for _, local := range w.LocalCollisionBoxes(x, y, z) {
		if local.Offset(float64(x), float64(y), float64(z)).Intersects(entityBox) {
			return true
		}
	}
	return false
}
