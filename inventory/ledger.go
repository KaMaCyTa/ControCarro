//   _____            _             _____
//  / ____|          | |           / ____|
// | |     ___  _ __ | |_ _ __ ___| |     __ _ _ __ _ __ ___
// | |    / _ \| '_ \| __| '__/ _ \ |    / _` | '__| '__/ _ \
// | |___| (_) | | | | |_| | | (_) | |___| (_| | |  | | | (_) |
//  \_____\___/|_| |_|\__|_|  \___/ \_____\__,_|_|  |_|  \___/
// author: vk.com/kamacyta

package inventory

import (
	"sort"
	"sync"

	"ControCarro/item"
)

type Key [2]int32

type taggedKey struct {
	ID, Damage int32
	Tag        string
}

func keyOf(s item.Stack) taggedKey { return taggedKey{s.ID, s.Damage, s.Tag} }

type Ledger struct {
	mu      sync.Mutex
	balance map[taggedKey]int32
}

func NewLedger() *Ledger {
	return &Ledger{balance: make(map[taggedKey]int32)}
}

func sameKind(a, b item.Stack) bool {
	return !a.Empty() && !b.Empty() && a.ID == b.ID && a.Damage == b.Damage && a.Tag == b.Tag
}

func addTo(balance map[taggedKey]int32, stack item.Stack) {
	if stack.Empty() {
		return
	}
	balance[keyOf(stack)] += stack.Count
}

func takeFrom(balance map[taggedKey]int32, stack item.Stack) bool {
	if stack.Empty() {
		return true
	}
	key := keyOf(stack)
	if balance[key] < stack.Count {
		return false
	}
	balance[key] -= stack.Count
	if balance[key] == 0 {
		delete(balance, key)
	}
	return true
}

func takeAnyDamageFrom(balance map[taggedKey]int32, id, count int32) bool {
	if id <= 0 || count <= 0 {
		return false
	}
	available := int32(0)
	for key, have := range balance {
		if key.ID == id && have > 0 {
			available += have
		}
	}
	if available < count {
		return false
	}
	left := count
	for key, have := range balance {
		if left <= 0 {
			break
		}
		if key.ID != id || have <= 0 {
			continue
		}
		used := have
		if used > left {
			used = left
		}
		have -= used
		left -= used
		if have == 0 {
			delete(balance, key)
		} else {
			balance[key] = have
		}
	}
	return true
}

func cloneBalance(src map[taggedKey]int32) map[taggedKey]int32 {
	out := make(map[taggedKey]int32, len(src))
	for key, count := range src {
		out[key] = count
	}
	return out
}

func (l *Ledger) ApplyShift(before, after item.Stack) bool {
	l.mu.Lock()
	defer l.mu.Unlock()

	next := cloneBalance(l.balance)

	if sameKind(before, after) {
		delta := after.Count - before.Count
		if delta > 0 {
			if !takeFrom(next, item.Stack{ID: after.ID, Damage: after.Damage, Count: delta, Tag: after.Tag}) {
				return false
			}
		} else if delta < 0 {
			addTo(next, item.Stack{ID: before.ID, Damage: before.Damage, Count: -delta, Tag: before.Tag})
		}
	} else {
		addTo(next, before)
		if !takeFrom(next, after) {
			return false
		}
	}

	l.balance = next
	return true
}

func (l *Ledger) ApplyShiftDamageable(before, after item.Stack) (item.Stack, bool) {
	if l.ApplyShift(before, after) {
		return after, true
	}
	if after.Empty() || after.Count != 1 {
		return item.Stack{}, false
	}
	if item.MaxDurability(after.ID) <= 0 && item.ArmorDurability(after.ID) <= 0 {
		return item.Stack{}, false
	}

	l.mu.Lock()
	defer l.mu.Unlock()

	next := cloneBalance(l.balance)
	addTo(next, before)

	bestFound := false
	var bestKey taggedKey
	bestDiff := int32(0)
	for key, count := range next {
		if count <= 0 || key.ID != after.ID || key.Tag != after.Tag {
			continue
		}
		diff := key.Damage - after.Damage
		if diff < 0 {
			diff = -diff
		}
		if !bestFound || diff < bestDiff || (diff == bestDiff && key.Damage > bestKey.Damage) {
			bestFound = true
			bestKey = key
			bestDiff = diff
		}
	}
	if !bestFound {
		return item.Stack{}, false
	}
	resolved := item.Stack{ID: bestKey.ID, Damage: bestKey.Damage, Count: 1, Tag: bestKey.Tag}
	if !takeFrom(next, resolved) {
		return item.Stack{}, false
	}
	l.balance = next
	return resolved, true
}

