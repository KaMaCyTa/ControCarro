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
	"net"
	"runtime"
	"strconv"
	"strings"
	"time"

	"ControCarro/access"
	"ControCarro/config"
	"ControCarro/lang"
	"ControCarro/packet"
	"ControCarro/world"
)

func (l *Engine) teleportSession(sess *Session, x, y, z float32) {
	if sess == nil || sess.isClosed() {
		return
	}
	yaw, pitch := sess.Rotation()
	sess.setPosition(x, y, z, yaw, pitch)
	sess.resetFall(y)
	sess.lockMovementTo(x, y, z)
	sess.grantMotionGrace(1200 * time.Millisecond)
	l.sendPackets(sess, packet.MovePlayerWithState(sess.EntityID, x, y, z, yaw, pitch, packet.MovePlayerModeTeleport, false))
	l.broadcastWorldExcept(sess.WorldName(), sess, packet.MovePlayer(sess.EntityID, x, y, z, yaw, pitch))
}

func formatBanKickMessage(entry access.BanEntry, isIP bool) string {
	base := lang.T("kick.banned")
	if isIP {
		base = config.Core.Messages.IPBanned
		if base == "" {
			base = lang.T("kick.banned")
		}
	}
	var extra []string
	if entry.Reason != "" {
		if lang.IsEnglish() {
			extra = append(extra, "Reason: "+entry.Reason)
		} else {
			extra = append(extra, "Причина: "+entry.Reason)
		}
	}
	if rem := entry.Remaining(time.Now()); rem > 0 {
		if lang.IsEnglish() {
			extra = append(extra, "Expires in: "+rem.String())
		} else {
			extra = append(extra, "Осталось: "+rem.String())
		}
	}
	if len(extra) == 0 {
		return base
	}
	return base + "\n§7" + strings.Join(extra, " | ")
}

