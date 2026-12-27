//   _____            _             _____
//  / ____|          | |           / ____|
// | |     ___  _ __ | |_ _ __ ___| |     __ _ _ __ _ __ ___
// | |    / _ \| '_ \| __| '__/ _ \ |    / _` | '__| '__/ _ \
// | |___| (_) | | | | |_| | | (_) | |___| (_| | |  | | | (_) |
//  \_____\___/|_| |_|\__|_|  \___/ \_____\__,_|_|  |_|  \___/
// author: vk.com/kamacyta

package block

func Activate(id, meta, playerDirection int32) (newMeta int32, changed bool, autoReleaseTicks int64) {
	switch {
	case IsWoodenDoor(id):
		if meta&0x08 != 0 {
			return meta, false, 0
		}
		return meta ^ 0x04, true, 0

	case id == WoodenTrapdoor:
		return meta ^ 0x08, true, 0

	case IsFenceGate(id):
		m := (meta ^ 0x04) &^ 0x02
		m |= (playerDirection - 1) & 0x02
		return m, true, 0

	case id == Lever:
		return meta ^ 0x08, true, 0

	case id == WoodenButton:
		if meta&0x08 != 0 {
			return meta, false, 0
		}
		return meta ^ 0x08, true, 30

	case id == StoneButton:
		if meta&0x08 != 0 {
			return meta, false, 0
		}
		return meta ^ 0x08, true, 40
	}

	return meta, false, 0
}

func IsPoweredMeta(id, meta int32) bool {
	if IsButton(id) || id == Lever {
		return meta&0x08 != 0
	}
	if IsPressurePlate(id) {
		return meta != 0
	}
	return false
}
