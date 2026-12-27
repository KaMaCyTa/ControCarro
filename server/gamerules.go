//   _____            _             _____
//  / ____|          | |           / ____|
// | |     ___  _ __ | |_ _ __ ___| |     __ _ _ __ _ __ ___
// | |    / _ \| '_ \| __| '__/ _ \ |    / _` | '__| '__/ _ \
// | |___| (_) | | | | |_| | | (_) | |___| (_| | |  | | | (_) |
//  \_____\___/|_| |_|\__|_|  \___/ \_____\__,_|_|  |_|  \___/
// author: vk.com/kamacyta

package server

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"ControCarro/packet"
	"ControCarro/world"
)

var canonicalGameRules = []string{
	"keepInventory",
	"doDaylightCycle",
	"doWeatherCycle",
	"doFireTick",
	"mobGriefing",
	"tntExplodes",
	"pvp",
	"fallDamage",
	"naturalRegeneration",
	"doTileDrops",
	"doMobLoot",
}

func defaultGameRules() map[string]bool {
	return map[string]bool{
		"keepInventory":       false,
		"doDaylightCycle":     true,
		"doWeatherCycle":      true,
		"doFireTick":          true,
		"mobGriefing":         true,
		"tntExplodes":         true,
		"pvp":                 true,
		"fallDamage":          true,
		"naturalRegeneration": true,
		"doTileDrops":         true,
		"doMobLoot":           true,
	}
}

func canonicalGameRuleName(name string) (string, bool) {
	q := strings.ToLower(strings.TrimSpace(name))
	for _, r := range canonicalGameRules {
		if strings.ToLower(r) == q {
			return r, true
		}
	}
	return "", false
}

func (l *Engine) ensureGameRulesLocked(rt *worldRuntime) {
	if rt.gameRules == nil {
		rt.gameRules = defaultGameRules()
	}
}

func (l *Engine) gameRuleBool(name string) bool {
	if l == nil {
		return defaultGameRules()[name]
	}
	rt := l.rtState()
	rt.rulesMu.RLock()
	rules := rt.gameRules
	if rules != nil {
		if v, ok := rules[name]; ok {
			rt.rulesMu.RUnlock()
			return v
		}
	}
	rt.rulesMu.RUnlock()
	if def, ok := defaultGameRules()[name]; ok {
		return def
	}
	return true
}

func (l *Engine) GameRule(name string) (bool, bool) {
	canon, ok := canonicalGameRuleName(name)
	if !ok {
		return false, false
	}
	return l.gameRuleBool(canon), true
}

func (l *Engine) SetGameRule(name string, value bool) (string, bool) {
	canon, ok := canonicalGameRuleName(name)
	if !ok {
		return "", false
	}
	rt := l.rtState()
	rt.rulesMu.Lock()
	l.ensureGameRulesLocked(rt)
	rt.gameRules[canon] = value
	rt.rulesMu.Unlock()

	l.broadcast(packet.GameRulesChanged(map[string]bool{canon: value}))
	_ = l.saveGameRules()
	return canon, true
}

func (l *Engine) GameRuleSnapshot() map[string]bool {
	rt := l.rtState()
	rt.rulesMu.RLock()
	defer rt.rulesMu.RUnlock()
	out := defaultGameRules()
	for k, v := range rt.gameRules {
		out[k] = v
	}
	return out
}

func (l *Engine) GameRuleNames() []string {
	out := append([]string(nil), canonicalGameRules...)
	sort.Strings(out)
	return out
}

func (l *Engine) syncGameRulesTo(sess *Session) {
	if sess == nil || sess.isClosed() {
		return
	}
	l.sendPackets(sess, packet.GameRulesChanged(l.GameRuleSnapshot()))
}

const levelDBGameRulesKey = "~cc_meta_gamerules"

func (l *Engine) saveGameRules() error {
	data, err := json.Marshal(l.GameRuleSnapshot())
	if err != nil {
		return err
	}
	return world.Default.PutMetaRecord(worldDirPath(), levelDBGameRulesKey, data)
}

func (l *Engine) loadGameRules() error {
	dir := worldDirPath()
	data, ok, err := world.Default.GetMetaRecord(dir, levelDBGameRulesKey)
	if err != nil {
		return err
	}
	if !ok {

		legacy := filepath.Join(dir, "gamerules.json")
		if raw, rerr := os.ReadFile(legacy); rerr == nil {
			data = raw
			ok = true
			_ = world.Default.PutMetaRecord(dir, levelDBGameRulesKey, raw)
			_ = os.Remove(legacy)
		}
	}
	if !ok || len(data) == 0 {
		return nil
	}
	var loaded map[string]bool
	if err := json.Unmarshal(data, &loaded); err != nil {
		return err
	}
	rt := l.rtState()
	rt.rulesMu.Lock()
	l.ensureGameRulesLocked(rt)
	for k, v := range loaded {
		if canon, ok := canonicalGameRuleName(k); ok {
			rt.gameRules[canon] = v
		}
	}
	rt.rulesMu.Unlock()
	return nil
}
