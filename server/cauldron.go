//   _____            _             _____
//  / ____|          | |           / ____|
// | |     ___  _ __ | |_ _ __ ___| |     __ _ _ __ _ __ ___
// | |    / _ \| '_ \| __| '__/ _ \ |    / _` | '__| '__/ _ \
// | |___| (_) | | | | |_| | | (_) | |___| (_| | |  | | | (_) |
//  \_____\___/|_| |_|\__|_|  \___/ \_____\__,_|_|  |_|  \___/
// author: vk.com/kamacyta

package server

import (
	"math/rand"

	"ControCarro/item"
	"ControCarro/packet"
	"ControCarro/world"
)

const (
	blockCauldron       int32 = 118
	itemLingeringPotion int32 = 441

	levelEventCauldronExplode    int32 = 3501
	levelEventCauldronDyeArmor   int32 = 3502
	levelEventCauldronCleanArmor int32 = 3503
	levelEventCauldronFillPotion int32 = 3504
	levelEventCauldronTakePotion int32 = 3505
	levelEventCauldronFillWater  int32 = 3506
	levelEventCauldronTakeWater  int32 = 3507
	levelEventCauldronAddDye     int32 = 3508
)

var vanillaDyeRGB = [16]int32{
	0x1d1d21,
	0xb02e26,
	0x5e7c16,
	0x835432,
	0x3c44aa,
	0x8932b8,
	0x169c9c,
	0x9d9d97,
	0x474f52,
	0xf38baa,
	0x80c71f,
	0xfed83d,
	0x3ab3da,
	0xc74ebd,
	0xf9801d,
	0xf9fffe,
}

func isLeatherArmor(id int32) bool {
	return id >= 298 && id <= 301
}

func potionTypeForItemID(id int32) (int16, bool) {
	switch id {
	case itemPotion:
		return 0, true
	case itemSplashPotion:
		return 1, true
	case itemLingeringPotion:
		return 2, true
	default:
		return -1, false
	}
}

func itemIDForPotionType(pt int16) int32 {
	switch pt {
	case 1:
		return itemSplashPotion
	case 2:
		return itemLingeringPotion
	default:
		return itemPotion
	}
}

func cauldronLiquidARGB(st world.CauldronState) int32 {
	if st.PotionID >= 0 {
		return potionMetaColorARGB(int32(st.PotionID))
	}
	if st.HasColor {
		return st.CustomColor
	}
	c := uint32(0xff385dc6)
	return int32(c)
}

func potionMetaColorARGB(meta int32) int32 {
	def, _ := potionSpecForMeta(meta)
	if def.color != 0 {
		return int32(def.color)
	}
	c := uint32(0xff385dc6)
	return int32(c)
}

func blendCauldronARGB(oldARGB, newRGB int32) int32 {
	r1 := (oldARGB >> 16) & 0xff
	g1 := (oldARGB >> 8) & 0xff
	b1 := oldARGB & 0xff
	r2 := (newRGB >> 16) & 0xff
	g2 := (newRGB >> 8) & 0xff
	b2 := newRGB & 0xff
	r := (r1 + r2) / 2
	g := (g1 + g2) / 2
	b := (b1 + b2) / 2
	c := uint32(0xff000000) | uint32(r<<16) | uint32(g<<8) | uint32(b)
	return int32(c)
}

func (l *Engine) syncCauldronState(sess *Session, x, y, z, level int32, st world.CauldronState, eventID int32) {
	if level <= 0 {
		level = 0
		st = world.CauldronState{PotionID: -1, PotionType: -1}
	}
	world.Default.SetCauldronState(x, y, z, st)
	l.applyBlock(sess, x, y, z, blockCauldron, level)
	fx, fy, fz := float32(x)+0.5, float32(y)+0.5, float32(z)+0.5
	pkts := [][]byte{
		packet.BlockEntityData(x, y, z, world.Default.CauldronTileNBT(x, y, z)),
	}
	if eventID != 0 {
		pkts = append(pkts, packet.LevelEvent(eventID, fx, fy, fz, cauldronLiquidARGB(st)))
	}
	l.broadcastNear(fx, fz, 64, pkts...)
}

