//   _____            _             _____
//  / ____|          | |           / ____|
// | |     ___  _ __ | |_ _ __ ___| |     __ _ _ __ _ __ ___
// | |    / _ \| '_ \| __| '__/ _ \ |    / _` | '__| '__/ _ \
// | |___| (_) | | | | |_| | | (_) | |___| (_| | |  | | | (_) |
//  \_____\___/|_| |_|\__|_|  \___/ \_____\__,_|_|  |_|  \___/
// author: vk.com/kamacyta

package combat

func AttackDamage(id int32) float32 {
	switch id {
	case 268, 283:
		return 5
	case 272:
		return 6
	case 267:
		return 7
	case 276:
		return 8
	case 271, 286:
		return 4
	case 275:
		return 5
	case 258:
		return 6
	case 279:
		return 7
	case 270, 285:
		return 3
	case 274:
		return 4
	case 257:
		return 5
	case 278:
		return 6
	case 269, 284:
		return 2
	case 273:
		return 3
	case 256:
		return 4
	case 277:
		return 5
	}
	return 1
}
