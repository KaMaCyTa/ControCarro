//   _____            _             _____
//  / ____|          | |           / ____|
// | |     ___  _ __ | |_ _ __ ___| |     __ _ _ __ _ __ ___
// | |    / _ \| '_ \| __| '__/ _ \ |    / _` | '__| '__/ _ \
// | |___| (_) | | | | |_| | | (_) | |___| (_| | |  | | | (_) |
//  \_____\___/|_| |_|\__|_|  \___/ \_____\__,_|_|  |_|  \___/
// author: vk.com/kamacyta

package server

import (
	"bufio"
	"bytes"
	"encoding/json"
	"os"
	"sort"
	"strconv"
	"strings"

	"ControCarro/access"
	ccapi "ControCarro/api"
	"ControCarro/combat"
	"ControCarro/config"
	"ControCarro/lang"
	"ControCarro/logger"
	"ControCarro/packet"
	"ControCarro/protocol"
	"ControCarro/world"
)

func stripColors(v string) string {
	var b strings.Builder

	runes := []rune(v)

	for i := 0; i < len(runes); i++ {
		if runes[i] == '§' && i+1 < len(runes) {
			i++
			continue
		}

		b.WriteRune(runes[i])
	}

	return b.String()
}

func onOff(v bool) string {
	if v {
		return lang.T("bool.on")
	}

	return lang.T("bool.off")
}

func permissionIdentity(sess *Session) (string, bool) {
	if sess == nil {
		return "", false
	}
	identity := strings.TrimSpace(sess.Identity())
	if identity == "" {
		return "", false
	}
	return identity, true
}

func isAdmin(sess *Session) bool {
	if sess == nil {
		return true
	}
	identity, ok := permissionIdentity(sess)
	return ok && access.Ops.Has(identity)
}

func (l *Engine) handleConsole() {
	scanner := bufio.NewScanner(os.Stdin)

	for scanner.Scan() {
		select {
		case <-l.done:
			return
		default:
		}

		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		l.safeCommand("CONSOLE", nil, line)
	}
}

func (l *Engine) safeCommand(source string, sess *Session, command string) {
	defer func() {
		if r := recover(); r != nil {
			logger.Warn("Recovered from panic in command %q: %v", command, r)
		}
	}()

	l.executeCommand(source, sess, command)
}

func (l *Engine) executeCommand(source string, sess *Session, command string) {
	l.executeCommandWithReply(source, sess, command, nil)
}

