//   _____            _             _____
//  / ____|          | |           / ____|
// | |     ___  _ __ | |_ _ __ ___| |     __ _ _ __ _ __ ___
// | |    / _ \| '_ \| __| '__/ _ \ |    / _` | '__| '__/ _ \
// | |___| (_) | | | | |_| | | (_) | |___| (_| | |  | | | (_) |
//  \_____\___/|_| |_|\__|_|  \___/ \_____\__,_|_|  |_|  \___/
// author: vk.com/kamacyta

package inventory

import (
	"sync"

	"ControCarro/item"
)

const (
	PlayerSlots = 36
	ArmorSlots  = 4
)

type Inventory struct {
	mu    sync.RWMutex
	slots [PlayerSlots]item.Stack
	armor [ArmorSlots]item.Stack
}

func New() *Inventory { return &Inventory{} }

func (i *Inventory) Len() int { return PlayerSlots }

func (i *Inventory) Slot(slot int32) item.Stack {
	if slot < 0 || slot >= PlayerSlots {
		return item.Stack{}
	}
	i.mu.RLock()
	defer i.mu.RUnlock()
	return i.slots[slot]
}

func (i *Inventory) Set(slot int32, stack item.Stack) bool {
	if slot < 0 || slot >= PlayerSlots {
		return false
	}
	if stack.ID <= 0 || stack.Count <= 0 {
		stack = item.Stack{}
	}
	i.mu.Lock()
	i.slots[slot] = stack
	i.mu.Unlock()
	return true
}

func (i *Inventory) ArmorSlot(slot int32) item.Stack {
	if slot < 0 || slot >= ArmorSlots {
		return item.Stack{}
	}
	i.mu.RLock()
	defer i.mu.RUnlock()
	return i.armor[slot]
}

func (i *Inventory) SetArmor(slot int32, stack item.Stack) bool {
	if slot < 0 || slot >= ArmorSlots {
		return false
	}
	if !stack.Empty() {
		info, ok := item.ArmorInfoOf(stack.ID)
		if !ok || info.Slot != slot {
			return false
		}
		stack.Count = 1
	}
	i.mu.Lock()
	i.armor[slot] = stack
	i.mu.Unlock()
	return true
}

func (i *Inventory) ArmorSnapshot() [ArmorSlots]item.Stack {
	i.mu.RLock()
	defer i.mu.RUnlock()
	return i.armor
}

func (i *Inventory) LoadArmor(armor [ArmorSlots]item.Stack) {
	i.mu.Lock()
	for slot, stack := range armor {
		if stack.Empty() {
			i.armor[slot] = item.Stack{}
			continue
		}
		info, ok := item.ArmorInfoOf(stack.ID)
		if !ok || info.Slot != int32(slot) {
			i.armor[slot] = item.Stack{}
			continue
		}
		stack.Count = 1
		i.armor[slot] = stack
	}
	i.mu.Unlock()
}

func (i *Inventory) ArmorPoints() int32 {
	i.mu.RLock()
	defer i.mu.RUnlock()
	var points int32
	for _, stack := range i.armor {
		if !stack.Empty() {
			points += item.ArmorPoints(stack.ID)
		}
	}
	return points
}

func (i *Inventory) DamageArmor(amount int32) bool {
	if amount <= 0 {
		return false
	}
	i.mu.Lock()
	defer i.mu.Unlock()
	changed := false
	for slot, stack := range i.armor {
		if stack.Empty() || stack.ID == 444 {
			continue
		}
		max := item.ArmorDurability(stack.ID)
		if max <= 0 {
			continue
		}
		stack.Damage += amount
		changed = true
		if stack.Damage >= max {
			i.armor[slot] = item.Stack{}
		} else {
			i.armor[slot] = stack
		}
	}
	return changed
}

func (i *Inventory) TakeAll() []item.Stack {
	i.mu.Lock()
	defer i.mu.Unlock()
	out := make([]item.Stack, 0, PlayerSlots+ArmorSlots)
	for n, stack := range i.slots {
		if !stack.Empty() {
			out = append(out, stack)
		}
		i.slots[n] = item.Stack{}
	}
	for n, stack := range i.armor {
		if !stack.Empty() {
			out = append(out, stack)
		}
		i.armor[n] = item.Stack{}
	}
	return out
}

func (i *Inventory) Snapshot() [PlayerSlots]item.Stack {
	i.mu.RLock()
	defer i.mu.RUnlock()
	return i.slots
}

func (i *Inventory) Load(slots [PlayerSlots]item.Stack) {
	i.mu.Lock()
	i.slots = slots
	i.mu.Unlock()
}

func (i *Inventory) CanAdd(stack item.Stack) bool {
	if stack.ID <= 0 || stack.Count <= 0 {
		return true
	}

	maxStack := item.MaxStackForDamage(stack.ID, stack.Damage)
	remaining := stack.Count

	i.mu.RLock()
	defer i.mu.RUnlock()

	for _, cur := range i.slots {
		if remaining <= 0 {
			return true
		}
		if cur.ID == stack.ID && cur.Damage == stack.Damage && cur.Tag == stack.Tag && cur.Count > 0 && cur.Count < maxStack {
			remaining -= maxStack - cur.Count
		}
	}
	for _, cur := range i.slots {
		if remaining <= 0 {
			return true
		}
		if cur.ID <= 0 || cur.Count <= 0 {
			remaining -= maxStack
		}
	}

	return remaining <= 0
}

