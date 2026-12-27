//   _____            _             _____
//  / ____|          | |           / ____|
// | |     ___  _ __ | |_ _ __ ___| |     __ _ _ __ _ __ ___
// | |    / _ \| '_ \| __| '__/ _ \ |    / _` | '__| '__/ _ \
// | |___| (_) | | | | |_| | | (_) | |___| (_| | |  | | | (_) |
//  \_____\___/|_| |_|\__|_|  \___/ \_____\__,_|_|  |_|  \___/
// author: vk.com/kamacyta

package world

import (
	"sync/atomic"

	"ControCarro/lang"
)

const (
	TicksPerDay = 24000

	TimeDay      = 1000
	TimeNoon     = 6000
	TimeSunset   = 12000
	TimeNight    = 13000
	TimeMidnight = 18000
)

func (w *World) Time() int32 {
	return int32(atomic.LoadInt64(&w.worldTime) % TicksPerDay)
}

func (w *World) TotalTime() int64 { return atomic.LoadInt64(&w.worldTime) }

func (w *World) SetTotalTime(t int64) {
	if t < 0 {
		t = 0
	}
	atomic.StoreInt64(&w.worldTime, t)
}

func (w *World) SetTime(t int32) {
	t %= TicksPerDay
	if t < 0 {
		t += TicksPerDay
	}

	atomic.StoreInt64(&w.worldTime, int64(t))
}

func (w *World) AdvanceTime() {
	atomic.AddInt64(&w.worldTime, 1)
}

func (w *World) IsNight() bool {
	t := w.Time()

	return t >= TimeSunset && t < TicksPerDay-TimeDay
}

func Time() int32          { return Default.Time() }
func TotalTime() int64     { return Default.TotalTime() }
func SetTotalTime(t int64) { Default.SetTotalTime(t) }
func SetTime(t int32)      { Default.SetTime(t) }
func AdvanceTime()         { Default.AdvanceTime() }
func IsNight() bool        { return Default.IsNight() }

func TimeName(t int32) string {
	switch {
	case t < TimeNoon:
		return lang.T("time.morning")
	case t < TimeSunset:
		return lang.T("time.day")
	case t < TimeNight:
		return lang.T("time.sunset")
	case t < TimeMidnight:
		return lang.T("time.night")
	default:
		return lang.T("time.before_dawn")
	}
}