func (l *Engine) executeCommandWithReply(source string, sess *Session, command string, customReply func(string)) {
	command = strings.TrimSpace(command)
	command = strings.TrimPrefix(command, "/")

	args := strings.Fields(command)
	if len(args) == 0 {
		return
	}

	cmd := strings.ToLower(args[0])

	if len(config.Core.Aliases) > 0 {
		for hop := 0; hop < 4; hop++ {
			target, ok := config.Core.Aliases[cmd]
			if !ok || strings.TrimSpace(target) == "" {
				break
			}
			expanded := strings.Fields(strings.TrimPrefix(strings.TrimSpace(target), "/"))
			if len(expanded) == 0 {
				break
			}
			if len(args) > 1 {
				expanded = append(expanded, args[1:]...)
			}
			args = expanded
			cmd = strings.ToLower(args[0])
			command = strings.Join(args, " ")
		}
	}

	reply := func(text string) {
		if customReply != nil {
			customReply(text)
			return
		}
		if sess != nil {
			l.sendMessage(sess, text)
			return
		}

		logger.Plain("%s", text)
	}

	if sess != nil && l.apiRuntime != nil {
		event := &ccapi.CommandPreprocessEvent{
			Player:  apiPlayer{listener: l, sess: sess},
			Command: strings.Join(args, " "),
		}
		l.apiRuntime.Events.EmitCommandPreprocess(event)
		if event.Cancelled() {
			return
		}
		command = strings.TrimSpace(strings.TrimPrefix(event.Command, "/"))
		args = strings.Fields(command)
		if len(args) == 0 {
			return
		}
		cmd = strings.ToLower(args[0])
	}

	if sess == nil {
		logger.Info("%s issued command: %s", source, command)
	} else {
		logger.Debug("%s issued command: %s", source, command)
	}

	if l.apiRuntime != nil {
		if registered, ok := l.apiRuntime.Commands.Lookup(cmd); ok {
			if registered.ConsoleOnly && sess != nil {
				reply(lang.T("cmd.console_only"))
				return
			}
			if registered.PlayerOnly && sess == nil {
				reply(lang.T("cmd.player_only"))
				return
			}
			if !l.apiCommandAllowed(sess, registered) {
				reply(lang.T("cmd.no_permission"))
				return
			}
			registered.Handler(&apiCommandContext{listener: l, sess: sess, source: source, args: args[1:], replyFn: customReply})
			return
		}
	}

	if spec, ok := builtinCommandSpec(cmd); ok {
		if l.apiRuntime != nil {
			if registered, overridden := l.apiRuntime.Commands.Lookup(spec.Name); overridden {
				if registered.ConsoleOnly && sess != nil {
					reply(lang.T("cmd.console_only"))
					return
				}
				if registered.PlayerOnly && sess == nil {
					reply(lang.T("cmd.player_only"))
					return
				}
				if !l.apiCommandAllowed(sess, registered) {
					reply(lang.T("cmd.no_permission"))
					return
				}
				registered.Handler(&apiCommandContext{listener: l, sess: sess, source: source, args: args[1:], replyFn: customReply})
				return
			}
			if l.apiRuntime.Commands.IsBuiltinDisabled(spec.Name) || l.apiRuntime.Commands.IsBuiltinDisabled(cmd) {
				reply(lang.T("cmd.unknown", cmd))
				return
			}
		}
		if spec.ConsoleOnly && sess != nil {
			reply(lang.T("cmd.console_only"))
			return
		}
		if spec.PlayerOnly && sess == nil {
			reply(lang.T("cmd.player_only"))
			return
		}
		if !l.hasPermission(sess, spec.Permission, spec.DefaultAllowed) {
			reply(lang.T("cmd.no_perm_node", spec.Permission))
			return
		}
	}

	switch cmd {
	case "help", "?":
		names := l.visibleCommandNames(sess)
		if len(names) == 0 {
			reply(lang.T("cmd.help.empty"))
			return
		}
		reply(lang.T("cmd.help.list", strings.Join(names, "§7, §f/")))

	case "list":
		sessions := l.sessions.all()
		reply(lang.T("cmd.list.header", l.sessions.onlineCount()))
		for _, s := range sessions {
			if !s.isClosed() && s.State() == StateSpawned {
				reply("§7- §f" + s.Name())
			}
		}

	case "status":
		for _, line := range l.statusLines() {
			reply(line)
		}
	case "tps", "stats":
		reply(lang.T(
			"cmd.tps.stats",
			l.sessions.onlineCount(),
			world.Default.ChunkCount(),
			world.Default.DirtyCount(),
			l.dropCount(),
		))

	case "save":
		if err := world.Default.Save(worldDirPath()); err != nil {
			reply(lang.T("cmd.save.err", err.Error()))
		} else {
			reply(lang.T("cmd.save.ok", world.Default.DirtyCount()))
		}

	case "say":
		if len(args) < 2 {
			reply(lang.T("cmd.say.usage"))
			return
		}

		msg := sanitizeChat(strings.Join(args[1:], " "))
		if msg == "" {
			return
		}

		l.broadcastMessage("§d[Server] §f" + msg)
		reply(lang.T("cmd.say.sent"))

	case "gm", "gamemode":
		if sess == nil {
			reply(lang.T("cmd.gm.console_hint"))
			return
		}

		if len(args) < 2 {
			reply(lang.T("cmd.gm.usage"))
			return
		}

		gm, err := strconv.Atoi(args[1])
		if err != nil || gm < 0 || gm > 3 {
			reply(lang.T("cmd.gm.usage"))
			return
		}

		l.sendGameMode(sess, int32(gm))
		reply(lang.T("cmd.gm.changed", gm))

	case "gmall":
		if len(args) < 2 {
			reply(lang.T("cmd.gmall.usage"))
			return
		}

		gm, err := strconv.Atoi(args[1])
		if err != nil || gm < 0 || gm > 3 {
			reply(lang.T("cmd.gmall.usage"))
			return
		}

		for _, s := range l.sessions.all() {
			l.sendGameMode(s, int32(gm))
			l.sendMessage(s, lang.T("cmd.gm.changed", gm))
		}

		reply(lang.T("cmd.gmall.ok"))

	case "kick":
		if len(args) < 2 {
			reply(lang.T("cmd.kick.usage"))
			return
		}

		target := strings.Join(args[1:], " ")
		found := false

		for _, s := range l.sessions.all() {
			if !strings.EqualFold(s.Name(), target) {
				continue
			}

			l.sendPackets(s, packet.Disconnect(lang.T("kick.kicked")))
			l.closeSession(s, lang.T("reason.kick"))

			found = true
		}

		if found {
			reply(lang.T("cmd.kick.ok"))
		} else {
			reply(lang.T("cmd.player_not_found"))
		}

	case "ban":
		if len(args) < 2 {
			reply(lang.T("cmd.ban.usage"))
			return
		}

		target := args[1]
		reason := ""
		if len(args) >= 3 {
			reason = strings.Join(args[2:], " ")
		}
		entry := access.Banned.AddEntry(target, reason, 0)
		kickMsg := formatBanKickMessage(entry, false)

		for _, s := range l.sessions.all() {
			if !strings.EqualFold(s.Name(), target) {
				continue
			}

			l.sendPackets(s, packet.Disconnect(kickMsg))
			l.closeSession(s, lang.T("reason.ban"))
		}

		reply(lang.T("cmd.ban.ok", target))

	case "unban", "pardon":
		if len(args) < 2 {
			reply(lang.T("cmd.unban.usage"))
			return
		}

		target := strings.Join(args[1:], " ")

		if access.Banned.Remove(target) {
			reply(lang.T("cmd.unban.ok", target))
		} else {
			reply(lang.T("cmd.unban.not_found"))
		}

	case "banlist":
		if len(args) >= 2 && strings.EqualFold(args[1], "ips") {
			entries := access.BannedIPs.Entries()
			reply(lang.T("cmd.banlist.ips_header", len(entries)))
			for _, e := range entries {
				line := "§7- §f" + e.Target
				if e.Reason != "" {
					line += " §7(" + e.Reason + ")"
				}
				reply(line)
			}
			return
		}
		entries := access.Banned.Entries()

		reply(lang.T("cmd.banlist.header", len(entries)))

		for _, e := range entries {
			line := "§7- §f" + e.Target
			if e.Reason != "" {
				line += " §7(" + e.Reason + ")"
			}
			reply(line)
		}

	case "whitelist", "wl":
		if len(args) < 2 {
			reply(lang.T("cmd.wl.usage"))
			return
		}

		switch strings.ToLower(args[1]) {
		case "on":
			config.Properties.Whitelist = true
			reply(lang.T("cmd.wl.on"))

		case "off":
			config.Properties.Whitelist = false
			reply(lang.T("cmd.wl.off"))

		case "add":
			if len(args) < 3 {
				reply(lang.T("cmd.wl.add.usage"))
				return
			}

			target := strings.Join(args[2:], " ")
			access.Whitelist.Add(target)
			reply(lang.T("cmd.wl.add.ok", target))

		case "remove":
			if len(args) < 3 {
				reply(lang.T("cmd.wl.remove.usage"))
				return
			}

			target := strings.Join(args[2:], " ")

			if access.Whitelist.Remove(target) {
				reply(lang.T("cmd.wl.remove.ok", target))
			} else {
				reply(lang.T("cmd.wl.remove.missing"))
			}

		case "list":
			names := access.Whitelist.All()

			reply(lang.T("cmd.wl.list.header", onOff(config.Properties.Whitelist), len(names)))

			for _, n := range names {
				reply("§7- §f" + n)
			}

		default:
			reply(lang.T("cmd.wl.usage"))
		}

	case "op":
		if sess != nil {
			reply(lang.T("cmd.console_only"))
			return
		}

		if len(args) < 2 {
			reply(lang.T("cmd.op.usage"))
			return
		}

		target := strings.Join(args[1:], " ")
		for _, online := range l.sessions.all() {
			if !strings.EqualFold(online.Name(), target) && !strings.EqualFold(online.Identity(), target) {
				continue
			}
			identity, _ := permissionIdentity(online)
			target = identity
			break
		}

		access.Ops.Add(target)

		for _, s := range l.sessions.all() {
			identity, trusted := permissionIdentity(s)
			if trusted && strings.EqualFold(identity, target) {
				l.sendMessage(s, lang.T("cmd.op.granted_player"))
				l.syncCommandPermissions(s)
			}
		}

		reply(lang.T("cmd.op.ok", target))

	case "deop":
		if sess != nil {
			reply(lang.T("cmd.console_only"))
			return
		}

		if len(args) < 2 {
			reply(lang.T("cmd.deop.usage"))
			return
		}

		target := strings.Join(args[1:], " ")

		if access.Ops.Remove(target) {
			for _, s := range l.sessions.all() {
				if strings.EqualFold(s.Identity(), target) {
					l.sendMessage(s, lang.T("cmd.deop.revoked_player"))
					l.syncCommandPermissions(s)
				}
			}
			reply(lang.T("cmd.deop.ok", target))
		} else {
			reply(lang.T("cmd.deop.missing"))
		}

	case "oplist":
		if sess != nil {
			reply(lang.T("cmd.console_only"))
			return
		}

		names := access.Ops.All()

		reply(lang.T("cmd.oplist.header", len(names)))

		for _, n := range names {
			reply("§7- §f" + n)
		}

	case "kill":
		if sess == nil {
			reply(lang.T("cmd.player_ingame"))
			return
		}

		if sess.GameMode() == 1 || sess.GameMode() == 3 {
			reply(lang.T("cmd.kill.creative"))
			return
		}

		l.applyDamageEvent(sess, combat.Damage{Cause: combat.CauseSuicide, Amount: packet.MaxHealth}, lang.T("death.suicide"))

	case "health", "hp":
		if sess == nil {
			reply(lang.T("cmd.player_ingame"))
			return
		}

		reply(lang.T("cmd.health.value", sess.Health(), float32(packet.MaxHealth)))

	case "xp":
		if len(args) < 2 {
			reply(lang.T("cmd.xp.usage"))
			return
		}
		target := sess
		if len(args) >= 3 {
			target = nil
			query := strings.Join(args[2:], " ")
			for _, online := range l.sessions.all() {
				if strings.EqualFold(online.Name(), query) || strings.EqualFold(online.Identity(), query) {
					target = online
					break
				}
			}
		}
		if target == nil {
			if sess == nil && len(args) < 3 {
				reply(lang.T("cmd.xp.need_player"))
			} else {
				reply(lang.T("cmd.player_not_found"))
			}
			return
		}
		raw := args[1]
		if strings.HasSuffix(strings.ToLower(raw), "l") {
			value, err := strconv.Atoi(strings.TrimSuffix(strings.TrimSuffix(raw, "L"), "l"))
			if err != nil || value == 0 {
				reply(lang.T("cmd.xp.usage"))
				return
			}
			level, _, progress := target.addXPLevels(int32(value))
			l.sendPackets(target, packet.UpdateExperience(target.EntityID, level, progress))
			if value > 0 {
				x, y, z := target.Position()
				l.sendPackets(target, packet.LevelSoundEvent(55, x, y, z, -1, 1))
			}
			reply(lang.T("cmd.xp.level_ok", target.Name(), level))
			return
		}
		value, err := strconv.Atoi(raw)
		if err != nil || value <= 0 {
			reply(lang.T("cmd.xp.positive"))
			return
		}
		level, total, progress := target.addXP(int32(value))
		x, y, z := target.Position()
		l.sendPackets(target,
			packet.LevelEvent(1051, x, y, z, 0),
			packet.UpdateExperience(target.EntityID, level, progress),
		)
		if lang.IsEnglish() {
			reply(lang.T("cmd.xp.added", value, target.Name(), total))
		} else {
			reply(lang.T("cmd.xp.added", target.Name(), value, total))
		}

	case "permission", "perm":
		if len(args) < 3 {
			reply(lang.T("cmd.perm.usage"))
			return
		}
		target := args[1]
		action := strings.ToLower(args[2])
		switch action {
		case "list":
			nodes := access.Permissions.List(target)
			if len(nodes) == 0 {
				reply(lang.T("cmd.perm.none", target))
				return
			}
			keys := make([]string, 0, len(nodes))
			for node := range nodes {
				keys = append(keys, node)
			}
			sort.Strings(keys)
			reply(lang.T("cmd.perm.header", target))
			for _, node := range keys {
				state := "§cdeny"
				if nodes[node] {
					state = "§agrant"
				}
				reply("§7- §f" + node + " §7= " + state)
			}
		case "grant", "deny":
			if len(args) < 4 {
				reply(lang.T("cmd.perm.action_usage", action))
				return
			}
			node := strings.ToLower(args[3])
			if !access.Permissions.Set(target, node, action == "grant") {
				reply(lang.T("cmd.perm.invalid"))
				return
			}
			reply(lang.T("cmd.perm.updated", target, node))
			l.syncPermissionsByIdentity(target)
		case "unset", "remove":
			if len(args) < 4 {
				reply(lang.T("cmd.perm.unset_usage"))
				return
			}
			node := strings.ToLower(args[3])
			if access.Permissions.Unset(target, node) {
				reply(lang.T("cmd.perm.unset_ok", target, node))
				l.syncPermissionsByIdentity(target)
			} else {
				reply(lang.T("cmd.perm.unset_none"))
			}
		default:
			reply(lang.T("cmd.perm.usage"))
		}

	case "time":
		if len(args) < 2 || strings.ToLower(args[1]) == "query" {
			t := world.Time()
			reply(lang.T("cmd.time.query", t, world.TimeName(t)))
			return
		}

		if !l.hasPermission(sess, "controcarro.command.time.set", false) {
			reply(lang.T("cmd.no_perm_node", "controcarro.command.time.set"))
			return
		}

		if strings.ToLower(args[1]) != "set" || len(args) < 3 {
			reply(lang.T("cmd.time.usage"))
			return
		}

		var target int32

		switch strings.ToLower(args[2]) {
		case "day":
			target = world.TimeDay
		case "noon":
			target = world.TimeNoon
		case "sunset":
			target = world.TimeSunset
		case "night":
			target = world.TimeNight
		case "midnight":
			target = world.TimeMidnight
		default:
			v, err := strconv.Atoi(args[2])
			if err != nil {
				reply(lang.T("cmd.time.set_usage"))
				return
			}

			target = int32(v)
		}

		world.SetTime(target)
		l.broadcast(packet.SetTime(world.Time()))

		reply(lang.T("cmd.time.set_ok", world.Time(), world.TimeName(world.Time())))

	case "stop":
		if msg := config.Core.Messages.Shutdown; msg != "" {
			l.broadcastMessage(msg)
		}

		go l.Close()

	default:
		if l.handleExtendedCommand(cmd, args, sess, reply) {
			return
		}
		if l.handleAdminCommand(cmd, args, sess, reply) {
			return
		}
		if l.handleWorldCommand(cmd, args, sess, reply) {
			return
		}
		reply(lang.T("cmd.unknown", cmd))
	}
}

