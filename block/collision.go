//   _____            _             _____
//  / ____|          | |           / ____|
// | |     ___  _ __ | |_ _ __ ___| |     __ _ _ __ _ __ ___
// | |    / _ \| '_ \| __| '__/ _ \ |    / _` | '__| '__/ _ \
// | |___| (_) | | | | |_| | | (_) | |___| (_| | |  | | | (_) |
//  \_____\___/|_| |_|\__|_|  \___/ \_____\__,_|_|  |_|  \___/
// author: vk.com/kamacyta

package block

type AABB struct {
	MinX, MinY, MinZ float64
	MaxX, MaxY, MaxZ float64
}

func Box(minX, minY, minZ, maxX, maxY, maxZ float64) AABB {
	return AABB{MinX: minX, MinY: minY, MinZ: minZ, MaxX: maxX, MaxY: maxY, MaxZ: maxZ}
}

func (b AABB) Offset(x, y, z float64) AABB {
	b.MinX += x
	b.MaxX += x
	b.MinY += y
	b.MaxY += y
	b.MinZ += z
	b.MaxZ += z
	return b
}

func (b AABB) Intersects(o AABB) bool {
	return b.MaxX > o.MinX && b.MinX < o.MaxX &&
		b.MaxY > o.MinY && b.MinY < o.MaxY &&
		b.MaxZ > o.MinZ && b.MinZ < o.MaxZ
}

var fullCube = []AABB{Box(0, 0, 0, 1, 1, 1)}

func CollisionBoxes(id, meta int32) []AABB {
	if id <= 0 || IsFluid(id) {
		return nil
	}

	switch id {
	case Torch, SignPost, WallSign, Lever, StoneButton, WoodenButton,
		6, 31, 32, 37, 38, 39, 40, 51, 55, 59, 83, 104, 105, 106,
		111, 115, 127, 141, 142, 175:
		return nil
	}

	switch id {
	case 78:
		h := float64((meta&7)+1) / 8.0
		return []AABB{Box(0, 0, 0, 1, h, 1)}
	case 171:
		return []AABB{Box(0, 0, 0, 1, 1.0/16.0, 1)}
	}

	if IsPressurePlate(id) {
		h := 1.0 / 16.0
		if meta != 0 {
			h = 1.0 / 32.0
		}
		return []AABB{Box(1.0/16, 0, 1.0/16, 15.0/16, h, 15.0/16)}
	}

	if IsDoor(id) {

		m := meta & 0x07
		dir := m & 0x03
		open := m&0x04 != 0
		const t = 3.0 / 16.0
		if open {

			dir = (dir + 1) & 3
		}
		switch dir {
		case 0:
			return []AABB{Box(0, 0, 0, 1, 1, t)}
		case 1:
			return []AABB{Box(1-t, 0, 0, 1, 1, 1)}
		case 2:
			return []AABB{Box(0, 0, 1-t, 1, 1, 1)}
		default:
			return []AABB{Box(0, 0, 0, t, 1, 1)}
		}
	}

	if IsFenceGate(id) {

		if meta&0x04 != 0 {
			return nil
		}

		if meta&1 == 0 {
			return []AABB{Box(0, 0, 6.0/16, 1, 1.5, 10.0/16)}
		}
		return []AABB{Box(6.0/16, 0, 0, 10.0/16, 1.5, 1)}
	}

	switch id {
	case WoodenTrapdoor, IronTrapdoor:
		const t = 3.0 / 16.0
		if meta&0x04 != 0 {
			switch meta & 0x03 {
			case 0:
				return []AABB{Box(0, 0, 1-t, 1, 1, 1)}
			case 1:
				return []AABB{Box(0, 0, 0, 1, 1, t)}
			case 2:
				return []AABB{Box(1-t, 0, 0, 1, 1, 1)}
			default:
				return []AABB{Box(0, 0, 0, t, 1, 1)}
			}
		}
		if meta&0x08 != 0 {
			return []AABB{Box(0, 1-t, 0, 1, 1, 1)}
		}
		return []AABB{Box(0, 0, 0, 1, t, 1)}

	case Ladder:
		const t = 2.0 / 16.0
		switch meta & 0x07 {
		case 2:
			return []AABB{Box(0, 0, 1-t, 1, 1, 1)}
		case 3:
			return []AABB{Box(0, 0, 0, 1, 1, t)}
		case 4:
			return []AABB{Box(1-t, 0, 0, 1, 1, 1)}
		case 5:
			return []AABB{Box(0, 0, 0, t, 1, 1)}
		default:
			return nil
		}

	case 154:
		return []AABB{Box(2.0/16, 0.625, 2.0/16, 14.0/16, 1, 14.0/16), Box(6.0/16, 0, 6.0/16, 10.0/16, 0.625, 10.0/16)}
	case Chest, 130, 146:
		return []AABB{Box(1.0/16, 0, 1.0/16, 15.0/16, 14.0/16, 15.0/16)}
	case Bed:
		return []AABB{Box(0, 0, 0, 1, 9.0/16, 1)}
	case 60:
		return []AABB{Box(0, 0, 0, 1, 15.0/16, 1)}
	case 88:
		return []AABB{Box(0, 0, 0, 1, 14.0/16, 1)}
	case 81:
		return []AABB{Box(1.0/16, 0, 1.0/16, 15.0/16, 1, 15.0/16)}
	case 92:
		return []AABB{Box(1.0/16, 0, 1.0/16, 15.0/16, 8.0/16, 15.0/16)}
	}

	switch id {
	case 44, 126, 182, 205:
		if meta&0x08 != 0 {
			return []AABB{Box(0, 0.5, 0, 1, 1, 1)}
		}
		return []AABB{Box(0, 0, 0, 1, 0.5, 1)}
	}

	if isStair(id) {
		top := meta&0x04 != 0
		baseMinY, baseMaxY := 0.0, 0.5
		stepMinY, stepMaxY := 0.5, 1.0
		if top {
			baseMinY, baseMaxY = 0.5, 1
			stepMinY, stepMaxY = 0, 0.5
		}
		boxes := []AABB{Box(0, baseMinY, 0, 1, baseMaxY, 1)}
		switch meta & 0x03 {
		case 0:
			boxes = append(boxes, Box(0.5, stepMinY, 0, 1, stepMaxY, 1))
		case 1:
			boxes = append(boxes, Box(0, stepMinY, 0, 0.5, stepMaxY, 1))
		case 2:
			boxes = append(boxes, Box(0, stepMinY, 0.5, 1, stepMaxY, 1))
		case 3:
			boxes = append(boxes, Box(0, stepMinY, 0, 1, stepMaxY, 0.5))
		}
		return boxes
	}

	switch id {
	case 85, 113, 139, 188, 189, 190, 191, 192:
		return []AABB{
			Box(6.0/16, 0, 6.0/16, 10.0/16, 1.5, 10.0/16),
			Box(0, 0, 7.0/16, 1, 1.5, 9.0/16),
			Box(7.0/16, 0, 0, 9.0/16, 1.5, 1),
		}
	}

	if Replaceable(id) {
		return nil
	}

	return fullCube
}

func FullCubeCollision(id, meta int32) bool {
	boxes := CollisionBoxes(id, meta)
	if len(boxes) != 1 {
		return false
	}
	b := boxes[0]
	return b.MinX == 0 && b.MinY == 0 && b.MinZ == 0 && b.MaxX == 1 && b.MaxY == 1 && b.MaxZ == 1
}
