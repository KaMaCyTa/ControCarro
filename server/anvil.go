//   _____            _             _____
//  / ____|          | |           / ____|
// | |     ___  _ __ | |_ _ __ ___| |     __ _ _ __ _ __ ___
// | |    / _ \| '_ \| __| '__/ _ \ |    / _` | '__| '__/ _ \
// | |___| (_) | | | | |_| | | (_) | |___| (_| | |  | | | (_) |
//  \_____\___/|_| |_|\__|_|  \___/ \_____\__,_|_|  |_|  \___/
// author: vk.com/kamacyta

package server

import (
	"encoding/binary"
	"math/rand"
	"reflect"
	"time"

	"ControCarro/item"
	"ControCarro/logger"
	"ControCarro/packet"
	"ControCarro/world"
)

func anvilOperation(target, material, proposed item.Stack) (item.Stack, int32, int32, bool) {
	if target.Empty() || proposed.Empty() || proposed.ID != target.ID {
		return item.Stack{}, 0, 0, false
	}

	if material.Empty() {
		if proposed.Count != target.Count {
			return item.Stack{}, 0, 0, false
		}
	} else if target.Count != 1 || proposed.Count != 1 {
		return item.Stack{}, 0, 0, false
	}
	result := target
	var cost, consumed int32
	if !material.Empty() {
		if material.ID == item.IDEnchantedBook && material.Count == 1 {
			merged, enchCost, enchChanged := item.CombineEnchantments(target.ID, target.Enchantments(), material.Enchantments())
			if !enchChanged {
				return item.Stack{}, 0, 0, false
			}
			result = result.WithEnchantments(merged)
			consumed, cost = 1, enchCost
		} else {
			max := item.MaxDurability(target.ID)
			if max == 0 {
				if armor, ok := item.ArmorInfoOf(target.ID); ok {
					max = armor.Durability
				}
			}
			if max <= 0 || target.Damage < 0 || target.Damage > max {
				return item.Stack{}, 0, 0, false
			}
			if material.ID == target.ID && material.Count == 1 && material.Damage >= 0 && material.Damage <= max {

				remaining := (max - target.Damage) + (max - material.Damage) + int32(float64(max)*0.12)
				if remaining > max {
					remaining = max
				}
				result.Damage = max - remaining
				merged, enchCost, enchChanged := item.CombineEnchantments(target.ID, target.Enchantments(), material.Enchantments())
				if enchChanged {
					result = result.WithEnchantments(merged)
				}
				if result.Damage >= target.Damage && !enchChanged {
					return item.Stack{}, 0, 0, false
				}
				consumed = 1
				cost = 2 + enchCost
			} else if repairMaterial(target.ID) == material.ID && material.Damage == 0 {

				step := max / 4
				if step < 1 {
					step = 1
				}
				if target.Damage == 0 {
					return item.Stack{}, 0, 0, false
				}
				result.Damage = target.Damage
				for consumed < material.Count && result.Damage > proposed.Damage {
					result.Damage -= step
					if result.Damage < 0 {
						result.Damage = 0
					}
					consumed++
				}
				if result.Damage >= target.Damage || consumed == 0 {
					return item.Stack{}, 0, 0, false
				}
				cost = consumed
			} else {
				return item.Stack{}, 0, 0, false
			}
		}
	}

	diff := proposed.Damage - result.Damage
	if diff < -1 || diff > 1 || proposed.Damage < 0 {
		return item.Stack{}, 0, 0, false
	}
	result.Damage = proposed.Damage
	if proposed.Tag != result.Tag {
		renamed, valid := validAnvilTagDelta(result, proposed)
		if !valid {
			return item.Stack{}, 0, 0, false
		}
		if renamed {
			cost++
		}
		result.Tag = proposed.Tag
	}
	if cost == 0 || cost >= 40 {
		return item.Stack{}, 0, 0, false
	}
	return result, cost, consumed, true
}

