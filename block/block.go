//   _____            _             _____
//  / ____|          | |           / ____|
// | |     ___  _ __ | |_ _ __ ___| |     __ _ _ __ _ __ ___
// | |    / _ \| '_ \| __| '__/ _ \ |    / _` | '__| '__/ _ \
// | |___| (_) | | | | |_| | | (_) | |___| (_| | |  | | | (_) |
//  \_____\___/|_| |_|\__|_|  \___/ \_____\__,_|_|  |_|  \___/
// author: vk.com/kamacyta

package block

const (
	Air                int32 = 0
	WaterFlowing       int32 = 8
	WaterStill         int32 = 9
	LavaFlowing        int32 = 10
	LavaStill          int32 = 11
	Bed                int32 = 26
	Torch              int32 = 50
	Chest              int32 = 54
	SignPost           int32 = 63
	WoodenDoor         int32 = 64
	Ladder             int32 = 65
	WallSign           int32 = 68
	Lever              int32 = 69
	StonePressurePlate int32 = 70
	IronDoor           int32 = 71
	WoodPressurePlate  int32 = 72
	StoneButton        int32 = 77
	Furnace            int32 = 61
	BurningFurnace     int32 = 62
	WoodenTrapdoor     int32 = 96
	OakFenceGate       int32 = 107
	WoodenButton       int32 = 143
	LightPressurePlate int32 = 147
	HeavyPressurePlate int32 = 148
	IronTrapdoor       int32 = 167
	SpruceFenceGate    int32 = 183
	BirchFenceGate     int32 = 184
	JungleFenceGate    int32 = 185
	DarkOakFenceGate   int32 = 186
	AcaciaFenceGate    int32 = 187
	SpruceDoor         int32 = 193
	BirchDoor          int32 = 194
	JungleDoor         int32 = 195
	AcaciaDoor         int32 = 196
	DarkOakDoor        int32 = 197
)

const (
	ItemSign         int32 = 323
	ItemWoodenDoor   int32 = 324
	ItemIronDoor     int32 = 330
	ItemBed          int32 = 355
	ItemBrewingStand int32 = 379
	ItemHopper       int32 = 410
	ItemSpruceDoor   int32 = 427
	ItemBirchDoor    int32 = 428
	ItemJungleDoor   int32 = 429
	ItemAcaciaDoor   int32 = 430
	ItemDarkOakDoor  int32 = 431

	ItemBucket int32 = 325

	BucketMetaEmpty int32 = 0
	BucketMetaWater int32 = 8
	BucketMetaLava  int32 = 10
)

func BucketFluid(damage int32) (int32, bool) {
	switch damage {
	case WaterFlowing, WaterStill:
		return WaterFlowing, true
	case LavaFlowing, LavaStill:
		return LavaFlowing, true
	default:
		return 0, false
	}
}

func BucketDamageForFluid(id int32) (int32, bool) {
	if IsWater(id) {
		return BucketMetaWater, true
	}
	if IsLava(id) {
		return BucketMetaLava, true
	}
	return 0, false
}

func IsDoor(id int32) bool {
	switch id {
	case WoodenDoor, IronDoor, SpruceDoor, BirchDoor, JungleDoor, AcaciaDoor, DarkOakDoor:
		return true
	}
	return false
}

func IsWoodenDoor(id int32) bool {
	return IsDoor(id) && id != IronDoor
}

func IsFenceGate(id int32) bool {
	switch id {
	case OakFenceGate, SpruceFenceGate, BirchFenceGate, JungleFenceGate, DarkOakFenceGate, AcaciaFenceGate:
		return true
	}
	return false
}

func IsButton(id int32) bool { return id == StoneButton || id == WoodenButton }

func IsPressurePlate(id int32) bool {
	switch id {
	case StonePressurePlate, WoodPressurePlate, LightPressurePlate, HeavyPressurePlate:
		return true
	}
	return false
}

func IsFluid(id int32) bool {
	return id == WaterFlowing || id == WaterStill || id == LavaFlowing || id == LavaStill
}

func IsWater(id int32) bool { return id == WaterFlowing || id == WaterStill }
func IsLava(id int32) bool  { return id == LavaFlowing || id == LavaStill }

func IsClimbable(id int32) bool { return id == Ladder || id == 106 }

func Interactive(id int32) bool {
	if IsWoodenDoor(id) || IsFenceGate(id) || IsButton(id) {
		return true
	}

	switch id {
	case Lever, WoodenTrapdoor,
		23, 25, Bed, Chest, 58, Furnace, BurningFurnace,
		93, 94, 116, 117, 118, 130, 138, 145, 146, 149, 150, 154, 125, 210, 211, 218:
		return true
	}

	return false
}

