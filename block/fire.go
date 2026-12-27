//   _____            _             _____
//  / ____|          | |           / ____|
// | |     ___  _ __ | |_ _ __ ___| |     __ _ _ __ _ __ ___
// | |    / _ \| '_ \| __| '__/ _ \ |    / _` | '__| '__/ _ \
// | |___| (_) | | | | |_| | | (_) | |___| (_| | |  | | | (_) |
//  \_____\___/|_| |_|\__|_|  \___/ \_____\__,_|_|  |_|  \___/
// author: vk.com/kamacyta

package block

func FireOdds(id int32) (catch, burn int) {
	switch id {
	case 5, 17, 162, 53, 134, 135, 136, 163, 164,
		85, 107, 183, 184, 185, 186, 187, 64, 96, 143, 193, 194, 195, 196, 197,
		126, 125:
		return 5, 20
	case 18, 161:
		return 30, 60
	case 35, 171:
		return 30, 60
	case 47:
		return 30, 20
	case 31, 32, 106, 175:
		return 60, 100
	case 6, 37, 38, 39, 40, 59, 83, 104, 105, 141, 142:
		return 60, 100
	case 30:
		return 30, 60
	case 86, 91, 103:
		return 5, 20
	case 170:
		return 60, 20
	case 173:
		return 5, 5
	case 54, 146, 58, 25, 84:
		return 0, 0
	case 63, 68:
		return 5, 20
	}
	return 0, 0
}

func FireIsGroundCover(id int32) bool {
	switch id {
	case 6, 31, 32, 37, 38, 39, 40, 59, 83, 104, 105, 106, 141, 142, 175:
		return true
	}
	return false
}