func anvilResult(target, material, proposed item.Stack) (item.Stack, int32, bool) {
	result, cost, _, ok := anvilOperation(target, material, proposed)
	return result, cost, ok
}

func repairMaterial(id int32) int32 {
	switch {
	case id >= 268 && id <= 271 || id == 290:
		return 5
	case id >= 272 && id <= 275 || id == 291:
		return 4
	case id >= 256 && id <= 258 || id == 267 || id == 292 || id == 359 || id >= 302 && id <= 309:
		return 265
	case id >= 276 && id <= 279 || id == 293 || id >= 310 && id <= 313:
		return 264
	case id >= 283 && id <= 286 || id == 294 || id >= 314 && id <= 317:
		return 266
	case id >= 298 && id <= 301:
		return 334
	}
	return 0
}

func findLedgerAnvilPair(floating []item.Stack, proposed item.Stack) (target, material, result item.Stack, cost, consumed int32, ok bool) {

	for i := range floating {
		t := floating[i]
		if t.ID != proposed.ID || t.Count < 1 {
			continue
		}
		tOne := t
		tOne.Count = 1
		for j := range floating {
			m := floating[j]
			if i == j {
				if m.Count < 2 {
					continue
				}
				m.Count--
			}
			mCand := m
			if mCand.ID == item.IDEnchantedBook || mCand.ID == tOne.ID {
				mCand.Count = 1
			}
			if res, c, cons, valid := anvilOperation(tOne, mCand, proposed); valid {
				return tOne, mCand, res, c, cons, true
			}
		}
	}

	for i := range floating {
		t := floating[i]
		if t.ID != proposed.ID || t.Count < proposed.Count {
			continue
		}
		tUse := t
		tUse.Count = proposed.Count
		if res, c, cons, valid := anvilOperation(tUse, item.Stack{}, proposed); valid {
			return tUse, item.Stack{}, res, c, cons, true
		}
	}
	return item.Stack{}, item.Stack{}, item.Stack{}, 0, 0, false
}