type commandSpec struct {
	Name           string
	Aliases        []string
	Description    string
	ParamType      string
	Permission     string
	DefaultAllowed bool
	PlayerOnly     bool
	ConsoleOnly    bool
}

var commandSpecs = []commandSpec{
	{Name: "gamemode", Aliases: []string{"gm"}, Description: "Change gamemode", ParamType: "int", Permission: "controcarro.command.gamemode", PlayerOnly: true},
	{Name: "say", Description: "Broadcast message", ParamType: "rawtext", Permission: "controcarro.command.say"},
	{Name: "list", Description: "List players", ParamType: "rawtext", Permission: "controcarro.command.list", DefaultAllowed: true},
	{Name: "status", Description: "Server health and performance", ParamType: "rawtext", Permission: "controcarro.command.status", DefaultAllowed: true},
	{Name: "tps", Aliases: []string{"stats"}, Description: "Server stats", ParamType: "rawtext", Permission: "controcarro.command.tps", DefaultAllowed: true},
	{Name: "help", Aliases: []string{"?"}, Description: "Show commands", ParamType: "rawtext", Permission: "controcarro.command.help", DefaultAllowed: true},
	{Name: "kick", Description: "Kick a player", ParamType: "rawtext", Permission: "controcarro.command.kick"},
	{Name: "ban", Description: "Ban a player", ParamType: "rawtext", Permission: "controcarro.command.ban"},
	{Name: "unban", Aliases: []string{"pardon"}, Description: "Unban a player", ParamType: "rawtext", Permission: "controcarro.command.unban"},
	{Name: "tempban", Description: "Temporarily ban a player", ParamType: "rawtext", Permission: "controcarro.command.ban"},
	{Name: "ban-ip", Aliases: []string{"banip"}, Description: "Ban an IP address", ParamType: "rawtext", Permission: "controcarro.command.banip"},
	{Name: "unban-ip", Aliases: []string{"pardon-ip", "unbanip"}, Description: "Unban an IP address", ParamType: "rawtext", Permission: "controcarro.command.unbanip"},
	{Name: "banlist", Description: "List banned players or IPs", ParamType: "rawtext", Permission: "controcarro.command.banlist"},
	{Name: "tp", Aliases: []string{"teleport"}, Description: "Teleport a player", ParamType: "rawtext", Permission: "controcarro.command.teleport"},
	{Name: "spawn", Description: "Teleport to world spawn", ParamType: "rawtext", Permission: "controcarro.command.spawn", DefaultAllowed: true},
	{Name: "setspawn", Description: "Set world spawn point", ParamType: "rawtext", Permission: "controcarro.command.setspawn"},
	{Name: "tell", Aliases: []string{"msg", "w"}, Description: "Send a private message", ParamType: "rawtext", Permission: "controcarro.command.tell", DefaultAllowed: true},
	{Name: "me", Description: "Broadcast an action message", ParamType: "rawtext", Permission: "controcarro.command.me", DefaultAllowed: true},
	{Name: "difficulty", Description: "Get or set difficulty", ParamType: "rawtext", Permission: "controcarro.command.difficulty"},
	{Name: "seed", Description: "Display world seed", ParamType: "rawtext", Permission: "controcarro.command.seed", DefaultAllowed: true},
	{Name: "version", Aliases: []string{"ver"}, Description: "Show server version", ParamType: "rawtext", Permission: "controcarro.command.version", DefaultAllowed: true},
	{Name: "setblock", Description: "Set a single block", ParamType: "rawtext", Permission: "controcarro.command.setblock"},
	{Name: "transfer", Description: "Transfer a player to another server", ParamType: "rawtext", Permission: "controcarro.command.transfer"},
	{Name: "timings", Description: "Server performance profiler", ParamType: "rawtext", Permission: "controcarro.command.timings"},
	{Name: "world", Aliases: []string{"mw"}, Description: "Manage and switch worlds", ParamType: "rawtext", Permission: "controcarro.command.world"},
	{Name: "whitelist", Aliases: []string{"wl"}, Description: "Manage the whitelist", ParamType: "rawtext", Permission: "controcarro.command.whitelist"},
	{Name: "gmall", Description: "Change gamemode for everyone", ParamType: "rawtext", Permission: "controcarro.command.gamemode.all"},
	{Name: "save", Description: "Save the world", ParamType: "rawtext", Permission: "controcarro.command.save"},
	{Name: "time", Description: "Get or set the world time", ParamType: "rawtext", Permission: "controcarro.command.time", DefaultAllowed: true},
	{Name: "weather", Description: "Get or set weather", ParamType: "rawtext", Permission: "controcarro.command.weather"},
	{Name: "gamerule", Aliases: []string{"gr"}, Description: "Get or set gamerules", ParamType: "rawtext", Permission: "controcarro.command.gamerule"},
	{Name: "effect", Description: "Apply or clear potion effects", ParamType: "rawtext", Permission: "controcarro.command.effect"},
	{Name: "enchant", Description: "Enchant held item", ParamType: "rawtext", Permission: "controcarro.command.enchant", PlayerOnly: true},
	{Name: "summon", Description: "Summon a mob", ParamType: "rawtext", Permission: "controcarro.command.summon"},
	{Name: "clear", Description: "Clear player inventory", ParamType: "rawtext", Permission: "controcarro.command.clear"},
	{Name: "give", Description: "Give an item stack", ParamType: "rawtext", Permission: "controcarro.command.give"},
	{Name: "fill", Description: "Fill blocks in a region", ParamType: "rawtext", Permission: "controcarro.command.fill"},
	{Name: "plugins", Aliases: []string{"pl"}, Description: "List loaded plugins", ParamType: "rawtext", Permission: "controcarro.command.plugins", DefaultAllowed: true},
	{Name: "kill", Description: "Kill yourself", ParamType: "rawtext", Permission: "controcarro.command.kill", DefaultAllowed: true, PlayerOnly: true},
	{Name: "health", Aliases: []string{"hp"}, Description: "Show your health", ParamType: "rawtext", Permission: "controcarro.command.health", DefaultAllowed: true, PlayerOnly: true},
	{Name: "xp", Description: "Give experience", ParamType: "rawtext", Permission: "controcarro.command.xp"},
	{Name: "permission", Aliases: []string{"perm"}, Description: "Manage player permissions", ParamType: "rawtext", Permission: "controcarro.command.permission"},
	{Name: "stop", Description: "Stop the server", ParamType: "rawtext", Permission: "controcarro.command.stop"},
	{Name: "op", Description: "Grant operator", ParamType: "rawtext", Permission: "controcarro.command.op", ConsoleOnly: true},
	{Name: "deop", Description: "Remove operator", ParamType: "rawtext", Permission: "controcarro.command.deop", ConsoleOnly: true},
	{Name: "oplist", Description: "List operators", ParamType: "rawtext", Permission: "controcarro.command.oplist", ConsoleOnly: true},
}

