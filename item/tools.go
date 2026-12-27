//   _____            _             _____
//  / ____|          | |           / ____|
// | |     ___  _ __ | |_ _ __ ___| |     __ _ _ __ _ __ ___
// | |    / _ \| '_ \| __| '__/ _ \ |    / _` | '__| '__/ _ \
// | |___| (_) | | | | |_| | | (_) | |___| (_| | |  | | | (_) |
//  \_____\___/|_| |_|\__|_|  \___/ \_____\__,_|_|  |_|  \___/
// author: vk.com/kamacyta

package item

import (
	"math/rand"

	"ControCarro/block"
)

type ToolType int

const (
	ToolNone ToolType = iota
	ToolSword
	ToolShovel
	ToolPickaxe
	ToolAxe
	ToolShears
)

type ToolTier int

const (
	TierNone ToolTier = iota
	TierWood
	TierGold
	TierStone
	TierIron
	TierDiamond
)

var tierSpeed = map[ToolTier]float32{
	TierNone:    1,
	TierWood:    2,
	TierStone:   4,
	TierIron:    6,
	TierDiamond: 8,
	TierGold:    12,
}

type toolInfo struct {
	Type ToolType
	Tier ToolTier
}

var tools = map[int32]toolInfo{

	256: {ToolShovel, TierIron},
	257: {ToolPickaxe, TierIron},
	258: {ToolAxe, TierIron},
	267: {ToolSword, TierIron},

	268: {ToolSword, TierWood},
	269: {ToolShovel, TierWood},
	270: {ToolPickaxe, TierWood},
	271: {ToolAxe, TierWood},

	272: {ToolSword, TierStone},
	273: {ToolShovel, TierStone},
	274: {ToolPickaxe, TierStone},
	275: {ToolAxe, TierStone},

	276: {ToolSword, TierDiamond},
	277: {ToolShovel, TierDiamond},
	278: {ToolPickaxe, TierDiamond},
	279: {ToolAxe, TierDiamond},

	283: {ToolSword, TierGold},
	284: {ToolShovel, TierGold},
	285: {ToolPickaxe, TierGold},
	286: {ToolAxe, TierGold},

	359: {ToolShears, TierNone},
}

func ToolOf(itemID int32) (ToolType, ToolTier) {
	if t, ok := tools[itemID]; ok {
		return t.Type, t.Tier
	}

	return ToolNone, TierNone
}

type blockInfo struct {
	Hardness float32

	Tool ToolType
	Tier ToolTier
}