func (l *Engine) handleAnvilCraft(sess *Session, ev craftingEvent) bool {
	x, y, z, id, active := sess.OpenExtra()
	if !active || id != world.BlockAnvil {
		return false
	}
	if ev.windowID != 255 {
		window, ok := sess.ContainerWindowID()
		if !ok || ev.windowID != window {
			return true
		}
	}
	if world.Default.GetBlock(x, y, z) != world.BlockAnvil || len(ev.output) == 0 {
		return true
	}
	proposed := ev.output[0]
	target, material := sess.anvilSlot(0), sess.anvilSlot(1)

	if !target.Empty() {
		result, cost, consumed, ok := anvilOperation(target, material, proposed)
		if !ok {
			logger.Debug("%s rejected anvil result (slot mode): target=%d:%d material=%d:%d client=%d:%d", sess.Name(), target.ID, target.Damage, material.ID, material.Damage, proposed.ID, proposed.Damage)
			return true
		}
		level, _, _ := sess.XPState()
		if sess.GameMode() != 1 && level < cost {
			return true
		}
		sess.mu.Lock()
		if sess.anvilItems[0] != target || sess.anvilItems[1] != material || !sess.extraOpen || sess.extraID != world.BlockAnvil {
			sess.mu.Unlock()
			return true
		}
		sess.anvilItems[0] = item.Stack{}
		if consumed > 0 {
			sess.anvilItems[1].Count -= consumed
			if sess.anvilItems[1].Count <= 0 {
				sess.anvilItems[1] = item.Stack{}
			}
		}
		sess.mu.Unlock()
		if sess.GameMode() != 1 {
			sess.noteProduced(result)
			lev, progress, _ := sess.spendXPLevels(cost)
			if sess.Conn != nil {
				l.sendPackets(sess, packet.UpdateExperience(sess.EntityID, lev, progress))
			}
			l.processInventoryTransactions(sess, time.Now())
		}
		l.broadcastNear(float32(x)+0.5, float32(z)+0.5, 48,
			packet.PlaySound("random.anvil_use", float32(x)+0.5, float32(y)+0.5, float32(z)+0.5, 1.0, float32(0.9+rand.Float64()*0.1)))
		return true
	}

	if sess.GameMode() == 1 {
		l.broadcastNear(float32(x)+0.5, float32(z)+0.5, 48,
			packet.PlaySound("random.anvil_use", float32(x)+0.5, float32(y)+0.5, float32(z)+0.5, 1.0, float32(0.9+rand.Float64()*0.1)))
		return true
	}
	floating := sess.ledgerStore().SnapshotStacks()
	ftarget, fmat, result, cost, consumed, ok := findLedgerAnvilPair(floating, proposed)
	if !ok {
		logger.Debug("%s rejected anvil result (ledger mode): floating=%d client=%d:%d", sess.Name(), len(floating), proposed.ID, proposed.Damage)
		return true
	}
	level, _, _ := sess.XPState()
	if level < cost {
		return true
	}
	var inputs []item.Stack
	inputs = append(inputs, ftarget)
	if consumed > 0 && !fmat.Empty() {
		usedMat := fmat
		usedMat.Count = consumed
		inputs = append(inputs, usedMat)
	}
	if !sess.ledgerStore().Craft(inputs, result) {
		logger.Debug("%s anvil ledger Craft failed for client=%d:%d", sess.Name(), proposed.ID, proposed.Damage)
		return true
	}
	lev, progress, _ := sess.spendXPLevels(cost)
	if sess.Conn != nil {
		l.sendPackets(sess, packet.UpdateExperience(sess.EntityID, lev, progress))
	}
	l.processInventoryTransactions(sess, time.Now())
	l.broadcastNear(float32(x)+0.5, float32(z)+0.5, 48,
		packet.PlaySound("random.anvil_use", float32(x)+0.5, float32(y)+0.5, float32(z)+0.5, 1.0, float32(0.9+rand.Float64()*0.1)))
	return true
}

func (l *Engine) recordAnvilClose(sess *Session) {
	if sess == nil {
		return
	}
	x, y, z, id, active := sess.OpenExtra()
	if !active || id != world.BlockAnvil {
		return
	}
	sess.mu.Lock()
	sess.lastAnvilClose = time.Now()
	sess.lastAnvilX, sess.lastAnvilY, sess.lastAnvilZ = x, y, z
	sess.mu.Unlock()
}

