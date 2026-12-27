//   _____            _             _____
//  / ____|          | |           / ____|
// | |     ___  _ __ | |_ _ __ ___| |     __ _ _ __ _ __ ___
// | |    / _ \| '_ \| __| '__/ _ \ |    / _` | '__| '__/ _ \
// | |___| (_) | | | | |_| | | (_) | |___| (_| | |  | | | (_) |
//  \_____\___/|_| |_|\__|_|  \___/ \_____\__,_|_|  |_|  \___/
// author: vk.com/kamacyta

package item

import "math/rand"

func FarmingDrops(id, meta int32, rng *rand.Rand) ([]Stack, bool) {
	roll := func(n int) int {
		if rng != nil {
			return rng.Intn(n)
		}
		return rand.Intn(n)
	}
	switch id {
	case 60:
		return []Stack{{ID: 3, Count: 1}}, true
	case 6:
		return []Stack{{ID: 6, Damage: meta & 7, Count: 1}}, true
	case 81:
		return []Stack{{ID: 81, Count: 1}}, true
	case 83:
		return []Stack{{ID: 338, Count: 1}}, true
	case 59:
		if meta < 7 {
			return []Stack{{ID: 295, Count: 1}}, true
		}
		out := []Stack{{ID: 296, Count: 1}}
		if seeds := int32(roll(4)); seeds > 0 {
			out = append(out, Stack{ID: 295, Count: seeds})
		}
		return out, true
	case 141:
		if meta < 7 {
			return []Stack{{ID: 391, Count: 1}}, true
		}
		return []Stack{{ID: 391, Count: 1 + int32(roll(4))}}, true
	case 142:
		if meta < 7 {
			return []Stack{{ID: 392, Count: 1}}, true
		}
		out := []Stack{{ID: 392, Count: 1 + int32(roll(4))}}
		if roll(50) == 0 {
			out = append(out, Stack{ID: 394, Count: 1})
		}
		return out, true
	}
	return nil, false
}
