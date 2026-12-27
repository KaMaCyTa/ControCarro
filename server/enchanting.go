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
	"reflect"
	"time"

	"ControCarro/combat"
	"ControCarro/item"
	"ControCarro/logger"
	"ControCarro/mobs"
	"ControCarro/packet"
	"ControCarro/world"
)

const blockEnchantingTable int32 = 116

func countEnchantBookshelves(x, y, z int32) int32 {
	var count int32
	for dx := int32(-2); dx <= 2; dx++ {
		for dz := int32(-2); dz <= 2; dz++ {
			if dx != -2 && dx != 2 && dz != -2 && dz != 2 {
				continue
			}
			midX, midZ := x+dx/2, z+dz/2
			for dy := int32(0); dy <= 1; dy++ {
				if world.Default.GetBlock(x+dx, y+dy, z+dz) != 47 {
					continue
				}
				if world.Default.GetBlock(midX, y+dy, midZ) == 0 {
					count++
					if count >= 15 {
						return 15
					}
				}
			}
		}
	}
	return count
}

func (l *Engine) openEnchantingTable(sess *Session, x, y, z int32) {
	l.openExtra(sess, x, y, z, blockEnchantingTable)
}

func (s *Session) enchantSnapshot() []item.Stack {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]item.Stack(nil), s.enchantItems[:]...)
}

