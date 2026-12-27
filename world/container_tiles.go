//   _____            _             _____
//  / ____|          | |           / ____|
// | |     ___  _ __ | |_ _ __ ___| |     __ _ _ __ _ __ ___
// | |    / _ \| '_ \| __| '__/ _ \ |    / _` | '__| '__/ _ \
// | |___| (_) | | | | |_| | | (_) | |___| (_| | |  | | | (_) |
//  \_____\___/|_| |_|\__|_|  \___/ \_____\__,_|_|  |_|  \___/
// author: vk.com/kamacyta

package world

import (
	"ControCarro/item"
	"bytes"
)

func (w *World) ContainerTileNBT(x, y, z, blockID int32) []byte {
	name := ContainerTileName(blockID)
	if name == "" {
		return nil
	}
	b := new(bytes.Buffer)
	b.WriteByte(tagCompound)
	nbtName(b, "")
	nbtString(b, "id", name)
	nbtInt(b, "x", x)
	nbtInt(b, "y", y)
	nbtInt(b, "z", z)

	if blockID != BlockDropper {
		nbtByte(b, "isMovable", 1)
	}
	if blockID == BlockBrewingStand {
		state, _ := w.ContainerSnapshot(x, y, z)
		nbtShort(b, "CookTime", int16(state.BrewTime))
	}
	if blockID == BlockHopper {
		state, _ := w.ContainerSnapshot(x, y, z)
		nbtInt(b, "TransferCooldown", state.Cooldown)
	}
	if ContainerSlots(blockID) > 0 && blockID != BlockDropper {
		nbtEmptyList(b, "Items", tagCompound)
	}
	b.WriteByte(tagEnd)
	return b.Bytes()
}

func ContainerTileNBT(x, y, z, blockID int32) []byte {
	return Default.ContainerTileNBT(x, y, z, blockID)
}

const potionID int32 = 373
const splashPotionID int32 = 438
const ingredientSlot = 0

func BrewingResult(before item.Stack, ingredient item.Stack) item.Stack {
	if before.Empty() || ingredient.Empty() || (before.ID != potionID && before.ID != splashPotionID) {
		return item.Stack{}
	}
	next := before
	switch ingredient.ID {
	case 372:
		if before.Damage == 0 {
			next.Damage = 4
		}
	case 289:
		if before.ID == potionID {
			next.ID = splashPotionID
		}
	case 331:
		switch before.Damage {
		case 5:
			next.Damage = 6
		case 7:
			next.Damage = 8
		case 9:
			next.Damage = 10
		case 12:
			next.Damage = 13
		case 14:
			next.Damage = 15
		case 17:
			next.Damage = 18
		case 19:
			next.Damage = 20
		case 25:
			next.Damage = 26
		case 28:
			next.Damage = 29
		case 31:
			next.Damage = 32
		case 34:
			next.Damage = 35
		}
	case 348:
		switch before.Damage {
		case 9:
			next.Damage = 11
		case 14:
			next.Damage = 16
		case 21:
			next.Damage = 22
		case 23:
			next.Damage = 24
		case 25:
			next.Damage = 27
		case 28:
			next.Damage = 30
		case 31:
			next.Damage = 33
		}
	case 353:
		if before.Damage == 4 {
			next.Damage = 14
		}
	case 378:
		if before.Damage == 4 {
			next.Damage = 12
		}
	case 375:
		if before.Damage == 4 {
			next.Damage = 25
		}
	case 370:
		if before.Damage == 4 {
			next.Damage = 28
		}
	case 382:
		if before.Damage == 4 {
			next.Damage = 21
		}
	case 396:
		if before.Damage == 4 {
			next.Damage = 5
		}
	case 414:
		if before.Damage == 4 {
			next.Damage = 9
		}
	case 377:
		if before.Damage == 4 {
			next.Damage = 31
		}
	case 462:
		if before.Damage == 4 {
			next.Damage = 19
		}
	case 349:
		if ingredient.Damage == 3 && before.Damage == 4 {
			next.Damage = 19
		}
	case 376:
		switch before.Damage {
		case 0:
			next.Damage = 34
		case 5:
			next.Damage = 7
		case 6:
			next.Damage = 8
		case 9, 11, 14, 16:
			next.Damage = 17
		case 10, 15:
			next.Damage = 18
		case 21, 25, 26:
			next.Damage = 23
		case 22, 27:
			next.Damage = 24
		}
	}
	if next.ID == before.ID && next.Damage == before.Damage {
		return item.Stack{}
	}
	next.Count = 1
	return next
}

func IsBrewingIngredient(id int32) bool {
	switch id {
	case 372, 331, 348, 289, 353, 378, 375, 370, 382, 376, 396, 414, 377, 349, 462:
		return true
	}
	return false
}

const BrewDuration = 400

func (w *World) TickBrewing() [][3]int32 {
	ts := w.ensureTiles()
	ts.containersMu.Lock()
	defer ts.containersMu.Unlock()
	var changed [][3]int32
	for p, c := range ts.containers {
		if c.BlockID != BlockBrewingStand || len(c.Items) != 4 {
			continue
		}
		ingredient := c.Items[ingredientSlot]
		valid := false
		for i := 1; i < 4; i++ {
			if !BrewingResult(c.Items[i], ingredient).Empty() {
				valid = true
			}
		}
		if !valid {
			if c.BrewTime != 0 {
				c.BrewTime = 0
				changed = append(changed, p)
			}
			continue
		}
		if c.BrewTime == 0 {
			c.BrewTime = BrewDuration
			c.BrewingIngredient = ingredient
		}
		if c.BrewingIngredient.ID != ingredient.ID || c.BrewingIngredient.Damage != ingredient.Damage {
			c.BrewTime = BrewDuration
			c.BrewingIngredient = ingredient
		}
		c.BrewTime--
		if c.BrewTime > 0 {
			if c.BrewTime%20 == 0 {
				changed = append(changed, p)
			}
			continue
		}
		for i := 1; i < 4; i++ {
			if next := BrewingResult(c.Items[i], ingredient); !next.Empty() {
				c.Items[i] = next
			}
		}
		c.Items[ingredientSlot].Count--
		if c.Items[ingredientSlot].Count <= 0 {
			c.Items[ingredientSlot] = item.Stack{}
		}
		c.BrewTime = 0
		changed = append(changed, p)
	}
	return changed
}

func TickBrewing() [][3]int32 {
	return Default.TickBrewing()
}