func (l *Engine) tryAuthorizeAnvilSlot(sess *Session, proposed item.Stack) bool {
	if sess == nil || sess.GameMode() == 1 || proposed.Empty() {
		return false
	}
	ax, ay, az, id, open := sess.OpenExtra()
	if !open || id != world.BlockAnvil {
		sess.mu.Lock()
		recent := !sess.lastAnvilClose.IsZero() && time.Since(sess.lastAnvilClose) <= 800*time.Millisecond
		ax, ay, az = sess.lastAnvilX, sess.lastAnvilY, sess.lastAnvilZ
		sess.mu.Unlock()
		if !recent {
			return false
		}
	}
	if world.Default.GetBlock(ax, ay, az) != world.BlockAnvil {
		return false
	}

	target, material := sess.anvilSlot(0), sess.anvilSlot(1)
	if !target.Empty() {
		result, cost, consumed, ok := anvilOperation(target, material, proposed)
		if !ok {
			return false
		}
		level, _, _ := sess.XPState()
		if level < cost {
			return false
		}
		sess.mu.Lock()
		if sess.anvilItems[0] != target || sess.anvilItems[1] != material {
			sess.mu.Unlock()
			return false
		}
		sess.anvilItems[0] = item.Stack{}
		if consumed > 0 {
			sess.anvilItems[1].Count -= consumed
			if sess.anvilItems[1].Count <= 0 {
				sess.anvilItems[1] = item.Stack{}
			}
		}
		sess.mu.Unlock()
		sess.noteProduced(result)
		lev, progress, _ := sess.spendXPLevels(cost)
		if sess.Conn != nil {
			l.sendPackets(sess, packet.UpdateExperience(sess.EntityID, lev, progress))
		}
		l.broadcastNear(float32(ax)+0.5, float32(az)+0.5, 48,
			packet.PlaySound("random.anvil_use", float32(ax)+0.5, float32(ay)+0.5, float32(az)+0.5, 1.0, float32(0.9+rand.Float64()*0.1)))
		return true
	}

	floating := sess.ledgerStore().SnapshotStacks()
	ftarget, fmat, result, cost, consumed, ok := findLedgerAnvilPair(floating, proposed)
	if !ok {
		return false
	}
	level, _, _ := sess.XPState()
	if level < cost {
		return false
	}
	var inputs []item.Stack
	inputs = append(inputs, ftarget)
	if consumed > 0 && !fmat.Empty() {
		usedMat := fmat
		usedMat.Count = consumed
		inputs = append(inputs, usedMat)
	}
	if !sess.ledgerStore().Craft(inputs, result) {
		return false
	}
	lev, progress, _ := sess.spendXPLevels(cost)
	if sess.Conn != nil {
		l.sendPackets(sess, packet.UpdateExperience(sess.EntityID, lev, progress))
	}
	l.broadcastNear(float32(ax)+0.5, float32(az)+0.5, 48,
		packet.PlaySound("random.anvil_use", float32(ax)+0.5, float32(ay)+0.5, float32(az)+0.5, 1.0, float32(0.9+rand.Float64()*0.1)))
	return true
}

