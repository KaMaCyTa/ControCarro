//   _____            _             _____
//  / ____|          | |           / ____|
// | |     ___  _ __ | |_ _ __ ___| |     __ _ _ __ _ __ ___
// | |    / _ \| '_ \| __| '__/ _ \ |    / _` | '__| '__/ _ \
// | |___| (_) | | | | |_| | | (_) | |___| (_| | |  | | | (_) |
//  \_____\___/|_| |_|\__|_|  \___/ \_____\__,_|_|  |_|  \___/
// author: vk.com/kamacyta

package server

import (
	"math"
	"math/rand"
	"strings"

	ccapi "ControCarro/api"
	"ControCarro/combat"
	"ControCarro/entity"
	"ControCarro/packet"
	"ControCarro/world"
)

type WeatherKind uint8

const (
	WeatherClear WeatherKind = iota
	WeatherRain
	WeatherThunder
)

func (w WeatherKind) String() string {
	switch w {
	case WeatherRain:
		return "rain"
	case WeatherThunder:
		return "thunder"
	default:
		return "clear"
	}
}

func ParseWeatherKind(s string) (WeatherKind, bool) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "clear", "sun", "sunny", "ясно":
		return WeatherClear, true
	case "rain", "rainy", "дождь":
		return WeatherRain, true
	case "thunder", "storm", "гроза":
		return WeatherThunder, true
	default:
		return WeatherClear, false
	}
}

const (
	levelEventStartRain    int32 = 3001
	levelEventStartThunder int32 = 3002
	levelEventStopRain     int32 = 3003
	levelEventStopThunder  int32 = 3004
	entityLightningBolt    int32 = 93
)

func (l *Engine) Weather() WeatherKind {
	rt := l.rtState()
	rt.weatherMu.Lock()
	defer rt.weatherMu.Unlock()
	return rt.weather
}

func (l *Engine) isRaining() bool {
	w := l.Weather()
	return w == WeatherRain || w == WeatherThunder
}

func (l *Engine) isThundering() bool {
	return l.Weather() == WeatherThunder
}

func (l *Engine) SetWeather(kind WeatherKind, durationSeconds int32) {
	if durationSeconds <= 0 {
		if kind == WeatherClear {
			durationSeconds = 600 + int32(rand.Intn(600))
		} else {
			durationSeconds = 300 + int32(rand.Intn(300))
		}
	}
	rt := l.rtState()
	rt.weatherMu.Lock()
	prev := rt.weather
	rt.weatherMu.Unlock()

	if l.apiRuntime != nil {
		ev := &ccapi.WeatherChangeEvent{
			From: prev.String(),
			To:   kind.String(),
		}
		l.apiRuntime.Events.EmitWeatherChange(ev)
		if ev.Cancelled() {
			return
		}
	}

	rt.weatherMu.Lock()
	rt.weather = kind
	rt.weatherTicks = durationSeconds * 20
	rt.weatherMu.Unlock()

	l.broadcastWeatherTransition(prev, kind)
}

func weatherPacketsForTransition(prev, next WeatherKind) [][]byte {
	var pkts [][]byte
	switch next {
	case WeatherClear:
		if prev == WeatherThunder {
			pkts = append(pkts, packet.LevelEvent(levelEventStopThunder, 0, 0, 0, 0))
		}
		pkts = append(pkts, packet.LevelEvent(levelEventStopRain, 0, 0, 0, 0))
	case WeatherRain:
		if prev == WeatherThunder {
			pkts = append(pkts, packet.LevelEvent(levelEventStopThunder, 0, 0, 0, 0))
		}
		pkts = append(pkts, packet.LevelEvent(levelEventStartRain, 0, 0, 0, 50000))
	case WeatherThunder:
		pkts = append(pkts,
			packet.LevelEvent(levelEventStartRain, 0, 0, 0, 65535),
			packet.LevelEvent(levelEventStartThunder, 0, 0, 0, 65535),
		)
	}
	return pkts
}

