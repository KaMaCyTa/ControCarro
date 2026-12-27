//   _____            _             _____
//  / ____|          | |           / ____|
// | |     ___  _ __ | |_ _ __ ___| |     __ _ _ __ _ __ ___
// | |    / _ \| '_ \| __| '__/ _ \ |    / _` | '__| '__/ _ \
// | |___| (_) | | | | |_| | | (_) | |___| (_| | |  | | | (_) |
//  \_____\___/|_| |_|\__|_|  \___/ \_____\__,_|_|  |_|  \___/
// author: vk.com/kamacyta

package world

import (
	"container/heap"
	"sync"
)

type ScheduledKind uint8

const (
	ScheduledFluid ScheduledKind = iota + 1
	ScheduledBlockRelease
	ScheduledFire
	ScheduledRedstone
)

type ScheduledTick struct {
	Kind ScheduledKind
	Pos  [3]int32
	Data int32
	Due  int64
}

type scheduleKey struct {
	kind ScheduledKind
	pos  [3]int32
}

type scheduledItem struct {
	tick ScheduledTick
	seq  uint64
	idx  int
}

type tickHeap []*scheduledItem

func (h tickHeap) Len() int { return len(h) }
func (h tickHeap) Less(i, j int) bool {
	if h[i].tick.Due == h[j].tick.Due {
		return h[i].seq < h[j].seq
	}
	return h[i].tick.Due < h[j].tick.Due
}
func (h tickHeap) Swap(i, j int) { h[i], h[j] = h[j], h[i]; h[i].idx = i; h[j].idx = j }
func (h *tickHeap) Push(x interface{}) {
	it := x.(*scheduledItem)
	it.idx = len(*h)
	*h = append(*h, it)
}
func (h *tickHeap) Pop() interface{} {
	old := *h
	n := len(old)
	it := old[n-1]
	old[n-1] = nil
	it.idx = -1
	*h = old[:n-1]
	return it
}

type TickScheduler struct {
	mu      sync.Mutex
	current int64
	seq     uint64
	items   tickHeap
	live    map[scheduleKey]*scheduledItem
}

func NewTickScheduler() *TickScheduler {
	s := &TickScheduler{live: make(map[scheduleKey]*scheduledItem)}
	heap.Init(&s.items)
	return s
}

func (s *TickScheduler) Current() int64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.current
}

func (s *TickScheduler) Schedule(kind ScheduledKind, pos [3]int32, data int32, delay int64) {
	if delay < 0 {
		delay = 0
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	key := scheduleKey{kind: kind, pos: pos}
	due := s.current + delay
	if old, ok := s.live[key]; ok {
		if old.tick.Due <= due {

			old.tick.Data = data
			return
		}
		old.tick.Due = due
		old.tick.Data = data
		heap.Fix(&s.items, old.idx)
		return
	}

	s.seq++
	it := &scheduledItem{tick: ScheduledTick{Kind: kind, Pos: pos, Data: data, Due: due}, seq: s.seq}
	s.live[key] = it
	heap.Push(&s.items, it)
}

func (s *TickScheduler) Cancel(kind ScheduledKind, pos [3]int32) {
	s.mu.Lock()
	defer s.mu.Unlock()
	key := scheduleKey{kind: kind, pos: pos}
	if it, ok := s.live[key]; ok {
		heap.Remove(&s.items, it.idx)
		delete(s.live, key)
	}
}

func (s *TickScheduler) Advance(limit int) []ScheduledTick {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.current++

	out := make([]ScheduledTick, 0, 16)
	for s.items.Len() > 0 {
		if limit > 0 && len(out) >= limit {
			break
		}
		it := s.items[0]
		if it.tick.Due > s.current {
			break
		}
		heap.Pop(&s.items)
		delete(s.live, scheduleKey{kind: it.tick.Kind, pos: it.tick.Pos})
		out = append(out, it.tick)
	}
	return out
}

func (s *TickScheduler) Pending() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.live)
}