func (l *Engine) replaceHeldOrAdd(sess *Session, consumeID, consumeDamage int32, replacement item.Stack) bool {
	if sess == nil {
		return false
	}
	heldSlot := sess.HeldSlot()
	inv := sess.inventoryStore()
	if sess.GameMode() == 1 {

		if !replacement.Empty() && (consumeID == 325 && consumeDamage == 0 || consumeID == itemGlassBottle) {
			if heldSlot >= 0 && inv.Slot(heldSlot).Count == 1 {
				inv.Set(heldSlot, replacement)
			} else if !inv.HasID(replacement.ID, 1) {
				inv.Add(replacement)
			}
			l.sendInventoryContent(sess)
			if sess.Conn != nil {
				l.sendPackets(sess, l.heldEquipmentPacket(sess))
				l.broadcastExcept(sess, l.heldEquipmentPacket(sess))
			}
		}
		return true
	}

	if heldSlot < 0 || !inv.ConsumeSlot(heldSlot, consumeID, consumeDamage, 1) {
		l.sendInventoryContent(sess)
		return false
	}
	if !replacement.Empty() {
		if inv.Slot(heldSlot).Empty() {
			inv.Set(heldSlot, replacement)
		} else {
			left := inv.Add(replacement)
			if left > 0 {
				drop := replacement
				drop.Count = left
				px, py, pz := sess.Position()
				l.spawnDroppedItem(drop, px, py+0.5, pz, 0, 0.15, 0, PickupDelayBlock)
			}
		}
	}
	l.sendInventoryContent(sess)
	if sess.Conn != nil {
		l.sendPackets(sess, l.heldEquipmentPacket(sess))
		l.broadcastExcept(sess, l.heldEquipmentPacket(sess))
	}
	return true
}

