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

const blockFireID = 51

func EnvironmentalContacts(x, y, z, width, height float32) (water, fire, lava bool) {
	return EnvironmentalContactsInWorld(Default, x, y, z, width, height)
}

func EnvironmentalContactsInWorld(w *World, x, y, z, width, height float32) (water, fire, lava bool) {
	if w == nil {
		w = Default
	}
	minX := int32(math.Floor(float64(x - width*.5)))
	maxX := int32(math.Floor(float64(x + width*.5 - .001)))
	minZ := int32(math.Floor(float64(z - width*.5)))
	maxZ := int32(math.Floor(float64(z + width*.5 - .001)))
	minY := int32(math.Floor(float64(y)))
	maxY := int32(math.Floor(float64(y + height - .001)))
	for bx := minX; bx <= maxX; bx++ {
		for bz := minZ; bz <= maxZ; bz++ {
			for by := minY; by <= maxY; by++ {
				switch id := w.GetBlock(bx, by, bz); {
				case block.IsWater(id):
					water = true
				case block.IsLava(id):
					lava = true
				case id == blockFireID:
					fire = true
				}
			}
		}
	}
	return
}
