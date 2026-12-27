//   _____            _             _____
//  / ____|          | |           / ____|
// | |     ___  _ __ | |_ _ __ ___| |     __ _ _ __ _ __ ___
// | |    / _ \| '_ \| __| '__/ _ \ |    / _` | '__| '__/ _ \
// | |___| (_) | | | | |_| | | (_) | |___| (_| | |  | | | (_) |
//  \_____\___/|_| |_|\__|_|  \___/ \_____\__,_|_|  |_|  \___/
// author: vk.com/kamacyta

package item

const CookTicks = 200

const (
	IDIronIngot  = 265
	IDGoldIngot  = 266
	IDCharcoal   = 263
	IDGlass      = 20
	IDBrick      = 336
	IDClay       = 337
	IDStoneBlock = 1
	IDSandBlock  = 12
	IDIronOre    = 15
	IDGoldOre    = 14
	IDCoalBlock  = 173
)

func SmeltResult(s Stack) Stack {
	if s.Empty() {
		return Stack{}
	}

	if r, ok := smeltTable[smeltKey{s.ID, s.Damage}]; ok {
		return r
	}

	if r, ok := smeltTable[smeltKey{s.ID, -1}]; ok {
		return r
	}

	return Stack{}
}

func FuelTicks(s Stack) int32 {
	if s.Empty() {
		return 0
	}

	return fuelTable[s.ID]
}

func IsFuel(s Stack) bool {
	return FuelTicks(s) > 0
}
