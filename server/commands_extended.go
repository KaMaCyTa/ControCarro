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
	"math"
	"strconv"
	"strings"

	"ControCarro/item"
	"ControCarro/lang"
	"ControCarro/mobs"
	"ControCarro/playerdata"
	"ControCarro/world"
)

func (l *Engine) handleExtendedCommand(cmd string, args []string, sess *Session, reply func(string)) bool {
	switch cmd {
	case "gamerule", "gr":
		if len(args) < 2 {
			snap := l.GameRuleSnapshot()
			names := l.GameRuleNames()
			parts := make([]string, 0, len(names))
			for _, n := range names {
				val := "false"
				if snap[n] {
					val = "true"
				}
				parts = append(parts, n+"="+val)
			}
			reply(lang.T("cmd.gamerule.list", strings.Join(parts, "§7, §f")))
			return true
		}
		if len(args) == 2 {
			val, ok := l.GameRule(args[1])
			if !ok {
				reply(lang.T("cmd.gamerule.unknown", strings.Join(l.GameRuleNames(), ", ")))
				return true
			}
			reply(fmt.Sprintf("§e%s §7= §f%t", args[1], val))
			return true
		}
		vStr := strings.ToLower(args[2])
		var val bool
		switch vStr {
		case "true", "1", "on", "да":
			val = true
		case "false", "0", "off", "нет":
			val = false
		default:
			reply(lang.T("cmd.gamerule.usage"))
			return true
		}
		canon, ok := l.SetGameRule(args[1], val)
		if !ok {
			reply(lang.T("cmd.gamerule.unknown", strings.Join(l.GameRuleNames(), ", ")))
			return true
		}
		reply(lang.T("cmd.gamerule.set_ok", canon, val))
		return true

	case "weather":
		if len(args) < 2 {
			reply(lang.T("cmd.weather.current", l.Weather().String()))
			return true
		}
		kind, ok := ParseWeatherKind(args[1])
		if !ok {
			reply(lang.T("cmd.weather.usage"))
			return true
		}
		dur := int32(0)
		if len(args) >= 3 {
			if n, err := strconv.Atoi(args[2]); err == nil && n > 0 && n <= 86400 {
				dur = int32(n)
			}
		}
		l.SetWeather(kind, dur)
		reply(lang.T("cmd.weather.set_ok", kind.String()))
		return true

	case "effect":
		if len(args) < 2 {
			reply(lang.T("cmd.effect.usage"))
			return true
		}
		target := sess
		idx := 1
		if len(args) >= 3 {
			if found := l.sessions.byName(args[1]); found != nil {
				target = found
				idx = 2
			} else if strings.EqualFold(args[1], "me") || strings.EqualFold(args[1], "@s") {
				idx = 2
			}
		}
		if target == nil {
			reply(lang.T("cmd.effect.need_player"))
			return true
		}
		if idx >= len(args) {
			reply(lang.T("cmd.effect.need_effect"))
			return true
		}
		if strings.EqualFold(args[idx], "clear") {
			l.clearEffects(target)
			reply(lang.T("cmd.effect.cleared", target.Name()))
			return true
		}
		effID, ok := ParseEffectID(args[idx])
		if !ok {
			reply(lang.T("cmd.effect.unknown", args[idx]))
			return true
		}
		seconds := int32(30)
		if idx+1 < len(args) {
			if n, err := strconv.Atoi(args[idx+1]); err == nil && n > 0 && n <= 3600 {
				seconds = int32(n)
			}
		}
		amp := int32(0)
		if idx+2 < len(args) {
			if n, err := strconv.Atoi(args[idx+2]); err == nil && n >= 0 && n <= 10 {
				amp = int32(n)
			}
		}
		l.applyEffect(target, playerdata.Effect{ID: effID, Amplifier: amp, Duration: seconds * 20, ShowParticles: true})
		reply(lang.T("cmd.effect.applied", effID, amp+1, target.Name(), seconds))
		return true

	case "enchant":
		if sess == nil {
			reply(lang.T("cmd.enchant.player"))
			return true
		}
		if len(args) < 2 {
			reply(lang.T("cmd.enchant.usage"))
			return true
		}
		enchID, ok := item.ParseEnchantmentID(args[1])
		if !ok {
			reply(lang.T("cmd.enchant.unknown", args[1]))
			return true
		}
		lvl := int16(1)
		if len(args) >= 3 {
			if n, err := strconv.Atoi(args[2]); err == nil && n >= 1 && n <= 10 {
				lvl = int16(n)
			}
		}
		held := sess.HeldItem()
		if held.Empty() {
			reply(lang.T("cmd.enchant.empty_hand"))
			return true
		}
		updated := held.WithEnchantment(enchID, lvl)
		sess.inventoryStore().Set(sess.HeldSlot(), updated)
		l.sendInventorySlot(sess, sess.HeldSlot(), updated)
		spec, _ := item.EnchantmentInfo(enchID)
		reply(lang.T("cmd.enchant.ok", spec.Name, lvl))
		return true

	case "summon":
		if len(args) < 2 {
			reply(lang.T("cmd.summon.usage"))
			return true
		}
		kind, ok := parseMobSpeciesName(args[1])
		if !ok {
			reply(lang.T("cmd.summon.unknown"))
			return true
		}
		var sx, sy, sz float32
		if len(args) >= 5 {
			fx, err1 := strconv.ParseFloat(args[2], 32)
			fy, err2 := strconv.ParseFloat(args[3], 32)
			fz, err3 := strconv.ParseFloat(args[4], 32)
			if err1 != nil || err2 != nil || err3 != nil {
				reply(lang.T("cmd.summon.bad_coords"))
				return true
			}
			sx, sy, sz = float32(fx), float32(fy), float32(fz)
		} else if sess != nil {
			sx, sy, sz = sess.Position()
		} else {
			sx, sy, sz = SpawnX, spawnY(), SpawnZ
		}
		if id, spawned := l.spawnMob(kind, sx, sy, sz, false); spawned {
			reply(lang.T("cmd.summon.ok", args[1], id, sx, sy, sz))
		} else {
			reply(lang.T("cmd.summon.fail"))
		}
		return true

	case "give":
		if len(args) < 3 {
			reply(lang.T("cmd.give.usage"))
			return true
		}
		target := l.sessions.byName(args[1])
		if target == nil {
			reply(lang.T("cmd.player_not_found_name", args[1]))
			return true
		}
		idPart := args[2]
		meta := int32(0)
		if idx := strings.IndexByte(idPart, ':'); idx >= 0 {
			m, err := strconv.Atoi(idPart[idx+1:])
			if err != nil || m < 0 || m > 32767 {
				reply(lang.T("cmd.give.bad_meta"))
				return true
			}
			meta = int32(m)
			idPart = idPart[:idx]
		}
		itemID, err := strconv.Atoi(idPart)
		if err != nil || itemID <= 0 || itemID > 511 {
			reply(lang.T("cmd.give.bad_id"))
			return true
		}
		count := int32(1)
		if len(args) >= 4 {
			c, err := strconv.Atoi(args[3])
			if err != nil || c <= 0 || c > 256 {
				reply(lang.T("cmd.give.bad_count"))
				return true
			}
			count = int32(c)
		}
		left := l.addItemToInventory(target, item.Stack{ID: int32(itemID), Damage: meta, Count: count})
		l.sendInventoryContent(target)
		given := count - left
		reply(lang.T("cmd.give.ok", itemID, meta, given, target.Name()))
		return true

	case "clear":
		target := sess
		if len(args) >= 2 {
			target = l.sessions.byName(args[1])
			if target == nil {
				reply(lang.T("cmd.player_not_found_name", args[1]))
				return true
			}
		}
		if target == nil {
			reply(lang.T("cmd.clear.console"))
			return true
		}
		inv := target.inventoryStore()
		for slot := int32(0); slot < int32(inv.Len()); slot++ {
			inv.Set(slot, item.Stack{})
		}
		for slot := int32(0); slot < 4; slot++ {
			inv.SetArmor(slot, item.Stack{})
		}
		target.setOffhandItem(item.Stack{})
		l.sendInventoryContent(target)
		l.sendArmorContent(target)
		l.sendOffhandContent(target)
		reply(lang.T("cmd.clear.ok", target.Name()))
		return true

	case "fill":
		if len(args) < 8 {
			reply(lang.T("cmd.fill.usage"))
			return true
		}
		coords := make([]int32, 6)
		for i := 0; i < 6; i++ {
			v, err := strconv.Atoi(args[1+i])
			if err != nil {
				reply(lang.T("cmd.fill.bad_coords"))
				return true
			}
			coords[i] = int32(v)
		}
		blockID, err := strconv.Atoi(args[7])
		if err != nil || blockID < 0 || blockID > 255 {
			reply(lang.T("cmd.fill.bad_id"))
			return true
		}
		meta := int32(0)
		if len(args) >= 9 {
			if m, err := strconv.Atoi(args[8]); err == nil && m >= 0 && m <= 15 {
				meta = int32(m)
			}
		}
		x1, x2 := minMax32(coords[0], coords[3])
		y1, y2 := minMax32(coords[1], coords[4])
		z1, z2 := minMax32(coords[2], coords[5])
		if y1 < 1 {
			y1 = 1
		}
		if y2 >= world.Height {
			y2 = world.Height - 1
		}
		vol := int64(x2-x1+1) * int64(y2-y1+1) * int64(z2-z1+1)
		if vol <= 0 || vol > 4096 {
			reply(lang.T("cmd.fill.too_big"))
			return true
		}
		count := 0
		for x := x1; x <= x2; x++ {
			for y := y1; y <= y2; y++ {
				for z := z1; z <= z2; z++ {
					l.applyBlock(sess, x, y, z, int32(blockID), meta)
					count++
				}
			}
		}
		reply(lang.T("cmd.fill.ok", count, blockID, meta))
		return true

	case "plugins", "pl":
		if l.apiRuntime == nil || l.apiRuntime.Plugins == nil {
			reply(lang.T("cmd.plugins.empty"))
			return true
		}
		list := l.apiRuntime.Plugins.List()
		if len(list) == 0 {
			reply(lang.T("cmd.plugins.empty"))
			return true
		}
		names := make([]string, 0, len(list))
		for _, p := range list {
			status := "§a"
			if !p.Enabled {
				status = "§c"
			}
			names = append(names, fmt.Sprintf("%s%s §7v%s", status, p.Name, p.Version))
		}
		reply(lang.T("cmd.plugins.list", len(list), strings.Join(names, "§7, ")))
		return true
	}
	return false
}

func parseMobSpeciesName(raw string) (mobs.Species, bool) {
	switch strings.ToLower(strings.TrimPrefix(strings.TrimSpace(raw), "minecraft:")) {
	case "chicken", "курица", "10":
		return mobs.Chicken, true
	case "cow", "корова", "11":
		return mobs.Cow, true
	case "pig", "свинья", "12":
		return mobs.Pig, true
	case "sheep", "овца", "13":
		return mobs.Sheep, true
	case "villager", "житель", "15":
		return mobs.Villager, true
	case "zombie", "зомби", "32":
		return mobs.Zombie, true
	case "creeper", "крипер", "33":
		return mobs.Creeper, true
	case "skeleton", "скелет", "34":
		return mobs.Skeleton, true
	case "spider", "паук", "35":
		return mobs.Spider, true
	case "vindicator", "поборник", "57":
		return mobs.Vindicator, true
	case "evoker", "evocation_illager", "вызыватель", "104":
		return mobs.Evoker, true
	default:
		return 0, false
	}
}

func minMax32(a, b int32) (int32, int32) {
	if a <= b {
		return a, b
	}
	return b, a
}

var _ = math.Floor
