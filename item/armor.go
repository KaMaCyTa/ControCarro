//   _____            _             _____
//  / ____|          | |           / ____|
// | |     ___  _ __ | |_ _ __ ___| |     __ _ _ __ _ __ ___
// | |    / _ \| '_ \| __| '__/ _ \ |    / _` | '__| '__/ _ \
// | |___| (_) | | | | |_| | | (_) | |___| (_| | |  | | | (_) |
//  \_____\___/|_| |_|\__|_|  \___/ \_____\__,_|_|  |_|  \___/
// author: vk.com/kamacyta

package item

type ArmorInfo struct{ Slot, Points, Durability int32 }

var armorInfo = map[int32]ArmorInfo{
	86:  {0, 0, 0},
	298: {0, 1, 56}, 299: {1, 3, 81}, 300: {2, 2, 76}, 301: {3, 1, 66},
	302: {0, 1, 166}, 303: {1, 5, 241}, 304: {2, 4, 226}, 305: {3, 1, 196},
	306: {0, 2, 166}, 307: {1, 6, 241}, 308: {2, 5, 226}, 309: {3, 2, 196},
	310: {0, 3, 364}, 311: {1, 8, 529}, 312: {2, 6, 496}, 313: {3, 3, 430},
	314: {0, 1, 78}, 315: {1, 5, 113}, 316: {2, 3, 106}, 317: {3, 1, 92},
	397: {0, 0, 0},
	444: {1, 0, 432},
}

func ArmorInfoOf(id int32) (ArmorInfo, bool) { v, ok := armorInfo[id]; return v, ok }
func IsArmor(id int32) bool                  { _, ok := armorInfo[id]; return ok }
func ArmorPoints(id int32) int32             { v, _ := armorInfo[id]; return v.Points }
func ArmorDurability(id int32) int32         { v, _ := armorInfo[id]; return v.Durability }