func (l *Engine) returnAnvilInputs(sess *Session) {
	_, _, _, id, active := sess.OpenExtra()
	if !active || id != world.BlockAnvil {
		return
	}
	l.recordAnvilClose(sess)
	sess.mu.Lock()
	items := sess.anvilItems
	sess.anvilItems = [3]item.Stack{}
	x, y, z := sess.extraX, sess.extraY, sess.extraZ
	sess.mu.Unlock()
	for _, st := range items[:2] {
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

type itemTagCursor struct {
	data []byte
	at   int
}

func (r *itemTagCursor) byte() (byte, bool) {
	if r.at >= len(r.data) {
		return 0, false
	}
	v := r.data[r.at]
	r.at++
	return v, true
}
func (r *itemTagCursor) skip(n int) bool {
	if n < 0 || n > len(r.data)-r.at {
		return false
	}
	r.at += n
	return true
}
func (r *itemTagCursor) u16() (uint16, bool) {
	if !r.skip(2) {
		return 0, false
	}
	return binary.LittleEndian.Uint16(r.data[r.at-2 : r.at]), true
}
func (r *itemTagCursor) i32() (int32, bool) {
	if !r.skip(4) {
		return 0, false
	}
	return int32(binary.LittleEndian.Uint32(r.data[r.at-4 : r.at])), true
}
func (r *itemTagCursor) str() (string, bool) {
	n, ok := r.u16()
	if !ok || n > 4096 || !r.skip(int(n)) {
		return "", false
	}
	return string(r.data[r.at-int(n) : r.at]), true
}
func (r *itemTagCursor) compound(depth int) (map[string]interface{}, bool) {
	if depth > 12 {
		return nil, false
	}
	fields := make(map[string]interface{})
	for len(fields) < 128 {
		typ, ok := r.byte()
		if !ok {
			return nil, false
		}
		if typ == 0 {
			return fields, true
		}
		name, ok := r.str()
		if !ok {
			return nil, false
		}
		val, ok := r.payload(typ, depth+1)
		if !ok {
			return nil, false
		}
		if _, has := fields[name]; has {
			return nil, false
		}
		fields[name] = val
	}
	return nil, false
}
func (r *itemTagCursor) payload(typ byte, depth int) (interface{}, bool) {
	if depth > 12 {
		return nil, false
	}
	if typ == 10 {
		return r.compound(depth + 1)
	}
	start := r.at
	switch typ {
	case 1:
		if !r.skip(1) {
			return nil, false
		}
	case 2:
		if !r.skip(2) {
			return nil, false
		}
	case 3, 5:
		if !r.skip(4) {
			return nil, false
		}
	case 4, 6:
		if !r.skip(8) {
			return nil, false
		}
	case 7:
		n, ok := r.i32()
		if !ok || n < 0 || n > 65536 || !r.skip(int(n)) {
			return nil, false
		}
	case 8:
		if _, ok := r.str(); !ok {
			return nil, false
		}
	case 9:
		sub, ok := r.byte()
		if !ok {
			return nil, false
		}
		count, ok := r.i32()
		if !ok || count < 0 || count > 4096 {
			return nil, false
		}
		for i := int32(0); i < count; i++ {
			if _, ok := r.payload(sub, depth+1); !ok {
				return nil, false
			}
		}
	case 11:
		count, ok := r.i32()
		if !ok || count < 0 || count > 8192 || !r.skip(int(count)*4) {
			return nil, false
		}
	case 12:
		count, ok := r.i32()
		if !ok || count < 0 || count > 8192 || !r.skip(int(count)*8) {
			return nil, false
		}
	default:
		return nil, false
	}
	return append([]byte(nil), r.data[start:r.at]...), true
}
func decodeItemTag(data string) (map[string]interface{}, bool) {
	if data == "" {
		return map[string]interface{}{}, true
	}
	r := &itemTagCursor{data: []byte(data)}
	b, ok := r.byte()
	if !ok || b != 10 {
		return nil, false
	}
	if _, ok = r.str(); !ok {
		return nil, false
	}
	tags, ok := r.compound(0)
	return tags, ok && r.at == len(r.data)
}
func validAnvilTagDelta(expected, proposed item.Stack) (renamed, valid bool) {
	before, ok := decodeItemTag(expected.Tag)
	if !ok {
		return false, false
	}
	after, ok := decodeItemTag(proposed.Tag)
	if !ok {
		return false, false
	}

	if !item.SameEnchantmentSet(expected.Enchantments(), proposed.Enchantments()) {
		return false, false
	}
	delete(before, "ench")
	delete(after, "ench")

	oldName := removeDisplayName(before)
	newName := removeDisplayName(after)
	if newName != oldName {
		if newName == "" || len(newName) > 100 {
			return false, false
		}
		renamed = true
	}

	oldPenalty, ok := popRepairCost(before)
	if !ok {
		return false, false
	}
	newPenalty, ok := popRepairCost(after)
	if !ok || newPenalty < oldPenalty || newPenalty > 8192 {
		return false, false
	}
	return renamed, reflect.DeepEqual(before, after)
}

func popRepairCost(tags map[string]interface{}) (int32, bool) {
	v, ok := tags["RepairCost"]
	if !ok {
		return 0, true
	}
	delete(tags, "RepairCost")
	data, ok := v.([]byte)
	if !ok || len(data) != 4 {
		return 0, false
	}
	val := int32(binary.LittleEndian.Uint32(data))
	if val < 0 || val > 8192 {
		return 0, false
	}
	return val, true
}

func removeDisplayName(tags map[string]interface{}) string {
	display, ok := tags["display"].(map[string]interface{})
	if !ok {
		return ""
	}
	name := display["Name"]
	delete(display, "Name")
	if len(display) == 0 {
		delete(tags, "display")
	}
	raw, ok := name.([]byte)
	if !ok || len(raw) == 0 {
		return ""
	}
	r := &itemTagCursor{data: raw}
	s, ok := r.str()
	if !ok || r.at != len(raw) {
		return ""
	}
	return s
}