func (l *Engine) broadcastWeatherTransition(prev, next WeatherKind) {
	pkts := weatherPacketsForTransition(prev, next)
	if len(pkts) == 0 || l.sessions == nil {
		return
	}
	batch := packet.Batch(pkts)
	for _, s := range l.sessions.all() {
		if s == nil || s.Conn == nil || s.isClosed() || s.State() != StateSpawned {
			continue
		}
		if s.Dimension() == int32(world.DimensionNether) {
			continue
		}
		s.Conn.Send(batch)
	}
}

func (l *Engine) syncWeatherTo(sess *Session) {
	if sess == nil || sess.isClosed() {
		return
	}
	w := l.Weather()
	if w == WeatherClear {
		return
	}
	pkts := weatherPacketsForTransition(WeatherClear, w)
	if len(pkts) > 0 {
		l.sendPackets(sess, pkts...)
	}
}

func (l *Engine) strikeLightning(x, y, z float32) {
	if l.entities == nil {
		return
	}
	e := l.entities.Spawn(entity.KindOther, entity.Vec3{X: x, Y: y, Z: z})
	l.broadcastNear(x, z, 128,
		packet.AddEntity(e.ID, uint32(entityLightningBolt), x, y, z, 0, 0, 0, 0, 0),
		packet.PlaySound("ambient.weather.thunder", x, y, z, 10, 0.9),
		packet.PlaySound("ambient.weather.lightning.impact", x, y, z, 2, 0.8),
	)
	l.entities.Remove(e.ID)
	l.broadcastNear(x, z, 128, packet.RemoveEntity(e.ID))

	for _, s := range l.sessions.all() {
		if s == nil || s.isClosed() || s.State() != StateSpawned || s.IsDead() {
			continue
		}
		px, py, pz := s.Position()
		if (px-x)*(px-x)+(py-y)*(py-y)+(pz-z)*(pz-z) <= 3.5*3.5 {
			if l.damagePlayerSource(s, combat.Source{Cause: combat.CauseFire, Amount: 5}, "был поражён молнией") {
				l.ignitePlayer(s, 6)
			}
		}
	}
	if l.gameRuleBool("doFireTick") {
		bx, by, bz := int32(math.Floor(float64(x))), int32(math.Floor(float64(y))), int32(math.Floor(float64(z)))
		if by > 1 && by < world.Height-1 && world.Default.GetBlock(bx, by, bz) == 0 && world.Default.GetBlock(bx, by-1, bz) != 0 {
			l.igniteBlock(bx, by, bz, 0)
		}
	}
}

func (l *Engine) tickWeather(tick int64) {
	rt := l.rtState()
	rt.weatherMu.Lock()
	if rt.weatherTicks <= 0 {
		rt.weatherTicks = 12000 + int32(rand.Intn(12000))
	}
	if l.gameRuleBool("doWeatherCycle") {
		rt.weatherTicks--
		if rt.weatherTicks <= 0 {
			cur := rt.weather
			rt.weatherMu.Unlock()
			var next WeatherKind
			if cur == WeatherClear {
				if rand.Intn(4) == 0 {
					next = WeatherThunder
				} else {
					next = WeatherRain
				}
			} else {
				next = WeatherClear
			}
			l.SetWeather(next, 0)
			return
		}
	}
	thunder := rt.weather == WeatherThunder
	rt.weatherMu.Unlock()

	if thunder && tick%200 == 0 && rand.Intn(5) == 0 && l.sessions != nil {
		sessions := l.sessions.all()
		var alive []*Session
		for _, s := range sessions {
			if s != nil && !s.isClosed() && s.State() == StateSpawned && !s.IsDead() {
				alive = append(alive, s)
			}
		}
		if len(alive) > 0 {
			target := alive[rand.Intn(len(alive))]
			px, _, pz := target.Position()
			lx := int32(math.Floor(float64(px))) + int32(rand.Intn(49)-24)
			lz := int32(math.Floor(float64(pz))) + int32(rand.Intn(49)-24)
			if world.Default.HasGeneratedChunk(lx>>4, lz>>4) {
				ly := world.Default.HighestBlock(lx, lz) + 1
				if ly > 1 && ly < world.Height-1 {
					l.strikeLightning(float32(lx)+0.5, float32(ly), float32(lz)+0.5)
				}
			}
		}
	}
}
