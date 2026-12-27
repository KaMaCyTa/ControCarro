//   _____            _             _____
//  / ____|          | |           / ____|
// | |     ___  _ __ | |_ _ __ ___| |     __ _ _ __ _ __ ___
// | |    / _ \| '_ \| __| '__/ _ \ |    / _` | '__| '__/ _ \
// | |___| (_) | | | | |_| | | (_) | |___| (_| | |  | | | (_) |
//  \_____\___/|_| |_|\__|_|  \___/ \_____\__,_|_|  |_|  \___/
// author: vk.com/kamacyta

package world

import (
	"math/rand"
	"sort"
)

type FarmTickCandidate struct{ X, Y, Z int32 }

func farmTickable(id byte) bool {
	switch id {
	case 2, 6, 9, 18, 59, 60, 78, 79, 81, 83, 110, 141, 142, 161:
		return true
	}
	return false
}

func (w *World) BiomeAt(x, z int32) byte {
	c := w.chunkFor(x>>4, z>>4)
	c.mu.Lock()
	b := c.biomes[(int(z&15)<<4)|int(x&15)]
	c.mu.Unlock()
	return b
}

func (w *World) RandomFarmTicks(centres [][2]int32, limit int, rng *rand.Rand) []FarmTickCandidate {
	if rng == nil || len(centres) == 0 || limit <= 0 {
		return nil
	}
	active := make(map[[2]int32]struct{}, 81)
	for _, centre := range centres {
		for dx := int32(-4); dx <= 4; dx++ {
			for dz := int32(-4); dz <= 4; dz++ {
				active[[2]int32{centre[0] + dx, centre[1] + dz}] = struct{}{}
			}
		}
	}
	w.mu.Lock()
	chunks := make(map[[2]int32]*Chunk, len(active))
	for key := range active {
		if c := w.chunks[key]; c != nil {
			chunks[key] = c
		}
	}
	w.mu.Unlock()
	keys := make([][2]int32, 0, len(chunks))
	for key := range chunks {
		keys = append(keys, key)
	}
	sort.Slice(keys, func(i, j int) bool {
		if keys[i][0] != keys[j][0] {
			return keys[i][0] < keys[j][0]
		}
		return keys[i][1] < keys[j][1]
	})
	if len(keys) > limit {

		offset := rng.Intn(len(keys))
		selected := make([][2]int32, 0, limit)
		for i := 0; i < limit; i++ {
			selected = append(selected, keys[(offset+i)%len(keys)])
		}
		keys = selected
	}
	out := make([]FarmTickCandidate, 0, 8)
	for _, key := range keys {
		c := chunks[key]
		c.mu.Lock()
		if c.populated {

			for sub := 0; sub < SubChunkCount; sub++ {
				for i := 0; i < 3; i++ {
					x, y, z := rng.Intn(16), sub*16+rng.Intn(16), rng.Intn(16)
					if farmTickable(c.getBlock(x, y, z)) {
						out = append(out, FarmTickCandidate{key[0]*16 + int32(x), int32(y), key[1]*16 + int32(z)})
					}
				}
			}
		}
		c.mu.Unlock()
	}
	return out
}

func (w *World) CropSkyLight(x, y, z int32) int32 {
	if y < 0 || y >= Height {
		return 0
	}
	c := w.chunkFor(x>>4, z>>4)
	c.mu.Lock()
	light := int32(15)
	for yy := int(y) + 1; yy < Height; yy++ {
		opacity := lightOpacity(c.getBlock(int(x&15), yy, int(z&15)))
		if opacity >= 15 {
			light = 0
			break
		}
		if opacity > 1 {
			light -= int32(opacity - 1)
			if light <= 0 {
				light = 0
				break
			}
		}
	}
	c.mu.Unlock()
	if light >= 9 {
		return light
	}

	for dx := int32(-5); dx <= 5; dx++ {
		for dy := int32(-5); dy <= 5; dy++ {
			for dz := int32(-5); dz <= 5; dz++ {
				dist := absF(dx) + absF(dy) + absF(dz)
				if dist > 5 {
					continue
				}
				emission := int32(lightEmission(byte(w.GetBlock(x+dx, y+dy, z+dz)))) - dist
				if emission > light {
					light = emission
				}
			}
		}
	}
	return light
}
func absF(n int32) int32 {
	if n < 0 {
		return -n
	}
	return n
}
