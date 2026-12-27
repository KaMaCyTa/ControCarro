//   _____            _             _____
//  / ____|          | |           / ____|
// | |     ___  _ __ | |_ _ __ ___| |     __ _ _ __ _ __ ___
// | |    / _ \| '_ \| __| '__/ _ \ |    / _` | '__| '__/ _ \
// | |___| (_) | | | | |_| | | (_) | |___| (_| | |  | | | (_) |
//  \_____\___/|_| |_|\__|_|  \___/ \_____\__,_|_|  |_|  \___/
// author: vk.com/kamacyta

package server

import (
	"fmt"
	"sort"
	"sync"
	"sync/atomic"
	"time"
)

type timingsBucket struct {
	count   int64
	totalNs int64
	maxNs   int64
}

type timingsProfiler struct {
	enabled int32

	mu        sync.Mutex
	startedAt time.Time
	ticks     int64
	totalNs   int64
	maxNs     int64
	sections  map[string]*timingsBucket
}

func newTimingsProfiler() *timingsProfiler {
	return &timingsProfiler{
		sections: make(map[string]*timingsBucket),
	}
}

func (p *timingsProfiler) Enabled() bool {
	return p != nil && atomic.LoadInt32(&p.enabled) != 0
}

func (p *timingsProfiler) SetEnabled(on bool) {
	if p == nil {
		return
	}
	if on {
		p.mu.Lock()
		if atomic.LoadInt32(&p.enabled) == 0 {
			p.startedAt = time.Now()
		}
		p.mu.Unlock()
		atomic.StoreInt32(&p.enabled, 1)
		return
	}
	atomic.StoreInt32(&p.enabled, 0)
}

func (p *timingsProfiler) Reset() {
	if p == nil {
		return
	}
	p.mu.Lock()
	p.startedAt = time.Now()
	p.ticks = 0
	p.totalNs = 0
	p.maxNs = 0
	p.sections = make(map[string]*timingsBucket)
	p.mu.Unlock()
}

func (p *timingsProfiler) recordTick(d time.Duration) {
	if !p.Enabled() {
		return
	}
	ns := d.Nanoseconds()
	p.mu.Lock()
	p.ticks++
	p.totalNs += ns
	if ns > p.maxNs {
		p.maxNs = ns
	}
	p.mu.Unlock()
}

func (p *timingsProfiler) recordSection(name string, d time.Duration) {
	if !p.Enabled() {
		return
	}
	ns := d.Nanoseconds()
	p.mu.Lock()
	b := p.sections[name]
	if b == nil {
		b = &timingsBucket{}
		p.sections[name] = b
	}
	b.count++
	b.totalNs += ns
	if ns > b.maxNs {
		b.maxNs = ns
	}
	p.mu.Unlock()
}

func (p *timingsProfiler) Report() []string {
	if p == nil {
		return nil
	}
	p.mu.Lock()
	defer p.mu.Unlock()

	elapsed := time.Duration(0)
	if !p.startedAt.IsZero() {
		elapsed = time.Since(p.startedAt).Truncate(time.Second)
	}
	avgMs := 0.0
	if p.ticks > 0 {
		avgMs = float64(p.totalNs) / float64(p.ticks) / 1e6
	}
	maxMs := float64(p.maxNs) / 1e6
	state := "OFF"
	if atomic.LoadInt32(&p.enabled) != 0 {
		state = "ON"
	}

	lines := []string{
		fmt.Sprintf("§8§m-----§r §a§lControCarro Timings §7[%s] §8§m-----", state),
		fmt.Sprintf("§eWindow: §f%s §7| §eTicks: §f%d §7| §eAvg: §f%.2f ms §7| §eMax: §f%.2f ms", elapsed, p.ticks, avgMs, maxMs),
	}

	type row struct {
		name  string
		avgMs float64
		maxMs float64
		pct   float64
		count int64
	}
	rows := make([]row, 0, len(p.sections))
	for k, b := range p.sections {
		var sAvg, pct float64
		if b.count > 0 {
			sAvg = float64(b.totalNs) / float64(b.count) / 1e6
		}
		if p.totalNs > 0 {
			pct = float64(b.totalNs) * 100 / float64(p.totalNs)
		}
		rows = append(rows, row{name: k, avgMs: sAvg, maxMs: float64(b.maxNs) / 1e6, pct: pct, count: b.count})
	}
	sort.Slice(rows, func(i, j int) bool { return rows[i].pct > rows[j].pct })
	for _, r := range rows {
		lines = append(lines, fmt.Sprintf("§7- §b%-12s §favg=%.2fms §7max=%.2fms (%.1f%%)", r.name, r.avgMs, r.maxMs, r.pct))
	}
	lines = append(lines, "§8§m-------------------------------------")
	return lines
}
