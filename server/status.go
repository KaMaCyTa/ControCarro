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
	"runtime"
	"sync/atomic"
	"time"

	"ControCarro/config"
	"ControCarro/lang"
	"ControCarro/world"
)

func formatUptime(d time.Duration, en bool) string {
	secs := int64(d.Seconds())
	if secs < 0 {
		secs = 0
	}
	days := secs / 86400
	hours := (secs % 86400) / 3600
	mins := (secs % 3600) / 60
	s := secs % 60
	if en {
		if days > 0 {
			return fmt.Sprintf("%dd %02dh %02dm %02ds", days, hours, mins, s)
		}
		if hours > 0 {
			return fmt.Sprintf("%dh %02dm %02ds", hours, mins, s)
		}
		if mins > 0 {
			return fmt.Sprintf("%dm %02ds", mins, s)
		}
		return fmt.Sprintf("%ds", s)
	}
	if days > 0 {
		return fmt.Sprintf("%dд %02dч %02dм %02dс", days, hours, mins, s)
	}
	if hours > 0 {
		return fmt.Sprintf("%dч %02dм %02dс", hours, mins, s)
	}
	if mins > 0 {
		return fmt.Sprintf("%dм %02dс", mins, s)
	}
	return fmt.Sprintf("%dс", s)
}

func (l *Engine) statusLines() []string {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)

	online := l.sessions.onlineCount()
	mobCount := 0
	if l.mobs != nil {
		mobCount = l.mobs.Len()
	}
	npcTotal := l.npcCount()
	dropTotal := l.dropCount()
	pluginCount := 0
	if l.apiRuntime != nil && l.apiRuntime.Plugins != nil {
		pluginCount = l.apiRuntime.Plugins.EnabledCount()
	}

	worldList := world.Worlds.All()
	worldCount := len(worldList)
	totalChunks := world.Default.ChunkCount()
	totalDirty := world.Default.DirtyCount()
	if worldCount > 0 {
		totalChunks = 0
		totalDirty = 0
		for _, mw := range worldList {
			if mw != nil && mw.World != nil {
				totalChunks += mw.World.ChunkCount()
				totalDirty += mw.World.DirtyCount()
			}
		}
	} else {
		worldCount = 1
	}

	tps := float64(atomic.LoadInt64(&l.tpsHundredths)) / 100
	if tps == 0 && atomic.LoadInt64(&l.tickCounter) < 20 {
		tps = 20
	}
	tpsColor := "§a"
	if tps < 15 {
		tpsColor = "§c"
	} else if tps < 19 {
		tpsColor = "§e"
	}
	tickMs := float64(atomic.LoadInt64(&l.tickMicros)) / 1000
	heapMiB := float64(m.Alloc) / (1024 * 1024)
	sysMiB := float64(m.Sys) / (1024 * 1024)
	en := lang.IsEnglish()
	uptime := formatUptime(time.Since(l.startedAt), en)
	queryState := "§c" + onOff(false)
	if config.Core.Settings.EnableQuery {
		queryState = "§a" + onOff(true)
	}
	rconState := "§c" + onOff(false)
	if config.Properties.EnableRCON {
		rconState = "§a" + onOff(true)
	}

	if en {
		return []string{
			"§8§m========§r §b§lControCarro §f" + config.Version + " §7| §eServer Status §8§m========",
			fmt.Sprintf("§6» §7TPS: %s%.2f§7/20  §8|  §7Tick: §f%.2f ms  §8|  §7Uptime: §a%s", tpsColor, tps, tickMs, uptime),
			fmt.Sprintf("§6» §7Players: §b%d§7/§f%d  §8|  §7Plugins: §a%d  §8|  §7Difficulty: §e%d", online, config.Properties.MaxPlayers, pluginCount, config.Properties.Difficulty),
			fmt.Sprintf("§6» §7Worlds: §e%d §8(§f%s§8)  §8|  §7Chunks: §f%d  §8|  §7Dirty: §f%d", worldCount, worldDirectoryName(), totalChunks, totalDirty),
			fmt.Sprintf("§6» §7Entities: §f%d mobs  §8|  §7NPC: §d%d  §8|  §7Drops: §f%d", mobCount, npcTotal, dropTotal),
			fmt.Sprintf("§6» §7Memory: §a%.1f MiB §7heap §8/ §f%.1f MiB §7sys  §8|  §7GC: §f%d  §8|  §7Goroutines: §f%d", heapMiB, sysMiB, m.NumGC, runtime.NumGoroutine()),
			fmt.Sprintf("§6» §7System: §f%s/%s  §8|  §7CPU: §f%d cores  §8|  §7Go: §b%s", runtime.GOOS, runtime.GOARCH, runtime.NumCPU(), runtime.Version()),
			fmt.Sprintf("§6» §7Network: §b%s:%d §7(1.1.0-1.1.7, p113)  §8|  §7View: §f%d  §8|  §7Query: %s  §8|  §7RCON: %s", l.IP, l.Port, config.Properties.ViewDistance, queryState, rconState),
			"§8§m================================================",
		}
	}

	return []string{
		"§8§m========§r §b§lControCarro §f" + config.Version + " §7| §eСтатус сервера §8§m========",
		fmt.Sprintf("§6» §7TPS: %s%.2f§7/20  §8|  §7Тик: §f%.2f мс  §8|  §7Аптайм: §a%s", tpsColor, tps, tickMs, uptime),
		fmt.Sprintf("§6» §7Игроки: §b%d§7/§f%d  §8|  §7Плагины: §a%d  §8|  §7Сложность: §e%d", online, config.Properties.MaxPlayers, pluginCount, config.Properties.Difficulty),
		fmt.Sprintf("§6» §7Миры: §e%d §8(§f%s§8)  §8|  §7Чанки: §f%d  §8|  §7Изменено: §f%d", worldCount, worldDirectoryName(), totalChunks, totalDirty),
		fmt.Sprintf("§6» §7Сущности: §f%d мобов  §8|  §7NPC: §d%d  §8|  §7Дропы: §f%d", mobCount, npcTotal, dropTotal),
		fmt.Sprintf("§6» §7Память: §a%.1f МиБ §7куча §8/ §f%.1f МиБ §7выделено  §8|  §7GC: §f%d  §8|  §7Горутины: §f%d", heapMiB, sysMiB, m.NumGC, runtime.NumGoroutine()),
		fmt.Sprintf("§6» §7Система: §f%s/%s  §8|  §7CPU: §f%d ядер  §8|  §7Go: §b%s", runtime.GOOS, runtime.GOARCH, runtime.NumCPU(), runtime.Version()),
		fmt.Sprintf("§6» §7Сеть: §b%s:%d §7(1.1.0-1.1.7, p113)  §8|  §7Прорисовка: §f%d  §8|  §7Query: %s  §8|  §7RCON: %s", l.IP, l.Port, config.Properties.ViewDistance, queryState, rconState),
		"§8§m================================================",
	}
}