func (l *Ledger) HasItems() bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	for _, count := range l.balance {
		if count > 0 {
			return true
		}
	}
	return false
}

func (l *Ledger) Produce(stack item.Stack) {
	if stack.Empty() {
		return
	}
	l.mu.Lock()
	addTo(l.balance, stack)
	l.mu.Unlock()
}

func (l *Ledger) Consume(stack item.Stack) bool {
	if stack.Empty() {
		return false
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	return takeFrom(l.balance, stack)
}

func (l *Ledger) ConsumeAnyDamage(id, count int32) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	return takeAnyDamageFrom(l.balance, id, count)
}

func (l *Ledger) Craft(consumed []item.Stack, result item.Stack) bool {
	if result.Empty() {
		return false
	}
	l.mu.Lock()
	defer l.mu.Unlock()

	next := cloneBalance(l.balance)
	for _, stack := range consumed {
		if stack.Empty() {
			continue
		}
		if stack.Damage < 0 {
			if !takeAnyDamageFrom(next, stack.ID, stack.Count) {
				return false
			}
		} else if !takeFrom(next, stack) {
			return false
		}
	}
	addTo(next, result)
	l.balance = next
	return true
}

func (l *Ledger) Count(id, damage int32) int32 {
	l.mu.Lock()
	defer l.mu.Unlock()
	var n int32
	for k, v := range l.balance {
		if k.ID == id && k.Damage == damage {
			n += v
		}
	}
	return n
}

func (l *Ledger) SnapshotStacks() []item.Stack {
	l.mu.Lock()
	defer l.mu.Unlock()
	if len(l.balance) == 0 {
		return nil
	}
	out := make([]item.Stack, 0, len(l.balance))
	for key, count := range l.balance {
		if count > 0 {
			out = append(out, item.Stack{ID: key.ID, Damage: key.Damage, Tag: key.Tag, Count: count})
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].ID != out[j].ID {
			return out[i].ID < out[j].ID
		}
		if out[i].Damage != out[j].Damage {
			return out[i].Damage < out[j].Damage
		}
		return out[i].Tag < out[j].Tag
	})
	return out
}

func (l *Ledger) ConsumeUpTo(id, damage, max int32) int32 {
	if id <= 0 || max <= 0 {
		return 0
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	var taken int32
	for key, have := range l.balance {
		if taken >= max {
			break
		}
		if key.ID != id || key.Damage != damage || have <= 0 {
			continue
		}
		use := have
		if use > max-taken {
			use = max - taken
		}
		have -= use
		taken += use
		if have == 0 {
			delete(l.balance, key)
		} else {
			l.balance[key] = have
		}
	}
	return taken
}

func (l *Ledger) DrainStacks() []item.Stack {
	l.mu.Lock()
	defer l.mu.Unlock()
	var out []item.Stack
	for key, count := range l.balance {
		if count > 0 {
			out = append(out, item.Stack{ID: key.ID, Damage: key.Damage, Tag: key.Tag, Count: count})
		}
	}
	l.balance = make(map[taggedKey]int32)
	return out
}

func (l *Ledger) DrainPositive() map[Key]int32 {
	out := map[Key]int32{}
	for _, stack := range l.DrainStacks() {
		out[Key{stack.ID, stack.Damage}] += stack.Count
	}
	return out
}

func (l *Ledger) Clear() {
	l.mu.Lock()
	l.balance = make(map[taggedKey]int32)
	l.mu.Unlock()
}