func builtinCommandSpec(name string) (commandSpec, bool) {
	name = strings.ToLower(strings.TrimSpace(strings.TrimPrefix(name, "/")))
	for _, spec := range commandSpecs {
		if spec.Name == name {
			return spec, true
		}
		for _, alias := range spec.Aliases {
			if alias == name {
				return spec, true
			}
		}
	}
	return commandSpec{}, false
}

func (l *Engine) hasPermission(sess *Session, node string, defaultAllowed bool) bool {
	if sess == nil {
		return true
	}
	if node == "" {
		return defaultAllowed
	}
	identity, trusted := permissionIdentity(sess)
	if !trusted {
		return defaultAllowed
	}
	if value, ok := access.Permissions.Explicit(identity, node); ok {
		return value
	}
	if access.Ops.Has(identity) {
		return true
	}
	return defaultAllowed
}

func (l *Engine) apiCommandAllowed(sess *Session, command ccapi.Command) bool {
	defaultAllowed := command.Default == ccapi.PermissionEveryone
	if command.Default == ccapi.PermissionOperator || command.Default == ccapi.PermissionNone {
		defaultAllowed = false
	}
	if command.Permission == "" {
		if command.Default == ccapi.PermissionOperator {
			return isAdmin(sess)
		}
		return defaultAllowed || sess == nil
	}
	return l.hasPermission(sess, command.Permission, defaultAllowed)
}