func (i *Inventory) TryAddFull(stack item.Stack) bool {
	if stack.ID <= 0 || stack.Count <= 0 {
		return true
	}

	maxStack := item.MaxStackForDamage(stack.ID, stack.Damage)
	capacity := int64(0)

	i.mu.Lock()
	defer i.mu.Unlock()

	for _, cur := range i.slots {
		if cur.ID == stack.ID && cur.Damage == stack.Damage && cur.Tag == stack.Tag && cur.Count > 0 && cur.Count < maxStack {
			capacity += int64(maxStack - cur.Count)
		} else if cur.ID <= 0 || cur.Count <= 0 {
			capacity += int64(maxStack)
		}
	}
	if capacity < int64(stack.Count) {
		return false
	}
	return i.addLocked(stack) == 0
}

func (i *Inventory) Add(stack item.Stack) int32 {
	if stack.ID <= 0 || stack.Count <= 0 {
		return 0
	}

	i.mu.Lock()
	defer i.mu.Unlock()
	return i.addLocked(stack)
}

func (i *Inventory) addLocked(stack item.Stack) int32 {
	maxStack := item.MaxStackForDamage(stack.ID, stack.Damage)
	remaining := stack.Count

	for slot := range i.slots {
		if remaining <= 0 {
			break
		}
		cur := i.slots[slot]
		if cur.ID != stack.ID || cur.Damage != stack.Damage || cur.Tag != stack.Tag || cur.Count <= 0 || cur.Count >= maxStack {
			continue
		}
		space := maxStack - cur.Count
		add := remaining
		if add > space {
			add = space
		}
		i.slots[slot].Count += add
		remaining -= add
	}

	for slot := range i.slots {
		if remaining <= 0 {
			break
		}
		if i.slots[slot].ID > 0 && i.slots[slot].Count > 0 {
			continue
		}
		add := remaining
		if add > maxStack {
			add = maxStack
		}
		i.slots[slot] = item.Stack{ID: stack.ID, Damage: stack.Damage, Count: add, Tag: stack.Tag}
		remaining -= add
	}

	return remaining
}

func (i *Inventory) Consume(id, damage, count int32) bool {
	if id <= 0 || count <= 0 {
		return false
	}

	i.mu.Lock()
	defer i.mu.Unlock()

	available := int32(0)
	for _, s := range i.slots {
		if s.ID == id && s.Damage == damage && s.Count > 0 {
			available += s.Count
		}
	}
	if available < count {
		return false
	}

	left := count
	for slot := range i.slots {
		if left <= 0 {
			break
		}
		s := i.slots[slot]
		if s.ID != id || s.Damage != damage || s.Count <= 0 {
			continue
		}
		take := left
		if take > s.Count {
			take = s.Count
		}
		s.Count -= take
		left -= take
		if s.Count <= 0 {
			i.slots[slot] = item.Stack{}
		} else {
			i.slots[slot] = s
		}
	}
	return true
}

func (i *Inventory) ConsumeSlot(slot, id, damage, count int32) bool {
	if slot < 0 || slot >= PlayerSlots || id <= 0 || count <= 0 {
		return false
	}

	i.mu.Lock()
	defer i.mu.Unlock()

	cur := i.slots[slot]
	if cur.ID != id || cur.Damage != damage || cur.Count < count {
		return false
	}

	cur.Count -= count
	if cur.Count <= 0 {
		i.slots[slot] = item.Stack{}
	} else {
		i.slots[slot] = cur
	}
	return true
}

func (i *Inventory) Damage(slot int32, amount int32) (after item.Stack, changed, broken bool) {
	if slot < 0 || slot >= PlayerSlots || amount <= 0 {
		return item.Stack{}, false, false
	}

	i.mu.Lock()
	defer i.mu.Unlock()

	cur := i.slots[slot]
	max := item.MaxDurability(cur.ID)
	if max <= 0 || cur.ID <= 0 || cur.Count <= 0 {
		return cur, false, false
	}

	cur.Damage += amount
	if cur.Damage >= max {
		i.slots[slot] = item.Stack{}
		return item.Stack{}, true, true
	}

	i.slots[slot] = cur
	return cur, true, false
}

func (i *Inventory) ConsumeFirst(id, count int32) (item.Stack, bool) {
	if id <= 0 || count <= 0 {
		return item.Stack{}, false
	}
	i.mu.Lock()
	defer i.mu.Unlock()
	available := int32(0)
	first := item.Stack{}
	for _, st := range i.slots {
		if st.ID != id || st.Count <= 0 {
			continue
		}
		if first.Empty() {
			first = st
			first.Count = 1
		}
		available += st.Count
	}
	if available < count || first.Empty() {
		return item.Stack{}, false
	}
	left := count
	for idx := range i.slots {
		if left <= 0 {
			break
		}
		st := i.slots[idx]
		if st.ID != id || st.Count <= 0 {
			continue
		}
		take := left
		if take > st.Count {
			take = st.Count
		}
		st.Count -= take
		left -= take
		if st.Count <= 0 {
			i.slots[idx] = item.Stack{}
		} else {
			i.slots[idx] = st
		}
	}
	return first, true
}

func (i *Inventory) HasID(id, count int32) bool {
	if id <= 0 || count <= 0 {
		return false
	}
	i.mu.RLock()
	defer i.mu.RUnlock()
	var n int32
	for _, st := range i.slots {
		if st.ID == id && st.Count > 0 {
			n += st.Count
			if n >= count {
				return true
			}
		}
	}
	return false
}

func (i *Inventory) EquipIfEmpty(stack item.Stack) bool {
	info, ok := item.ArmorInfoOf(stack.ID)
	if !ok || stack.Empty() || info.Slot < 0 || info.Slot >= ArmorSlots {
		return false
	}
	i.mu.Lock()
	defer i.mu.Unlock()
	if !i.armor[info.Slot].Empty() {
		return false
	}
	stack.Count = 1
	i.armor[info.Slot] = stack
	return true
}
