//   _____            _             _____
//  / ____|          | |           / ____|
// | |     ___  _ __ | |_ _ __ ___| |     __ _ _ __ _ __ ___
// | |    / _ \| '_ \| __| '__/ _ \ |    / _` | '__| '__/ _ \
// | |___| (_) | | | | |_| | | (_) | |___| (_| | |  | | | (_) |
//  \_____\___/|_| |_|\__|_|  \___/ \_____\__,_|_|  |_|  \___/
// author: vk.com/kamacyta

package item

type FoodValue struct {
	Restore    float32
	Saturation float32
}

type foodKey struct {
	id     int32
	damage int32
}

const anyDamage int32 = -1

var foodTable = map[foodKey]FoodValue{
	{260, anyDamage}: {4, 2.4},
	{282, anyDamage}: {6, 7.2},
	{297, anyDamage}: {5, 6.0},
	{319, anyDamage}: {3, 0.6},
	{320, anyDamage}: {8, 12.8},
	{322, anyDamage}: {4, 9.6},
	{357, anyDamage}: {2, 0.4},
	{360, anyDamage}: {2, 1.2},
	{363, anyDamage}: {3, 1.8},
	{364, anyDamage}: {8, 12.8},
	{365, anyDamage}: {2, 1.2},
	{366, anyDamage}: {6, 7.2},
	{367, anyDamage}: {4, 0.8},
	{375, anyDamage}: {2, 3.2},
	{391, anyDamage}: {3, 4.8},
	{392, anyDamage}: {1, 0.6},
	{393, anyDamage}: {5, 7.2},
	{394, anyDamage}: {2, 1.2},
	{396, anyDamage}: {6, 14.4},
	{400, anyDamage}: {8, 4.8},
	{411, anyDamage}: {3, 1.8},
	{412, anyDamage}: {5, 6.0},
	{413, anyDamage}: {10, 12.0},
	{423, anyDamage}: {2, 1.2},
	{424, anyDamage}: {6, 9.6},
	{432, anyDamage}: {4, 2.4},
	{457, anyDamage}: {1, 1.2},
	{459, anyDamage}: {6, 7.2},
	{460, anyDamage}: {2, 0.4},
	{461, anyDamage}: {1, 0.2},
	{462, anyDamage}: {1, 0.2},
	{463, anyDamage}: {6, 9.6},
	{466, anyDamage}: {4, 9.6},

	{349, 0}: {2, 0.4},
	{349, 1}: {2, 0.4},
	{349, 2}: {1, 0.2},
	{349, 3}: {1, 0.2},
	{350, 0}: {5, 6.0},
	{350, 1}: {6, 9.6},
}

func FoodValueOf(id, damage int32) (FoodValue, bool) {
	if v, ok := foodTable[foodKey{id, damage}]; ok {
		return v, true
	}
	v, ok := foodTable[foodKey{id, anyDamage}]
	return v, ok
}

func IsFood(id, damage int32) bool {
	_, ok := FoodValueOf(id, damage)
	return ok
}