func (l *Engine) syncCommandPermissions(sess *Session) {
	if sess == nil || sess.isClosed() || sess.State() != StateSpawned {
		return
	}
	l.sendPackets(sess,
		packet.AdventureSettings(sess.GameMode(), isAdmin(sess)),
		l.buildAvailableCommands(sess),
	)
}

func (l *Engine) syncPermissionsByIdentity(identity string) {
	for _, sess := range l.sessions.all() {
		if strings.EqualFold(sess.Identity(), identity) {
			l.syncCommandPermissions(sess)
		}
	}
}

func (l *Engine) visibleCommandNames(sess *Session) []string {
	names := make([]string, 0, len(commandSpecs))
	for _, spec := range commandSpecs {
		if l.apiRuntime != nil && (l.apiRuntime.Commands.Has(spec.Name) || l.apiRuntime.Commands.IsBuiltinDisabled(spec.Name)) {
			continue
		}
		if sess != nil && spec.ConsoleOnly {
			continue
		}
		if sess == nil && spec.PlayerOnly {
			continue
		}
		if !l.hasPermission(sess, spec.Permission, spec.DefaultAllowed) {
			continue
		}
		names = append(names, spec.Name)
	}
	if l.apiRuntime != nil {
		for _, cmd := range l.apiRuntime.Commands.Commands() {
			if sess != nil && cmd.ConsoleOnly {
				continue
			}
			if sess == nil && cmd.PlayerOnly {
				continue
			}
			if l.apiCommandAllowed(sess, cmd) {
				names = append(names, cmd.Name)
			}
		}
	}
	sort.Strings(names)
	return names
}