var blocks = map[int32]blockInfo{
	1:   {1.5, ToolPickaxe, TierWood},
	2:   {0.6, ToolShovel, TierNone},
	3:   {0.5, ToolShovel, TierNone},
	4:   {2.0, ToolPickaxe, TierWood},
	5:   {2.0, ToolAxe, TierNone},
	7:   {-1, ToolNone, TierNone},
	12:  {0.5, ToolShovel, TierNone},
	13:  {0.6, ToolShovel, TierNone},
	14:  {3.0, ToolPickaxe, TierIron},
	15:  {3.0, ToolPickaxe, TierStone},
	16:  {3.0, ToolPickaxe, TierWood},
	17:  {2.0, ToolAxe, TierNone},
	18:  {0.2, ToolShears, TierNone},
	20:  {0.3, ToolNone, TierNone},
	21:  {3.0, ToolPickaxe, TierStone},
	22:  {3.0, ToolPickaxe, TierStone},
	23:  {3.5, ToolPickaxe, TierWood},
	24:  {0.8, ToolPickaxe, TierWood},
	25:  {0.8, ToolAxe, TierNone},
	26:  {0.2, ToolNone, TierNone},
	27:  {0.7, ToolPickaxe, TierNone},
	28:  {0.7, ToolPickaxe, TierNone},
	29:  {0.5, ToolPickaxe, TierNone},
	31:  {0.0, ToolNone, TierNone},
	32:  {0.0, ToolNone, TierNone},
	33:  {0.5, ToolPickaxe, TierNone},
	35:  {0.8, ToolShears, TierNone},
	37:  {0.0, ToolNone, TierNone},
	38:  {0.0, ToolNone, TierNone},
	41:  {3.0, ToolPickaxe, TierIron},
	42:  {5.0, ToolPickaxe, TierStone},
	43:  {2.0, ToolPickaxe, TierWood},
	44:  {2.0, ToolPickaxe, TierWood},
	45:  {2.0, ToolPickaxe, TierWood},
	47:  {1.5, ToolAxe, TierNone},
	48:  {2.0, ToolPickaxe, TierWood},
	49:  {50.0, ToolPickaxe, TierDiamond},
	50:  {0.0, ToolNone, TierNone},
	52:  {5.0, ToolPickaxe, TierWood},
	53:  {2.0, ToolAxe, TierNone},
	54:  {2.5, ToolAxe, TierNone},
	56:  {3.0, ToolPickaxe, TierIron},
	57:  {5.0, ToolPickaxe, TierIron},
	58:  {2.5, ToolAxe, TierNone},
	60:  {0.6, ToolShovel, TierNone},
	59:  {0, ToolNone, TierNone},
	141: {0, ToolNone, TierNone},
	142: {0, ToolNone, TierNone},
	61:  {3.5, ToolPickaxe, TierWood},
	62:  {3.5, ToolPickaxe, TierWood},
	63:  {1.0, ToolAxe, TierNone},
	64:  {3.0, ToolAxe, TierNone},
	65:  {0.4, ToolAxe, TierNone},
	66:  {0.7, ToolPickaxe, TierNone},
	67:  {2.0, ToolPickaxe, TierWood},
	68:  {1.0, ToolAxe, TierNone},
	69:  {0.5, ToolNone, TierNone},
	70:  {0.5, ToolPickaxe, TierNone},
	71:  {5.0, ToolPickaxe, TierStone},
	72:  {0.5, ToolAxe, TierNone},
	73:  {3.0, ToolPickaxe, TierIron},
	74:  {3.0, ToolPickaxe, TierIron},
	77:  {0.5, ToolPickaxe, TierNone},
	78:  {0.1, ToolShovel, TierWood},
	79:  {0.5, ToolPickaxe, TierNone},
	80:  {0.2, ToolShovel, TierWood},
	81:  {0.4, ToolNone, TierNone},
	82:  {0.6, ToolShovel, TierNone},
	83:  {0.0, ToolNone, TierNone},
	84:  {2.0, ToolPickaxe, TierNone},
	85:  {2.0, ToolAxe, TierNone},
	86:  {1.0, ToolAxe, TierNone},
	87:  {0.4, ToolPickaxe, TierWood},
	88:  {0.5, ToolShovel, TierNone},
	89:  {0.3, ToolNone, TierNone},
	90:  {-1, ToolNone, TierNone},
	91:  {1.0, ToolAxe, TierNone},
	95:  {0.3, ToolNone, TierNone},
	96:  {3.0, ToolAxe, TierNone},
	98:  {1.5, ToolPickaxe, TierWood},
	99:  {0.2, ToolAxe, TierNone},
	100: {0.2, ToolAxe, TierNone},
	101: {5.0, ToolPickaxe, TierWood},
	102: {0.3, ToolNone, TierNone},
	107: {2.0, ToolAxe, TierNone},
	108: {2.0, ToolPickaxe, TierWood},
	109: {1.5, ToolPickaxe, TierWood},
	112: {2.0, ToolPickaxe, TierWood},
	113: {2.0, ToolPickaxe, TierWood},
	114: {2.0, ToolPickaxe, TierWood},
	116: {5.0, ToolPickaxe, TierWood},
	117: {0.5, ToolPickaxe, TierWood},
	118: {2.0, ToolPickaxe, TierWood},
	120: {-1, ToolNone, TierNone},
	121: {3.0, ToolPickaxe, TierWood},
	123: {0.3, ToolNone, TierNone},
	124: {0.3, ToolNone, TierNone},
	125: {3.5, ToolPickaxe, TierWood},
	126: {2.0, ToolAxe, TierNone},
	128: {0.8, ToolPickaxe, TierWood},
	129: {3.0, ToolPickaxe, TierIron},
	130: {22.5, ToolPickaxe, TierWood},
	133: {5.0, ToolPickaxe, TierIron},
	134: {2.0, ToolAxe, TierNone},
	135: {2.0, ToolAxe, TierNone},
	136: {2.0, ToolAxe, TierNone},
	138: {3.0, ToolPickaxe, TierNone},
	139: {2.0, ToolPickaxe, TierWood},
	143: {0.5, ToolAxe, TierNone},
	145: {5.0, ToolPickaxe, TierWood},
	146: {2.5, ToolAxe, TierNone},
	147: {0.5, ToolPickaxe, TierNone},
	148: {0.5, ToolPickaxe, TierNone},
	152: {5.0, ToolPickaxe, TierIron},
	153: {3.0, ToolPickaxe, TierWood},
	154: {3.0, ToolPickaxe, TierWood},
	155: {0.8, ToolPickaxe, TierWood},
	156: {0.8, ToolPickaxe, TierWood},
	158: {2.0, ToolAxe, TierNone},
	159: {1.25, ToolPickaxe, TierWood},
	160: {0.3, ToolNone, TierNone},
	161: {0.2, ToolShears, TierNone},
	162: {2.0, ToolAxe, TierNone},
	163: {2.0, ToolAxe, TierNone},
	164: {2.0, ToolAxe, TierNone},
	167: {5.0, ToolPickaxe, TierStone},
	168: {1.5, ToolPickaxe, TierWood},
	169: {0.3, ToolNone, TierNone},
	170: {0.5, ToolAxe, TierNone},
	171: {0.1, ToolNone, TierNone},
	172: {1.25, ToolPickaxe, TierWood},
	173: {5.0, ToolPickaxe, TierWood},
	174: {0.5, ToolPickaxe, TierNone},
	179: {0.8, ToolPickaxe, TierWood},
	180: {0.8, ToolPickaxe, TierWood},
	181: {2.0, ToolPickaxe, TierWood},
	182: {2.0, ToolPickaxe, TierWood},
	183: {2.0, ToolAxe, TierNone},
	184: {2.0, ToolAxe, TierNone},
	185: {2.0, ToolAxe, TierNone},
	186: {2.0, ToolAxe, TierNone},
	187: {2.0, ToolAxe, TierNone},
	193: {3.0, ToolAxe, TierNone},
	194: {3.0, ToolAxe, TierNone},
	195: {3.0, ToolAxe, TierNone},
	196: {3.0, ToolAxe, TierNone},
	197: {3.0, ToolAxe, TierNone},
	213: {0.5, ToolPickaxe, TierWood},
	214: {1.0, ToolNone, TierNone},
	215: {2.0, ToolPickaxe, TierWood},
}

