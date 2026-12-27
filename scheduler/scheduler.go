//   _____            _             _____
//  / ____|          | |           / ____|
// | |     ___  _ __ | |_ _ __ ___| |     __ _ _ __ _ __ ___
// | |    / _ \| '_ \| __| '__/ _ \ |    / _` | '__| '__/ _ \
// | |___| (_) | | | | |_| | | (_) | |___| (_| | |  | | | (_) |
//  \_____\___/|_| |_|\__|_|  \___/ \_____\__,_|_|  |_|  \___/
// author: vk.com/kamacyta

package scheduler

import "sync"

type TaskID uint64

type scheduledTask struct {
	id        TaskID
	due       int64
	interval  int64
	fn        func()
	cancelled bool
}

type Scheduler struct {
	mu      sync.Mutex
	tick    int64
	nextID  TaskID
	tasks   map[TaskID]*scheduledTask
	onPanic func(interface{})
}

func NewScheduler() *Scheduler { return &Scheduler{tasks: make(map[TaskID]*scheduledTask)} }

func (s *Scheduler) SetPanicHandler(fn func(interface{})) {
	s.mu.Lock()
	s.onPanic = fn
	s.mu.Unlock()
}

func (s *Scheduler) After(delayTicks int64, fn func()) TaskID {
	return s.add(delayTicks, 0, fn)
}

func (s *Scheduler) Every(intervalTicks int64, fn func()) TaskID {
	if intervalTicks < 1 {
		intervalTicks = 1
	}
	return s.add(intervalTicks, intervalTicks, fn)
}

func (s *Scheduler) add(delay, interval int64, fn func()) TaskID {
	if fn == nil {
		return 0
	}
	if delay < 0 {
		delay = 0
	}
	s.mu.Lock()
	s.nextID++
	id := s.nextID
	s.tasks[id] = &scheduledTask{id: id, due: s.tick + delay, interval: interval, fn: fn}
	s.mu.Unlock()
	return id
}

func (s *Scheduler) Cancel(id TaskID) {
	if id == 0 {
		return
	}
	s.mu.Lock()
	delete(s.tasks, id)
	s.mu.Unlock()
}

func (s *Scheduler) Tick() {
	s.mu.Lock()
	s.tick++
	now := s.tick
	var due []*scheduledTask
	for id, task := range s.tasks {
		if task.due > now {
			continue
		}
		due = append(due, task)
		if task.interval > 0 {
			task.due = now + task.interval
		} else {
			delete(s.tasks, id)
		}
	}
	panicHandler := s.onPanic
	s.mu.Unlock()

	for _, task := range due {
		func() {
			defer func() {
				if r := recover(); r != nil && panicHandler != nil {
					panicHandler(r)
				}
			}()
			task.fn()
		}()
	}
}

func (s *Scheduler) CurrentTick() int64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.tick
}
