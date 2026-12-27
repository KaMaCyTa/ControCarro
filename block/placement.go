//   _____            _             _____
//  / ____|          | |           / ____|
// | |     ___  _ __ | |_ _ __ ___| |     __ _ _ __ _ __ ___
// | |    / _ \| '_ \| __| '__/ _ \ |    / _` | '__| '__/ _ \
// | |___| (_) | | | | |_| | | (_) | |___| (_| | |  | | | (_) |
//  \_____\___/|_| |_|\__|_|  \___/ \_____\__,_|_|  |_|  \___/
// author: vk.com/kamacyta

package block

import "math"

func DirectionFromYaw(yaw float32) int32 {
	rotation := math.Mod(float64(yaw)-90, 360)
	if rotation < 0 {
		rotation += 360
	}

	switch {
	case rotation < 45 || rotation >= 315:
		return 2
	case rotation < 135:
		return 3
	case rotation < 225:
		return 0
	default:
		return 1
	}
}

func HorizontalFacing(yaw float32) int32 {
	faces := [4]int32{4, 2, 5, 3}
	return faces[DirectionFromYaw(yaw)]
}

func DispenserFacing(yaw, pitch float32) int32 {

	p := float32(math.Mod(float64(pitch)+180, 360))
	if p < 0 {
		p += 360
	}
	pitch = p - 180
	if pitch < -45 {
		return 0
	}
	if pitch > 45 {
		return 1
	}
	return HorizontalFacing(yaw)
}

func isStair(id int32) bool {
	switch id {
	case 53, 67, 108, 109, 114, 128, 134, 135, 136, 156, 163, 164, 180:
		return true
	}
	return false
}

func PlacementMeta(blockID, itemMeta, face int32, hitY, yaw float32) (int32, bool) {
	dir := DirectionFromYaw(yaw)

	switch {
	case blockID == Chest || blockID == Furnace || blockID == BurningFurnace || blockID == 23 || blockID == 130 || blockID == 146 || blockID == 125:
		return HorizontalFacing(yaw), true
	case blockID == 154:

		if face >= 2 && face <= 5 {
			return face ^ 1, true
		}
		return 0, true
	case blockID == 145:
		return (dir & 1), true

	case IsFenceGate(blockID):
		return (dir - 1) & 0x03, true

	case blockID == WoodenTrapdoor || blockID == IronTrapdoor:
		directions := [4]int32{1, 3, 0, 2}
		meta := directions[dir&3]
		if (hitY > 0.5 && face != 1) || face == 0 {
			meta |= 0x04
		}
		return meta, true

	case blockID == Lever:
		faces := map[int32]int32{2: 4, 3: 3, 4: 2, 5: 1}
		if face == 0 {
			if dir%2 != 1 {
				return 0, true
			}
			return 7, true
		}
		if face == 1 {
			if dir%2 != 1 {
				return 6, true
			}
			return 5, true
		}
		meta, ok := faces[face]
		return meta, ok

	case IsButton(blockID):
		if face < 0 || face > 5 {
			return 0, false
		}
		return face, true

	case blockID == Torch:
		faces := map[int32]int32{1: 5, 2: 4, 3: 3, 4: 2, 5: 1}
		meta, ok := faces[face]
		return meta, ok

	case blockID == Ladder:
		if face < 2 || face > 5 {
			return 0, false
		}
		return face, true

	case blockID == SignPost:

		rot := int32(math.Floor((float64(yaw)+180)*16/360+0.5)) & 0x0f
		return rot, true

	case blockID == WallSign:
		if face < 2 || face > 5 {
			return 0, false
		}
		return face, true

	case isStair(blockID):

		metaByDirection := [4]int32{0, 2, 1, 3}
		meta := metaByDirection[dir&3]
		if face == 0 || (face != 1 && hitY > 0.5) {
			meta |= 0x04
		}
		return meta, true
	}

	return itemMeta, true
}

func DoorBottomMeta(yaw float32) int32 { return DirectionFromYaw(yaw) & 0x03 }

func DoorTopMeta(leftSameDoor, rightSolid, leftSolid bool) int32 {
	meta := int32(0x08)
	if leftSameDoor || (rightSolid && !leftSolid) {
		meta |= 0x01
	}
	return meta
}