func infoFor(blockID int32) blockInfo {
	if b, ok := blocks[blockID]; ok {
		return b
	}

	return blockInfo{Hardness: 1.0, Tool: ToolNone, Tier: TierNone}
}

func CanHarvest(blockID, heldID int32) bool {
	info := infoFor(blockID)

	if info.Hardness < 0 {
		return false
	}

	if info.Tier == TierNone {
		return true
	}

	toolType, tier := ToolOf(heldID)

	if toolType != info.Tool {
		return false
	}

	return tier >= info.Tier
}

func BreakTicks(blockID, heldID int32) int32 {
	info := infoFor(blockID)

	if info.Hardness < 0 {
		return 1 << 20
	}

	multiplier := float32(5.0)
	speed := float32(1.0)

	toolType, tier := ToolOf(heldID)

	if CanHarvest(blockID, heldID) {
		multiplier = 1.5
	}

	if info.Tool != ToolNone && toolType == info.Tool {
		if s, ok := tierSpeed[tier]; ok {
			speed = s
		}
	}

	ticks := int32(info.Hardness * multiplier * 20 / speed)

	if ticks < 1 {
		ticks = 1
	}

	return ticks
}

func Unbreakable(blockID int32) bool {
	switch blockID {
	case 7, 8, 9, 10, 11, 90, 120:
		return true
	}

	return infoFor(blockID).Hardness < 0
}

func Replaceable(blockID int32) bool {
	switch blockID {
	case 0, 8, 9, 10, 11:
		return true
	}

	return false
}

func MaxStackForDamage(id, damage int32) int32 {
	if _, ok := tools[id]; ok {
		return 1
	}

	if id >= 298 && id <= 317 {
		return 1
	}

	if id == 325 {
		if damage == 0 {
			return 16
		}
		return 1
	}

	switch id {
	case 259, 261, 328, 333, 335, 346, 373, 386, 438, 450:
		return 1
	case 323, 332, 344, 368:
		return 16
	}

	return MaxStack
}