func ItemBlockID(itemID int32, face int32) (int32, bool) {
	switch itemID {
	case ItemWoodenDoor:
		return WoodenDoor, true
	case ItemIronDoor:
		return IronDoor, true
	case ItemBed:
		return Bed, true
	case ItemBrewingStand:
		return 117, true
	case ItemHopper:
		return 154, true
	case 331:
		return 55, true
	case 356:
		return 93, true
	case 380:
		return 118, true
	case ItemSpruceDoor:
		return SpruceDoor, true
	case ItemBirchDoor:
		return BirchDoor, true
	case ItemJungleDoor:
		return JungleDoor, true
	case ItemAcaciaDoor:
		return AcaciaDoor, true
	case ItemDarkOakDoor:
		return DarkOakDoor, true
	case ItemSign:
		if face == 1 {
			return SignPost, true
		}
		if face >= 2 && face <= 5 {
			return WallSign, true
		}
		return 0, false
	}

	if itemID > 0 && itemID <= 255 {
		return itemID, true
	}

	return 0, false
}

func DropItemID(blockID int32) int32 {
	switch blockID {
	case WoodenDoor:
		return ItemWoodenDoor
	case IronDoor:
		return ItemIronDoor
	case SpruceDoor:
		return ItemSpruceDoor
	case BirchDoor:
		return ItemBirchDoor
	case JungleDoor:
		return ItemJungleDoor
	case AcaciaDoor:
		return ItemAcaciaDoor
	case DarkOakDoor:
		return ItemDarkOakDoor
	case Bed:
		return ItemBed
	case 117:
		return ItemBrewingStand
	case 154:
		return ItemHopper
	case 55:
		return 331
	case 93, 94:
		return 356
	case 75:
		return 76
	case 124:
		return 123
	case 118:
		return 380
	case BurningFurnace:
		return Furnace
	case SignPost, WallSign:
		return ItemSign
	}
	return blockID
}

func SolidSupport(id int32) bool {
	if id <= 0 || IsFluid(id) {
		return false
	}
	switch id {
	case Torch, SignPost, WallSign, Lever, StonePressurePlate, WoodPressurePlate,
		StoneButton, WoodenButton, WoodenTrapdoor, IronTrapdoor,
		6, 18, 20, 30, 31, 32, 37, 38, 39, 40, 51, 55, 59, 65, 66, 75, 76,
		78, 83, 90, 106, 111, 115, 127, 141, 142, 171, 175:
		return false
	}
	return true
}

func IsAttachment(id int32) bool {
	return id == Torch || id == Ladder || id == SignPost || id == WallSign ||
		id == Lever || IsButton(id) || IsPressurePlate(id)
}

func DropDamage(blockID, meta int32) int32 {
	if IsDoor(blockID) || IsFenceGate(blockID) || IsButton(blockID) || IsPressurePlate(blockID) {
		return 0
	}
	switch blockID {
	case Bed, Torch, Chest, Furnace, BurningFurnace, SignPost, WallSign, Ladder,
		Lever, WoodenTrapdoor, IronTrapdoor,
		23, 53, 67, 108, 109, 114, 128, 130, 134, 135, 136, 145, 146, 156, 163, 164, 180:
		return 0
	}
	return meta
}

func Replaceable(id int32) bool {
	if id == Air || IsFluid(id) {
		return true
	}
	switch id {
	case 6,
		31, 32,
		37, 38, 39, 40,
		51,
		59,
		78,
		83,
		104, 105,
		106,
		111, 115,
		127, 141, 142,
		171, 175:
		return true
	}
	return false
}

func Suffocating(id int32) bool {
	if id <= 0 || IsFluid(id) || Replaceable(id) || IsClimbable(id) ||
		IsDoor(id) || IsFenceGate(id) || IsButton(id) || IsPressurePlate(id) {
		return false
	}

	switch id {
	case Torch, Chest, SignPost, WallSign, Lever, WoodenTrapdoor, IronTrapdoor,
		6, 18, 20, 26, 27, 28, 30, 31, 32, 37, 38, 39, 40,
		44, 51, 53, 55, 64, 65, 66, 67,
		70, 71, 72, 75, 76, 77, 78, 79, 83, 85, 90, 92, 93,
		94, 95, 101, 102, 104, 105, 106, 107, 108, 109,
		111, 113, 114, 115, 116, 117, 118, 126, 127, 128,
		130, 131, 132, 134, 135, 136, 139, 140, 141, 142,
		143, 145, 146, 147, 148, 149, 150, 151, 156, 157,
		160, 161, 163, 164, 171, 175, 176, 177, 180,
		183, 184, 185, 186, 187, 193, 194, 195, 196, 197,
		198, 203, 205, 208:
		return false
	}

	return true
}

func HasGravity(id int32) bool {
	return id == 12 || id == 13
}