type cmdParam struct {
	Name     string `json:"name"`
	Type     string `json:"type"`
	Optional bool   `json:"optional"`
}

type cmdOverload struct {
	Input struct {
		Parameters []cmdParam `json:"parameters"`
	} `json:"input"`
	Output struct{} `json:"output"`
}

type cmdVersion struct {
	Aliases     []string               `json:"aliases"`
	Description string                 `json:"description"`
	Overloads   map[string]cmdOverload `json:"overloads"`
	Permission  string                 `json:"permission"`
}

type cmdDef struct {
	Versions []cmdVersion `json:"versions"`
}

func makeCmdDef(spec commandSpec) cmdDef {
	overloadKey := "default"
	paramName := "args"

	if spec.ParamType == "int" {
		overloadKey = "byId"
		paramName = "gameMode"
	}

	ov := cmdOverload{}
	ov.Input.Parameters = []cmdParam{{Name: paramName, Type: spec.ParamType, Optional: spec.ParamType != "int"}}

	return cmdDef{
		Versions: []cmdVersion{{
			Aliases:     spec.Aliases,
			Description: spec.Description,
			Overloads:   map[string]cmdOverload{overloadKey: ov},
			Permission:  "any",
		}},
	}
}

func buildCommandsJSON(specs []commandSpec, extra []ccapi.Command) []byte {
	all := make(map[string]cmdDef)

	for _, spec := range specs {
		def := makeCmdDef(spec)
		all[spec.Name] = def
	}

	for _, command := range extra {
		paramType := command.ParamType
		if paramType != "int" {
			paramType = "rawtext"
		}
		spec := commandSpec{Name: command.Name, Aliases: command.Aliases, Description: command.Description, ParamType: paramType}
		def := makeCmdDef(spec)
		all[spec.Name] = def
	}

	data, err := json.Marshal(all)
	if err != nil {
		logger.Warn("Failed to build command list: %v", err)
		return nil
	}
	return data
}