func (l *Engine) interactCauldron(sess *Session, x, y, z int32) {
	if sess == nil || sess.IsDead() {
		return
	}
	level := world.Default.GetMeta(x, y, z)
	if level < 0 {
		level = 0
	}
	if level > 6 {
		level = 6
	}
	st := world.Default.CauldronStateAt(x, y, z)
	if level == 0 {
		st = world.CauldronState{PotionID: -1, PotionType: -1}
	}
	held := sess.HeldItem()

	if held.ID == 325 && held.Damage == 8 {
		if level > 0 && st.PotionID >= 0 {
			if !l.replaceHeldOrAdd(sess, 325, 8, item.Stack{ID: 325, Damage: 0, Count: 1}) {
				return
			}
			l.syncCauldronState(sess, x, y, z, 0, world.CauldronState{PotionID: -1, PotionType: -1}, levelEventCauldronExplode)
			return
		}
		if level < 6 || st.HasColor {
			if !l.replaceHeldOrAdd(sess, 325, 8, item.Stack{ID: 325, Damage: 0, Count: 1}) {
				return
			}
			l.syncCauldronState(sess, x, y, z, 6, world.CauldronState{PotionID: -1, PotionType: -1}, levelEventCauldronFillWater)
		}
		return
	}

	if held.ID == 325 && held.Damage == 0 && level >= 6 && st.PotionID < 0 {
		if !l.replaceHeldOrAdd(sess, 325, 0, item.Stack{ID: 325, Damage: 8, Count: 1}) {
			return
		}
		l.syncCauldronState(sess, x, y, z, 0, world.CauldronState{PotionID: -1, PotionType: -1}, levelEventCauldronTakeWater)
		return
	}

	if held.ID == itemGlassBottle && level >= 2 {
		next := level - 2
		if st.PotionID >= 0 {
			out := item.Stack{ID: itemIDForPotionType(st.PotionType), Damage: int32(st.PotionID), Count: 1}
			if !l.replaceHeldOrAdd(sess, itemGlassBottle, held.Damage, out) {
				return
			}
			nextSt := st
			if next <= 0 {
				next = 0
				nextSt = world.CauldronState{PotionID: -1, PotionType: -1}
			}
			l.syncCauldronState(sess, x, y, z, next, nextSt, levelEventCauldronTakePotion)
			return
		}
		if !l.replaceHeldOrAdd(sess, itemGlassBottle, held.Damage, item.Stack{ID: itemPotion, Damage: 0, Count: 1}) {
			return
		}
		nextSt := st
		if next <= 0 {
			next = 0
			nextSt = world.CauldronState{PotionID: -1, PotionType: -1}
		}
		l.syncCauldronState(sess, x, y, z, next, nextSt, levelEventCauldronTakeWater)
		return
	}

	if held.ID == itemPotion && held.Damage == 0 {
		if level > 0 && st.PotionID >= 0 {
			if !l.replaceHeldOrAdd(sess, itemPotion, 0, item.Stack{ID: itemGlassBottle, Count: 1}) {
				return
			}
			l.syncCauldronState(sess, x, y, z, 0, world.CauldronState{PotionID: -1, PotionType: -1}, levelEventCauldronExplode)
			return
		}
		if level < 6 {
			if !l.replaceHeldOrAdd(sess, itemPotion, 0, item.Stack{ID: itemGlassBottle, Count: 1}) {
				return
			}
			next := level + 2
			if next > 6 {
				next = 6
			}
			l.syncCauldronState(sess, x, y, z, next, world.CauldronState{PotionID: -1, PotionType: -1}, levelEventCauldronFillWater)
		}
		return
	}

	if pType, isPot := potionTypeForItemID(held.ID); isPot && held.Damage > 0 {
		if level == 0 {
			if !l.replaceHeldOrAdd(sess, held.ID, held.Damage, item.Stack{ID: itemGlassBottle, Count: 1}) {
				return
			}
			newSt := world.CauldronState{PotionID: int16(held.Damage), PotionType: pType}
			l.syncCauldronState(sess, x, y, z, 2, newSt, levelEventCauldronFillPotion)
			return
		}
		if st.PotionID == int16(held.Damage) && st.PotionType == pType {
			if level < 6 {
				if !l.replaceHeldOrAdd(sess, held.ID, held.Damage, item.Stack{ID: itemGlassBottle, Count: 1}) {
					return
				}
				next := level + 2
				if next > 6 {
					next = 6
				}
				l.syncCauldronState(sess, x, y, z, next, st, levelEventCauldronFillPotion)
			}
			return
		}

		if !l.replaceHeldOrAdd(sess, held.ID, held.Damage, item.Stack{ID: itemGlassBottle, Count: 1}) {
			return
		}
		l.syncCauldronState(sess, x, y, z, 0, world.CauldronState{PotionID: -1, PotionType: -1}, levelEventCauldronExplode)
		return
	}

	if held.ID == 351 && held.Damage >= 0 && held.Damage <= 15 && level > 0 && st.PotionID < 0 {
		if sess.GameMode() != 1 && !l.consumeHeldItem(sess, 351, held.Damage, 1) {
			return
		}
		rgb := vanillaDyeRGB[held.Damage]
		c := uint32(0xff000000) | uint32(rgb)
		argb := int32(c)
		if st.HasColor {
			argb = blendCauldronARGB(st.CustomColor, rgb)
		}
		newSt := world.CauldronState{PotionID: -1, PotionType: -1, CustomColor: argb, HasColor: true}
		l.syncCauldronState(sess, x, y, z, level, newSt, levelEventCauldronAddDye)
		return
	}

	if isLeatherArmor(held.ID) && level > 0 && st.PotionID < 0 {
		if st.HasColor {
			updated := held.WithCustomColor(st.CustomColor, true)
			sess.inventoryStore().Set(sess.HeldSlot(), updated)
			l.sendInventorySlot(sess, sess.HeldSlot(), updated)
			next := level - 1
			nextSt := st
			if next <= 0 {
				next = 0
				nextSt = world.CauldronState{PotionID: -1, PotionType: -1}
			}
			l.syncCauldronState(sess, x, y, z, next, nextSt, levelEventCauldronDyeArmor)
			return
		}
		if _, hasColor := held.CustomColor(); hasColor {
			updated := held.WithCustomColor(0, false)
			sess.inventoryStore().Set(sess.HeldSlot(), updated)
			l.sendInventorySlot(sess, sess.HeldSlot(), updated)
			next := level - 1
			if next < 0 {
				next = 0
			}
			l.syncCauldronState(sess, x, y, z, next, world.CauldronState{PotionID: -1, PotionType: -1}, levelEventCauldronCleanArmor)
			return
		}
	}
}

func (l *Engine) tickCauldrons(tick int64) {
	if tick%12 != 0 || l.sessions == nil {
		return
	}
	active := world.Default.ActivePotionCauldrons()
	if len(active) == 0 {
		return
	}
	for _, c := range active {
		if world.Default.GetBlock(c.X, c.Y, c.Z) != blockCauldron {
			world.Default.ClearCauldronState(c.X, c.Y, c.Z)
			continue
		}
		lvl := world.Default.GetMeta(c.X, c.Y, c.Z)
		if lvl <= 0 {
			world.Default.ClearCauldronState(c.X, c.Y, c.Z)
			continue
		}
		px := float32(c.X) + 0.25 + rand.Float32()*0.5
		py := float32(c.Y) + 0.45 + float32(lvl)*0.08
		pz := float32(c.Z) + 0.25 + rand.Float32()*0.5
		color := potionMetaColorARGB(int32(c.PotionID))

		l.broadcastNear(px, pz, 32, packet.LevelEvent(0x4000|27, px, py, pz, color))
	}
}