func (l *Engine) handleAdminCommand(cmd string, args []string, sess *Session, reply func(string)) bool {
	switch cmd {
	case "tp", "teleport":

		if len(args) < 2 {
			reply(lang.T("cmd.tp.usage"))
			return true
		}
		if len(args) == 2 {
			if sess == nil {
				reply(lang.T("cmd.tp.usage"))
				return true
			}
			dst := l.sessions.byName(args[1])
			if dst == nil {
				reply(lang.T("cmd.player_not_found_name", args[1]))
				return true
			}
			tx, ty, tz := dst.Position()
			if !strings.EqualFold(sess.WorldName(), dst.WorldName()) {
				_ = l.TransferSessionToWorld(sess, dst.WorldName(), tx, ty, tz)
			} else {
				l.teleportSession(sess, tx, ty, tz)
			}
			reply(lang.T("cmd.tp.ok", sess.Name(), tx, ty, tz))
			return true
		}
		if len(args) == 3 {
			src := l.sessions.byName(args[1])
			dst := l.sessions.byName(args[2])
			if src == nil {
				reply(lang.T("cmd.player_not_found_name", args[1]))
				return true
			}
			if dst == nil {
				reply(lang.T("cmd.player_not_found_name", args[2]))
				return true
			}
			tx, ty, tz := dst.Position()
			if !strings.EqualFold(src.WorldName(), dst.WorldName()) {
				_ = l.TransferSessionToWorld(src, dst.WorldName(), tx, ty, tz)
			} else {
				l.teleportSession(src, tx, ty, tz)
			}
			reply(lang.T("cmd.tp.ok", src.Name(), tx, ty, tz))
			return true
		}
		if len(args) == 4 {
			if sess == nil {
				reply(lang.T("cmd.tp.usage"))
				return true
			}
			fx, err1 := strconv.ParseFloat(args[1], 32)
			fy, err2 := strconv.ParseFloat(args[2], 32)
			fz, err3 := strconv.ParseFloat(args[3], 32)
			if err1 != nil || err2 != nil || err3 != nil {
				reply(lang.T("cmd.summon.bad_coords"))
				return true
			}
			l.teleportSession(sess, float32(fx), float32(fy), float32(fz))
			reply(lang.T("cmd.tp.ok", sess.Name(), float32(fx), float32(fy), float32(fz)))
			return true
		}

		src := l.sessions.byName(args[1])
		if src == nil {
			reply(lang.T("cmd.player_not_found_name", args[1]))
			return true
		}
		fx, err1 := strconv.ParseFloat(args[2], 32)
		fy, err2 := strconv.ParseFloat(args[3], 32)
		fz, err3 := strconv.ParseFloat(args[4], 32)
		if err1 != nil || err2 != nil || err3 != nil {
			reply(lang.T("cmd.summon.bad_coords"))
			return true
		}
		l.teleportSession(src, float32(fx), float32(fy), float32(fz))
		reply(lang.T("cmd.tp.ok", src.Name(), float32(fx), float32(fy), float32(fz)))
		return true

	case "spawn":
		target := sess
		if len(args) >= 2 {
			target = l.sessions.byName(args[1])
			if target == nil {
				reply(lang.T("cmd.player_not_found_name", args[1]))
				return true
			}
		}
		if target == nil {
			reply(lang.T("cmd.player_ingame"))
			return true
		}
		primary := worldDirectoryName()
		sy := spawnY()
		if !strings.EqualFold(target.WorldName(), primary) {
			_ = l.TransferSessionToWorld(target, primary, SpawnX, sy, SpawnZ)
		} else {
			l.teleportSession(target, SpawnX, sy, SpawnZ)
		}
		reply(lang.T("cmd.spawn.ok", target.Name(), SpawnX, sy, SpawnZ))
		return true

	case "setspawn":
		var sx, sy, sz int32
		if len(args) >= 4 {
			ix, err1 := strconv.Atoi(args[1])
			iy, err2 := strconv.Atoi(args[2])
			iz, err3 := strconv.Atoi(args[3])
			if err1 != nil || err2 != nil || err3 != nil {
				reply(lang.T("cmd.summon.bad_coords"))
				return true
			}
			sx, sy, sz = int32(ix), int32(iy), int32(iz)
		} else if sess != nil {
			px, py, pz := sess.Position()
			sx = int32(math.Floor(float64(px)))
			sy = int32(math.Floor(float64(py)))
			sz = int32(math.Floor(float64(pz)))
		} else {
			reply(lang.T("cmd.setspawn.usage"))
			return true
		}
		w := world.Default
		if sess != nil {
			w = l.worldOf(sess)
		}
		w.SetSpawn(sx, sy, sz)
		if w == world.Default {
			SpawnX, SpawnY, SpawnZ = float32(sx)+0.5, float32(sy), float32(sz)+0.5
		}
		reply(lang.T("cmd.setspawn.ok", sx, sy, sz))
		return true

	case "tempban":
		if len(args) < 3 {
			reply(lang.T("cmd.tempban.usage"))
			return true
		}
		target := args[1]
		dur, err := access.ParseBanDuration(args[2])
		if err != nil {
			reply(lang.T("cmd.tempban.bad_duration"))
			return true
		}
		reason := ""
		if len(args) >= 4 {
			reason = strings.Join(args[3:], " ")
		}
		entry := access.Banned.AddEntry(target, reason, dur)
		kickMsg := formatBanKickMessage(entry, false)
		for _, s := range l.sessions.all() {
			if strings.EqualFold(s.Name(), target) {
				l.sendPackets(s, packet.Disconnect(kickMsg))
				l.closeSession(s, lang.T("reason.ban"))
			}
		}
		reply(lang.T("cmd.tempban.ok", target, dur.String()))
		return true

	case "ban-ip", "banip":
		if len(args) < 2 {
			reply(lang.T("cmd.banip.usage"))
			return true
		}
		ipTarget := args[1]
		if parsed := net.ParseIP(ipTarget); parsed == nil {
			if online := l.sessions.byName(ipTarget); online != nil {
				ipTarget = online.IP()
			} else {
				reply(lang.T("cmd.banip.invalid"))
				return true
			}
		}
		reason := ""
		if len(args) >= 3 {
			reason = strings.Join(args[2:], " ")
		}
		entry := access.BannedIPs.AddEntry(ipTarget, reason, 0)
		kickMsg := formatBanKickMessage(entry, true)
		for _, s := range l.sessions.all() {
			if s.IP() == ipTarget {
				l.sendPackets(s, packet.Disconnect(kickMsg))
				l.closeSession(s, lang.T("reason.ban"))
			}
		}
		reply(lang.T("cmd.banip.ok", ipTarget))
		return true

	case "unban-ip", "pardon-ip", "unbanip":
		if len(args) < 2 {
			reply(lang.T("cmd.unbanip.usage"))
			return true
		}
		if access.BannedIPs.Remove(args[1]) {
			reply(lang.T("cmd.unbanip.ok", args[1]))
		} else {
			reply(lang.T("cmd.unbanip.missing"))
		}
		return true

	case "tell", "msg", "w":
		if len(args) < 3 {
			reply(lang.T("cmd.tell.usage"))
			return true
		}
		target := l.sessions.byName(args[1])
		if target == nil {
			reply(lang.T("cmd.player_not_found_name", args[1]))
			return true
		}
		text := sanitizeChat(strings.Join(args[2:], " "))
		if text == "" {
			return true
		}
		sender := "Server"
		if sess != nil {
			sender = sess.DisplayName()
		}
		l.sendMessage(target, fmt.Sprintf("§7[%s -> %s] §f%s", sender, target.DisplayName(), text))
		reply(fmt.Sprintf("§7[%s -> %s] §f%s", sender, target.DisplayName(), text))
		return true

	case "me":
		if len(args) < 2 {
			reply(lang.T("cmd.me.usage"))
			return true
		}
		action := sanitizeChat(strings.Join(args[1:], " "))
		if action == "" {
			return true
		}
		sender := "Server"
		if sess != nil {
			sender = sess.DisplayName()
		}
		l.broadcastMessage(fmt.Sprintf("§7* %s %s", sender, action))
		return true

	case "difficulty":
		if len(args) < 2 {
			reply(lang.T("cmd.difficulty.current", config.Properties.Difficulty))
			return true
		}
		diff := -1
		switch strings.ToLower(args[1]) {
		case "0", "p", "peaceful", "мирная":
			diff = 0
		case "1", "e", "easy", "лёгкая", "легкая":
			diff = 1
		case "2", "n", "normal", "нормальная":
			diff = 2
		case "3", "h", "hard", "сложная":
			diff = 3
		}
		if diff < 0 {
			reply(lang.T("cmd.difficulty.usage"))
			return true
		}
		config.Properties.Difficulty = diff
		l.broadcast(packet.SetDifficulty(uint32(diff)))
		reply(lang.T("cmd.difficulty.ok", diff))
		return true

	case "seed":
		w := world.Default
		if sess != nil {
			w = l.worldOf(sess)
		}
		reply(lang.T("cmd.seed.value", w.Seed()))
		return true

	case "version", "ver":
		reply(fmt.Sprintf("§aControCarro §f%s §7(MCPE 1.1.0 - 1.1.7, protocol 113, %s %s/%s)",
			config.Version, runtime.Version(), runtime.GOOS, runtime.GOARCH))
		return true

	case "setblock":
		if len(args) < 5 {
			reply(lang.T("cmd.setblock.usage"))
			return true
		}
		bx, err1 := strconv.Atoi(args[1])
		by, err2 := strconv.Atoi(args[2])
		bz, err3 := strconv.Atoi(args[3])
		bid, err4 := strconv.Atoi(args[4])
		if err1 != nil || err2 != nil || err3 != nil || err4 != nil || by < 0 || by >= world.Height || bid < 0 || bid > 255 {
			reply(lang.T("cmd.setblock.usage"))
			return true
		}
		meta := int32(0)
		if len(args) >= 6 {
			if m, err := strconv.Atoi(args[5]); err == nil && m >= 0 && m <= 15 {
				meta = int32(m)
			}
		}
		l.applyBlock(sess, int32(bx), int32(by), int32(bz), int32(bid), meta)
		reply(lang.T("cmd.setblock.ok", bx, by, bz, bid, meta))
		return true

	case "transfer":
		if len(args) < 2 {
			reply(lang.T("cmd.transfer.usage"))
			return true
		}
		addr := args[1]
		port := uint16(19132)
		if len(args) >= 3 {
			if p, err := strconv.Atoi(args[2]); err == nil && p > 0 && p <= 65535 {
				port = uint16(p)
			}
		}
		target := sess
		if len(args) >= 4 {
			target = l.sessions.byName(args[3])
			if target == nil {
				reply(lang.T("cmd.player_not_found_name", args[3]))
				return true
			}
		}
		if target == nil {
			reply(lang.T("cmd.transfer.usage"))
			return true
		}
		l.TransferPlayer(target, addr, port)
		reply(lang.T("cmd.transfer.ok", target.Name(), addr, port))
		return true

	case "timings":
		if l.timings == nil {
			l.timings = newTimingsProfiler()
		}
		if len(args) < 2 {
			for _, line := range l.timings.Report() {
				reply(line)
			}
			return true
		}
		switch strings.ToLower(args[1]) {
		case "on", "start":
			l.timings.SetEnabled(true)
			reply(lang.T("cmd.timings.on"))
		case "off", "stop":
			l.timings.SetEnabled(false)
			reply(lang.T("cmd.timings.off"))
		case "reset":
			l.timings.Reset()
			reply(lang.T("cmd.timings.reset"))
		case "report", "status":
			for _, line := range l.timings.Report() {
				reply(line)
			}
		default:
			reply(lang.T("cmd.timings.usage"))
		}
		return true
	}
	return false
}