func (l *Engine) buildAvailableCommands(target ...*Session) []byte {
	var sess *Session
	if len(target) != 0 {
		sess = target[0]
	}

	specs := make([]commandSpec, 0, len(commandSpecs))
	for _, spec := range commandSpecs {
		if l.apiRuntime != nil && (l.apiRuntime.Commands.Has(spec.Name) || l.apiRuntime.Commands.IsBuiltinDisabled(spec.Name)) {
			continue
		}
		if sess != nil && spec.ConsoleOnly {
			continue
		}
		if sess == nil && spec.PlayerOnly {
			continue
		}
		if !l.hasPermission(sess, spec.Permission, spec.DefaultAllowed) {
			continue
		}
		specs = append(specs, spec)
	}

	var extra []ccapi.Command
	if l.apiRuntime != nil {
		for _, cmd := range l.apiRuntime.Commands.Commands() {
			if sess != nil && cmd.ConsoleOnly {
				continue
			}
			if sess == nil && cmd.PlayerOnly {
				continue
			}
			if l.apiCommandAllowed(sess, cmd) {
				extra = append(extra, cmd)
			}
		}
	}

	b := new(bytes.Buffer)
	b.WriteByte(0x4e)
	protocol.WriteString(b, string(buildCommandsJSON(specs, extra)))
	protocol.WriteString(b, "")
	return b.Bytes()
}