func (s *Session) enchantSlot(slot int32) item.Stack {
	if slot < 0 || slot >= 2 {
		return item.Stack{}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.enchantItems[slot]
}

func (s *Session) setEnchantSlot(slot int32, stack item.Stack) {
	if slot < 0 || slot >= 2 {
		return
	}
	s.mu.Lock()
	s.enchantItems[slot] = stack
	s.mu.Unlock()
}

func (l *Engine) recordEnchantClose(sess *Session) {
	if sess == nil {
		return
	}
	x, y, z, id, active := sess.OpenExtra()
	if !active || id != blockEnchantingTable {
		return
	}
	sess.mu.Lock()
	sess.lastEnchantClose = time.Now()
	sess.lastEnchantX, sess.lastEnchantY, sess.lastEnchantZ = x, y, z
	sess.mu.Unlock()
}

func (l *Engine) returnEnchantInputs(sess *Session) {
	_, _, _, id, active := sess.OpenExtra()
	if !active || id != blockEnchantingTable {
		return
	}
	l.recordEnchantClose(sess)
	sess.mu.Lock()
	items := sess.enchantItems
	sess.enchantItems = [2]item.Stack{}
	x, y, z := sess.extraX, sess.extraY, sess.extraZ
	sess.mu.Unlock()
	for _, st := range items {
		if st.Empty() {
			continue
		}
		left := l.addItemToInventory(sess, st)
		if left > 0 {
			st.Count = left
			l.spawnDroppedItem(st, float32(x)+.5, float32(y)+.6, float32(z)+.5, 0, .15, 0, PickupDelayBlock)
		}
	}
}

func validEnchantingTableResult(base, proposed item.Stack) bool {
	if base.Empty() || proposed.Empty() || base.Count != 1 || proposed.Count != 1 {
		return false
	}
	if len(base.Enchantments()) > 0 {
		return false
	}
	if proposed.ID == item.IDEnchantedBook {
		if base.ID != 340 {
			return false
		}
	} else {
		if base.ID != proposed.ID || base.Damage != proposed.Damage {
			return false
		}
	}
	enchs := proposed.Enchantments()
	if len(enchs) == 0 || len(enchs) > 8 {
		return false
	}
	seen := make(map[int16]bool, len(enchs))
	for _, e := range enchs {
		spec, ok := item.EnchantmentInfo(e.ID)
		if !ok || e.Level <= 0 || e.Level > spec.MaxLevel || e.ID == item.EnchMending || e.ID == item.EnchFrostWalker {
			return false
		}
		if !item.EnchantmentAppliesTo(proposed.ID, e.ID) {
			return false
		}
		for prev := range seen {
			if prev == e.ID || !item.EnchantmentsCompatible(prev, e.ID) {
				return false
			}
		}
		seen[e.ID] = true
	}
	return sameNonEnchTags(base.Tag, proposed.Tag)
}

func sameNonEnchTags(baseTag, newTag string) bool {
	before, ok := decodeItemTag(baseTag)
	if !ok {
		return false
	}
	after, ok := decodeItemTag(newTag)
	if !ok {
		return false
	}
	delete(before, "ench")
	delete(after, "ench")
	return reflect.DeepEqual(before, after)
}

func (l *Engine) tryAuthorizeEnchantingSlot(sess *Session, proposed item.Stack) bool {
	if sess == nil || sess.GameMode() == 1 || proposed.Empty() || proposed.Count != 1 {
		return false
	}
	if len(proposed.Enchantments()) == 0 {
		return false
	}
	ex, ey, ez, id, open := sess.OpenExtra()
	if !open || id != blockEnchantingTable {
		sess.mu.Lock()
		recent := !sess.lastEnchantClose.IsZero() && time.Since(sess.lastEnchantClose) <= 600*time.Millisecond
		ex, ey, ez = sess.lastEnchantX, sess.lastEnchantY, sess.lastEnchantZ
		sess.mu.Unlock()
		if !recent {
			return false
		}
	}
	if world.Default.GetBlock(ex, ey, ez) != blockEnchantingTable {
		return false
	}

	level, _, _ := sess.XPState()
	if level < 1 {
		return false
	}

	lapisInSlot := sess.enchantSlot(1)
	hasSlotLapis := !lapisInSlot.Empty() && lapisInSlot.ID == 351 && lapisInSlot.Damage == 4 && lapisInSlot.Count >= 1
	hasLedgerLapis := sess.ledgerStore().Count(351, 4) >= 1
	if !hasSlotLapis && !hasLedgerLapis {
		return false
	}

	fromSlot := false
	var base item.Stack
	if s0 := sess.enchantSlot(0); validEnchantingTableResult(s0, proposed) {
		base = s0
		fromSlot = true
	} else {
		for _, cand := range sess.ledgerStore().SnapshotStacks() {
			one := cand
			one.Count = 1
			if validEnchantingTableResult(one, proposed) {
				base = one
				break
			}
		}
	}
	if base.Empty() {
		return false
	}

	if fromSlot {
		sess.setEnchantSlot(0, item.Stack{})
	} else if !sess.ledgerStore().Consume(base) {
		return false
	}
	if hasSlotLapis {
		lapisInSlot.Count--
		if lapisInSlot.Count <= 0 {
			lapisInSlot = item.Stack{}
		}
		sess.setEnchantSlot(1, lapisInSlot)
	} else if !sess.ledgerStore().Consume(item.Stack{ID: 351, Damage: 4, Count: 1}) {

		if fromSlot {
			sess.setEnchantSlot(0, base)
		} else {
			sess.ledgerStore().Produce(base)
		}
		return false
	}

	sess.spendXPLevels(1)
	sess.mu.Lock()
	sess.enchantExtraLapisMax += 2
	sess.mu.Unlock()
	sess.ledgerStore().Produce(proposed)
	logger.Debug("%s enchanted id=%d (%d enchants) in survival", sess.Name(), proposed.ID, len(proposed.Enchantments()))
	return true
}

func (l *Engine) settleEnchantingLapis(sess *Session) {
	if sess == nil || sess.GameMode() == 1 {
		return
	}
	sess.mu.Lock()
	budget := sess.enchantExtraLapisMax
	sess.enchantExtraLapisMax = 0
	sess.mu.Unlock()
	if budget <= 0 {
		return
	}
	extra := sess.ledgerStore().ConsumeUpTo(351, 4, budget)
	if extra > 0 {
		sess.spendXPLevels(extra)
	}
	lev, _, progress := sess.XPState()
	if sess.Conn != nil {
		l.sendPackets(sess, packet.UpdateExperience(sess.EntityID, lev, progress))
	}
}

func countInventoryItem(sess *Session, id, damage int32) int32 {
	if sess == nil || sess.inventoryStore() == nil {
		return 0
	}
	inv := sess.inventoryStore()
	var total int32
	for slot := int32(0); slot < int32(inv.Len()); slot++ {
		st := inv.Slot(slot)
		if !st.Empty() && st.ID == id && (damage < 0 || st.Damage == damage) {
			total += st.Count
		}
	}
	return total
}

func (l *Engine) consumeInventoryItem(sess *Session, id, damage, count int32) bool {
	if sess == nil || count <= 0 {
		return false
	}
	inv := sess.inventoryStore()
	left := count
	for slot := int32(0); slot < int32(inv.Len()) && left > 0; slot++ {
		st := inv.Slot(slot)
		if st.Empty() || st.ID != id || st.Damage != damage {
			continue
		}
		take := st.Count
		if take > left {
			take = left
		}
		if inv.ConsumeSlot(slot, id, damage, take) {
			left -= take
		}
	}
	return left == 0
}

func itoa32(v int32) string {
	if v == 0 {
		return "0"
	}
	neg := v < 0
	if neg {
		v = -v
	}
	var buf [12]byte
	i := len(buf)
	for v > 0 {
		i--
		buf[i] = byte('0' + v%10)
		v /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}

func meleeDamageWithModifiers(sess *Session, held item.Stack, base float32, targetMob *mobs.Mob) (damage float32, isCrit bool) {
	damage = base
	if damage <= 0 {
		damage = 1
	}

	if sharp := held.EnchantmentLevel(item.EnchSharpness); sharp > 0 {
		damage += float32(sharp) * 1.25
	}
	if targetMob != nil {
		if smite := held.EnchantmentLevel(item.EnchSmite); smite > 0 && (targetMob.Type == mobs.Zombie || targetMob.Type == mobs.Skeleton) {
			damage += float32(smite) * 2.5
		}
		if bane := held.EnchantmentLevel(item.EnchBaneOfArthropods); bane > 0 && targetMob.Type == mobs.Spider {
			damage += float32(bane) * 2.5
		}
	}

	if sess != nil {
		if amp, ok := sess.effectAmplifier(effectStrength); ok {
			damage += float32(amp+1) * 3.0
		}
		if amp, ok := sess.effectAmplifier(effectWeakness); ok {
			damage -= float32(amp+1) * 1.5
			if damage < 0.5 {
				damage = 0.5
			}
		}

		if isPlayerCriticalHit(sess) {
			damage *= 1.5
			isCrit = true
		}
	}
	return damage, isCrit
}

func isPlayerCriticalHit(sess *Session) bool {
	if sess == nil || sess.Sprinting() || sess.hasEffect(effectBlindness) {
		return false
	}
	onGround, _ := sess.movementState()
	if onGround {
		return false
	}
	_, vy, _ := sess.Motion()
	if vy >= -0.02 {
		return false
	}
	x, y, z := sess.Position()
	w := world.Default
	if mw, ok := world.Worlds.Get(sess.WorldName()); ok && mw != nil && mw.World != nil {
		w = mw.World
	}
	water, _, _ := world.EnvironmentalContactsInWorld(w, x, y, z, playerHalfWidth*2, playerHeight)
	if water || playerTouchesClimbable(x, y, z) {
		return false
	}
	return true
}

func armorEnchantReduction(sess *Session, cause combat.Cause) float32 {
	if sess == nil || cause == combat.CauseVoid || cause == combat.CauseSuicide || cause == combat.CauseStarvation {
		return 0
	}
	inv := sess.inventoryStore()
	if inv == nil {
		return 0
	}
	var epf int32
	for slot := int32(0); slot < 4; slot++ {
		st := inv.ArmorSlot(slot)
		if st.Empty() {
			continue
		}
		if p := st.EnchantmentLevel(item.EnchProtection); p > 0 {
			epf += int32(p)
		}
		switch cause {
		case combat.CauseFire, combat.CauseFireTick, combat.CauseLava:
			if fp := st.EnchantmentLevel(item.EnchFireProtection); fp > 0 {
				epf += int32(fp) * 2
			}
		case combat.CauseFall:
			if ff := st.EnchantmentLevel(item.EnchFeatherFalling); ff > 0 {
				epf += int32(ff) * 3
			}
		case combat.CauseProjectile:
			if pp := st.EnchantmentLevel(item.EnchProjectileProtection); pp > 0 {
				epf += int32(pp) * 2
			}
		case combat.CauseGeneric:
			if bp := st.EnchantmentLevel(item.EnchBlastProtection); bp > 0 {
				epf += int32(bp) * 2
			}
		}
	}
	if epf <= 0 {
		return 0
	}
	if epf > 20 {
		epf = 20
	}
	return float32(epf) * 0.04
}

func thornsReflectDamage(sess *Session) float32 {
	if sess == nil {
		return 0
	}
	inv := sess.inventoryStore()
	if inv == nil {
		return 0
	}
	var maxLvl int16
	for slot := int32(0); slot < 4; slot++ {
		if lvl := inv.ArmorSlot(slot).EnchantmentLevel(item.EnchThorns); lvl > maxLvl {
			maxLvl = lvl
		}
	}
	if maxLvl <= 0 {
		return 0
	}
	if rand.Float32() < float32(maxLvl)*0.15 {
		return float32(1 + rand.Intn(4))
	}
	return 0
}

func armorRespirationLevel(sess *Session) int16 {
	if sess == nil || sess.inventoryStore() == nil {
		return 0
	}
	return sess.inventoryStore().ArmorSlot(0).EnchantmentLevel(item.EnchRespiration)
}

func (l *Engine) playerBreakTicks(sess *Session, blockID int32, held item.Stack) int32 {
	hasteAmp := int32(-1)
	fatigueAmp := int32(-1)
	if sess != nil {
		if amp, ok := sess.effectAmplifier(effectHaste); ok {
			hasteAmp = amp
		}
		if amp, ok := sess.effectAmplifier(effectMiningFatigue); ok {
			fatigueAmp = amp
		}
	}
	return item.BreakTicksWithModifiers(blockID, held, hasteAmp, fatigueAmp)
}

func (l *Engine) damageArmorWithUnbreaking(sess *Session, amount int32) {
	if sess == nil || amount <= 0 {
		return
	}
	inv := sess.inventoryStore()
	if inv == nil {
		return
	}
	changed := false
	for slot := int32(0); slot < 4; slot++ {
		st := inv.ArmorSlot(slot)
		if st.Empty() {
			continue
		}
		maxDur := item.ArmorDurability(st.ID)
		if maxDur <= 0 {
			continue
		}
		if !item.UnbreakingConsumesDurability(st, true, nil) {
			continue
		}
		st.Damage += amount
		if st.Damage >= maxDur {
			st = item.Stack{}
		}
		inv.SetArmor(slot, st)
		changed = true
	}
	if changed {
		l.sendArmorContent(sess)
	}
}