func MaxStackFor(id int32) int32 { return MaxStackForDamage(id, 0) }

func DropForTool(blockID, meta, heldID int32) Stack {
	if !CanHarvest(blockID, heldID) {
		return Stack{}
	}

	switch blockID {
	case 51, 52:
		return Stack{}
	case 1:
		return Stack{ID: 4, Count: 1}
	case 2:
		return Stack{ID: 3, Count: 1}
	case 16:
		return Stack{ID: 263, Count: 1}
	case 21:
		return Stack{ID: 351, Damage: 4, Count: 4}
	case 56:
		return Stack{ID: 264, Count: 1}
	case 73, 74:
		return Stack{ID: 331, Count: 4}
	case 78:
		return Stack{ID: 332, Count: 1}
	case 79, 174, 20, 95, 102, 160:
		return Stack{}
	case 80:
		return Stack{ID: 332, Count: 4}
	case 82:
		return Stack{ID: 337, Count: 4}
	case 89:
		return Stack{ID: 348, Count: int32(2 + rand.Intn(3))}
	case 115:
		if meta >= 3 {
			return Stack{ID: 372, Count: int32(2 + rand.Intn(3))}
		}
		return Stack{ID: 372, Count: 1}
	case 129:
		return Stack{ID: 388, Count: 1}
	case 153:
		return Stack{ID: 406, Count: 1}
	case 169:
		return Stack{ID: 422, Count: int32(2 + rand.Intn(2))}
	case 18:
		return Stack{}
	case 6:
		return Stack{ID: 6, Damage: meta & 7, Count: 1}
	case 60:
		return Stack{ID: 3, Count: 1}
	case 81:
		return Stack{ID: 81, Count: 1}
	case 83:
		return Stack{ID: 338, Count: 1}
	case 31:
		if heldID == 359 {
			return Stack{ID: 31, Damage: meta, Count: 1}
		}
		if meta == 1 || meta == 2 {

			if rand.Intn(8) == 0 {
				return Stack{ID: 295, Count: 1}
			}
		}
		return Stack{}
	default:
		return Stack{ID: block.DropItemID(blockID), Damage: block.DropDamage(blockID, meta), Count: 1}
	}
}

func MaxDurability(itemID int32) int32 {
	switch itemID {

	case 268, 269, 270, 271:
		return 60

	case 272, 273, 274, 275:
		return 132

	case 256, 257, 258, 267:
		return 251

	case 276, 277, 278, 279:
		return 1562

	case 283, 284, 285, 286:
		return 33
	case 259:
		return 65
	case 261:
		return 385
	case 346:
		return 65
	case 359:
		return 239
	case 290:
		return 60
	case 291:
		return 132
	case 292:
		return 251
	case 293:
		return 1562
	case 294:
		return 33
	}
	return 0
}

func MiningDurabilityCostForBlock(itemID, blockID int32) int32 {
	kind, _ := ToolOf(itemID)
	if kind == ToolNone || MaxDurability(itemID) == 0 {
		return 0
	}
	info := infoFor(blockID)
	if kind == ToolShears && blockID == 31 {
		return 1
	}
	if info.Hardness <= 0 {
		return 0
	}
	if kind == ToolShears {
		if info.Tool == ToolShears || blockID == 31 {
			return 1
		}
		return 0
	}
	if kind == ToolSword {
		return 2
	}
	if kind == ToolPickaxe || kind == ToolAxe || kind == ToolShovel {
		return 1
	}
	return 0
}

func CombatDurabilityCost(itemID int32) int32 {
	if itemID >= 290 && itemID <= 294 {
		return 1
	}
	kind, _ := ToolOf(itemID)
	switch kind {
	case ToolSword:
		return 1
	case ToolPickaxe, ToolAxe, ToolShovel:
		return 2
	default:
		return 0
	}
}

func ArmorSlot(id int32) int32 {
	switch id {
	case 298, 302, 306, 310, 314:
		return 0
	case 299, 303, 307, 311, 315:
		return 1
	case 300, 304, 308, 312, 316:
		return 2
	case 301, 305, 309, 313, 317:
		return 3
	}
	return -1
}