func (l *Engine) handleCommandPacket(sess *Session, data []byte) {
	if len(data) < 2 {
		return
	}

	if !sess.allowAction() {
		if sess.floodWarnOnce() {
			l.sendMessage(sess, lang.T("chat.antiflood"))
			logger.Info("[ANTIFLOOD] %s exceeded chat/command rate limit", sess.Name())
		}

		return
	}

	stream := protocol.NewReader(data[1:])

	command := stream.StringLimit(4096)
	_ = stream.StringLimit(4096)

	_ = stream.VarInt()
	_ = stream.VarInt()
	_ = stream.Byte()
	_ = stream.VarLong()

	inputJSON := stream.StringLimit(32768)
	_ = stream.StringLimit(4096)
	if stream.Err() != nil {
		return
	}

	command = strings.TrimPrefix(command, "/")

	if inputJSON != "" && inputJSON != "null" {
		var input map[string]interface{}

		if err := json.Unmarshal([]byte(inputJSON), &input); err == nil {
			command += argsFromInput(input)
		}
	}

	l.safeCommand(sess.Name(), sess, command)
}

func argsFromInput(input map[string]interface{}) string {
	for _, key := range []string{"args", "gameMode", "mode"} {
		v, ok := input[key]
		if !ok {
			continue
		}

		switch t := v.(type) {
		case string:
			if t != "" {
				return " " + t
			}
		case float64:
			return " " + strconv.Itoa(int(t))
		}
	}

	return ""
}
