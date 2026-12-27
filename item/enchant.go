//   _____            _             _____
//  / ____|          | |           / ____|
// | |     ___  _ __ | |_ _ __ ___| |     __ _ _ __ _ __ ___
// | |    / _ \| '_ \| __| '__/ _ \ |    / _` | '__| '__/ _ \
// | |___| (_) | | | | |_| | | (_) | |___| (_| | |  | | | (_) |
//  \_____\___/|_| |_|\__|_|  \___/ \_____\__,_|_|  |_|  \___/
// author: vk.com/kamacyta

package item

import (
	"bytes"
	"encoding/binary"
	"math/rand"
	"sort"
	"strconv"
	"strings"

	"ControCarro/protocol"
)

const (
	EnchProtection           int16 = 0
	EnchFireProtection       int16 = 1
	EnchFeatherFalling       int16 = 2
	EnchBlastProtection      int16 = 3
	EnchProjectileProtection int16 = 4
	EnchThorns               int16 = 5
	EnchRespiration          int16 = 6
	EnchDepthStrider         int16 = 7
	EnchAquaAffinity         int16 = 8
	EnchSharpness            int16 = 9
	EnchSmite                int16 = 10
	EnchBaneOfArthropods     int16 = 11
	EnchKnockback            int16 = 12
	EnchFireAspect           int16 = 13
	EnchLooting              int16 = 14
	EnchEfficiency           int16 = 15
	EnchSilkTouch            int16 = 16
	EnchUnbreaking           int16 = 17
	EnchFortune              int16 = 18
	EnchPower                int16 = 19
	EnchPunch                int16 = 20
	EnchFlame                int16 = 21
	EnchInfinity             int16 = 22
	EnchLuckOfTheSea         int16 = 23
	EnchLure                 int16 = 24
	EnchFrostWalker          int16 = 25
	EnchMending              int16 = 26

	IDEnchantedBook int32 = 403
)

type Enchantment struct {
	ID    int16
	Level int16
}

type EnchantSpec struct {
	ID       int16
	Name     string
	MaxLevel int16
	Weight   int
}

var enchantSpecs = map[int16]EnchantSpec{
	EnchProtection:           {EnchProtection, "protection", 4, 10},
	EnchFireProtection:       {EnchFireProtection, "fire_protection", 4, 5},
	EnchFeatherFalling:       {EnchFeatherFalling, "feather_falling", 4, 5},
	EnchBlastProtection:      {EnchBlastProtection, "blast_protection", 4, 2},
	EnchProjectileProtection: {EnchProjectileProtection, "projectile_protection", 4, 5},
	EnchThorns:               {EnchThorns, "thorns", 3, 1},
	EnchRespiration:          {EnchRespiration, "respiration", 3, 2},
	EnchDepthStrider:         {EnchDepthStrider, "depth_strider", 3, 2},
	EnchAquaAffinity:         {EnchAquaAffinity, "aqua_affinity", 1, 2},
	EnchSharpness:            {EnchSharpness, "sharpness", 5, 10},
	EnchSmite:                {EnchSmite, "smite", 5, 5},
	EnchBaneOfArthropods:     {EnchBaneOfArthropods, "bane_of_arthropods", 5, 5},
	EnchKnockback:            {EnchKnockback, "knockback", 2, 5},
	EnchFireAspect:           {EnchFireAspect, "fire_aspect", 2, 2},
	EnchLooting:              {EnchLooting, "looting", 3, 2},
	EnchEfficiency:           {EnchEfficiency, "efficiency", 5, 10},
	EnchSilkTouch:            {EnchSilkTouch, "silk_touch", 1, 1},
	EnchUnbreaking:           {EnchUnbreaking, "unbreaking", 3, 5},
	EnchFortune:              {EnchFortune, "fortune", 3, 2},
	EnchPower:                {EnchPower, "power", 5, 10},
	EnchPunch:                {EnchPunch, "punch", 2, 2},
	EnchFlame:                {EnchFlame, "flame", 1, 2},
	EnchInfinity:             {EnchInfinity, "infinity", 1, 1},
	EnchLuckOfTheSea:         {EnchLuckOfTheSea, "luck_of_the_sea", 3, 2},
	EnchLure:                 {EnchLure, "lure", 3, 2},
	EnchFrostWalker:          {EnchFrostWalker, "frost_walker", 2, 2},
	EnchMending:              {EnchMending, "mending", 1, 2},
}

func ParseEnchantmentID(raw string) (int16, bool) {
	key := strings.ToLower(strings.TrimPrefix(strings.TrimSpace(raw), "minecraft:"))
	for id, spec := range enchantSpecs {
		if spec.Name == key {
			return id, true
		}
	}
	if n, err := strconv.Atoi(key); err == nil {
		if _, ok := enchantSpecs[int16(n)]; ok {
			return int16(n), true
		}
	}
	return 0, false
}

func EnchantmentInfo(id int16) (EnchantSpec, bool) {
	s, ok := enchantSpecs[id]
	return s, ok
}

func EnchantmentsCompatible(a, b int16) bool {
	if a == b {
		return true
	}
	isProt := func(id int16) bool {
		return id == EnchProtection || id == EnchFireProtection || id == EnchBlastProtection || id == EnchProjectileProtection
	}
	if isProt(a) && isProt(b) {
		return false
	}
	isDmg := func(id int16) bool {
		return id == EnchSharpness || id == EnchSmite || id == EnchBaneOfArthropods
	}
	if isDmg(a) && isDmg(b) {
		return false
	}
	if (a == EnchSilkTouch && b == EnchFortune) || (a == EnchFortune && b == EnchSilkTouch) {
		return false
	}
	if (a == EnchInfinity && b == EnchMending) || (a == EnchMending && b == EnchInfinity) {
		return false
	}
	if (a == EnchDepthStrider && b == EnchFrostWalker) || (a == EnchFrostWalker && b == EnchDepthStrider) {
		return false
	}
	return true
}

func SameEnchantmentSet(a, b []Enchantment) bool {
	if len(a) != len(b) {
		return false
	}
	if len(a) == 0 {
		return true
	}
	am := make(map[int16]int16, len(a))
	for _, e := range a {
		if prev, dup := am[e.ID]; dup && prev != e.Level {
			return false
		}
		am[e.ID] = e.Level
	}
	for _, e := range b {
		if lvl, ok := am[e.ID]; !ok || lvl != e.Level {
			return false
		}
	}
	return true
}

func EnchantmentAppliesTo(itemID int32, enchID int16) bool {
	if itemID == IDEnchantedBook || itemID == 340 {
		_, ok := enchantSpecs[enchID]
		return ok
	}
	if enchID == EnchUnbreaking || enchID == EnchMending {
		return MaxDurability(itemID) > 0 || ArmorDurability(itemID) > 0
	}
	if armor, ok := ArmorInfoOf(itemID); ok {
		switch enchID {
		case EnchProtection, EnchFireProtection, EnchBlastProtection, EnchProjectileProtection, EnchThorns:
			return true
		case EnchRespiration, EnchAquaAffinity:
			return armor.Slot == 0
		case EnchFeatherFalling, EnchDepthStrider, EnchFrostWalker:
			return armor.Slot == 3
		}
		return false
	}
	if itemID == 346 {
		return enchID == EnchLuckOfTheSea || enchID == EnchLure
	}
	if itemID == 261 {
		return enchID == EnchPower || enchID == EnchPunch || enchID == EnchFlame || enchID == EnchInfinity
	}
	tt, _ := ToolOf(itemID)
	switch tt {
	case ToolSword:
		return enchID == EnchSharpness || enchID == EnchSmite || enchID == EnchBaneOfArthropods ||
			enchID == EnchKnockback || enchID == EnchFireAspect || enchID == EnchLooting
	case ToolPickaxe, ToolShovel:
		return enchID == EnchEfficiency || enchID == EnchSilkTouch || enchID == EnchFortune
	case ToolAxe:
		return enchID == EnchEfficiency || enchID == EnchSilkTouch || enchID == EnchFortune ||
			enchID == EnchSharpness || enchID == EnchSmite || enchID == EnchBaneOfArthropods
	case ToolShears:
		return enchID == EnchEfficiency
	}
	return false
}

type nbtField struct {
	typ     byte
	name    string
	payload []byte
}

func parseRootTagFields(tag string) ([]nbtField, bool) {
	if tag == "" {
		return nil, true
	}
	r := protocol.NewReader([]byte(tag))
	if r.Byte() != 10 || r.Err() != nil {
		return nil, false
	}
	if _, ok := readNBTStr(r); !ok {
		return nil, false
	}
	var fields []nbtField
	for {
		t := r.Byte()
		if r.Err() != nil {
			return nil, false
		}
		if t == 0 {
			break
		}
		name, ok := readNBTStr(r)
		if !ok {
			return nil, false
		}
		start := len(tag) - r.Remaining()
		if !skipNBTPayload(r, t, 0) {
			return nil, false
		}
		end := len(tag) - r.Remaining()
		fields = append(fields, nbtField{typ: t, name: name, payload: append([]byte(nil), tag[start:end]...)})
	}
	if r.Remaining() != 0 {
		return nil, false
	}
	return fields, true
}

func encodeRootTagFields(fields []nbtField) string {
	if len(fields) == 0 {
		return ""
	}
	b := new(bytes.Buffer)
	b.WriteByte(10)
	writeNBTStr(b, "")
	for _, f := range fields {
		b.WriteByte(f.typ)
		writeNBTStr(b, f.name)
		b.Write(f.payload)
	}
	b.WriteByte(0)
	return b.String()
}

func readNBTStr(r *protocol.Reader) (string, bool) {
	n := r.LShort()
	if r.Err() != nil || n > 16384 {
		return "", false
	}
	raw := r.Bytes(int(n))
	if r.Err() != nil {
		return "", false
	}
	return string(raw), true
}

func writeNBTStr(b *bytes.Buffer, s string) {
	protocol.WriteLShort(b, uint16(len(s)))
	b.WriteString(s)
}

func skipNBTPayload(r *protocol.Reader, typ byte, depth int) bool {
	if depth > 12 {
		return false
	}
	switch typ {
	case 1:
		_ = r.Byte()
	case 2:
		_ = r.LShort()
	case 3:
		_ = r.LInt()
	case 4:
		_ = r.Bytes(8)
	case 5:
		_ = r.Bytes(4)
	case 6:
		_ = r.Bytes(8)
	case 7:
		n := r.LInt()
		if r.Err() != nil || n < 0 || n > 65536 {
			return false
		}
		_ = r.Bytes(int(n))
	case 8:
		_, ok := readNBTStr(r)
		return ok
	case 9:
		sub := r.Byte()
		count := r.LInt()
		if r.Err() != nil || count < 0 || count > 4096 {
			return false
		}
		for i := int32(0); i < count; i++ {
			if !skipNBTPayload(r, sub, depth+1) {
				return false
			}
		}
	case 10:
		for {
			t := r.Byte()
			if r.Err() != nil {
				return false
			}
			if t == 0 {
				break
			}
			if _, ok := readNBTStr(r); !ok {
				return false
			}
			if !skipNBTPayload(r, t, depth+1) {
				return false
			}
		}
	case 11:
		count := r.LInt()
		if r.Err() != nil || count < 0 || count > 4096 {
			return false
		}
		_ = r.Bytes(int(count) * 4)
	case 12:
		count := r.LInt()
		if r.Err() != nil || count < 0 || count > 4096 {
			return false
		}
		_ = r.Bytes(int(count) * 8)
	default:
		return false
	}
	return r.Err() == nil
}

func (s Stack) Enchantments() []Enchantment {
	fields, ok := parseRootTagFields(s.Tag)
	if !ok {
		return nil
	}
	for _, f := range fields {
		if f.name != "ench" || f.typ != 9 {
			continue
		}
		r := protocol.NewReader(f.payload)
		sub := r.Byte()
		count := r.LInt()
		if r.Err() != nil || sub != 10 || count <= 0 || count > 64 {
			return nil
		}
		out := make([]Enchantment, 0, count)
		for i := int32(0); i < count; i++ {
			var e Enchantment
			var hasID, hasLvl bool
			for {
				t := r.Byte()
				if r.Err() != nil {
					return out
				}
				if t == 0 {
					break
				}
				name, ok := readNBTStr(r)
				if !ok {
					return out
				}
				if t == 2 && (name == "id" || name == "lvl") {
					v := int16(r.LShort())
					if name == "id" {
						e.ID, hasID = v, true
					} else {
						e.Level, hasLvl = v, true
					}
				} else if !skipNBTPayload(r, t, 2) {
					return out
				}
			}
			if hasID && hasLvl && e.Level > 0 {
				out = append(out, e)
			}
		}
		return out
	}
	return nil
}

func (s Stack) EnchantmentLevel(id int16) int16 {
	for _, e := range s.Enchantments() {
		if e.ID == id {
			return e.Level
		}
	}
	return 0
}

func encodeEnchListPayload(list []Enchantment) []byte {
	b := new(bytes.Buffer)
	b.WriteByte(10)
	protocol.WriteLInt(b, int32(len(list)))
	var shortBuf [2]byte
	for _, e := range list {
		b.WriteByte(2)
		writeNBTStr(b, "id")
		binary.LittleEndian.PutUint16(shortBuf[:], uint16(e.ID))
		b.Write(shortBuf[:])

		b.WriteByte(2)
		writeNBTStr(b, "lvl")
		binary.LittleEndian.PutUint16(shortBuf[:], uint16(e.Level))
		b.Write(shortBuf[:])

		b.WriteByte(0)
	}
	return b.Bytes()
}

func (s Stack) WithEnchantments(list []Enchantment) Stack {
	fields, ok := parseRootTagFields(s.Tag)
	if !ok {
		fields = nil
	}
	filtered := make([]nbtField, 0, len(fields)+1)
	for _, f := range fields {
		if f.name != "ench" {
			filtered = append(filtered, f)
		}
	}
	if len(list) > 0 {
		sorted := append([]Enchantment(nil), list...)
		sort.Slice(sorted, func(i, j int) bool { return sorted[i].ID < sorted[j].ID })
		filtered = append(filtered, nbtField{typ: 9, name: "ench", payload: encodeEnchListPayload(sorted)})
	}
	s.Tag = encodeRootTagFields(filtered)
	return s
}

func (s Stack) WithEnchantment(id, level int16) Stack {
	cur := s.Enchantments()
	updated := false
	for i := range cur {
		if cur[i].ID == id {
			cur[i].Level = level
			updated = true
			break
		}
	}
	if !updated && level > 0 {
		cur = append(cur, Enchantment{ID: id, Level: level})
	}
	return s.WithEnchantments(cur)
}

func CombineEnchantments(targetID int32, targetEnch, sacrificeEnch []Enchantment) ([]Enchantment, int32, bool) {
	if len(sacrificeEnch) == 0 {
		return targetEnch, 0, false
	}
	out := append([]Enchantment(nil), targetEnch...)
	var cost int32
	changed := false
	for _, incoming := range sacrificeEnch {
		spec, ok := enchantSpecs[incoming.ID]
		if !ok || incoming.Level <= 0 {
			continue
		}
		if !EnchantmentAppliesTo(targetID, incoming.ID) {
			continue
		}
		compatible := true
		existingIdx := -1
		for i, cur := range out {
			if cur.ID == incoming.ID {
				existingIdx = i
				break
			}
			if !EnchantmentsCompatible(cur.ID, incoming.ID) {
				compatible = false
				break
			}
		}
		if !compatible {
			continue
		}
		if existingIdx >= 0 {
			newLvl := out[existingIdx].Level
			if incoming.Level > newLvl {
				newLvl = incoming.Level
			} else if incoming.Level == newLvl && newLvl < spec.MaxLevel {
				newLvl++
			}
			if newLvl != out[existingIdx].Level {
				out[existingIdx].Level = newLvl
				cost += int32(newLvl)
				changed = true
			}
		} else {
			lvl := incoming.Level
			if lvl > spec.MaxLevel {
				lvl = spec.MaxLevel
			}
			out = append(out, Enchantment{ID: incoming.ID, Level: lvl})
			cost += int32(lvl)
			changed = true
		}
	}
	return out, cost, changed
}

func (s Stack) WithCustomColor(argb int32, set bool) Stack {
	fields, ok := parseRootTagFields(s.Tag)
	if !ok {
		fields = nil
	}
	filtered := make([]nbtField, 0, len(fields)+1)
	for _, f := range fields {
		if f.name != "customColor" {
			filtered = append(filtered, f)
		}
	}
	if set {
		var buf [4]byte
		binary.LittleEndian.PutUint32(buf[:], uint32(argb))
		filtered = append(filtered, nbtField{typ: 3, name: "customColor", payload: buf[:]})
	}
	s.Tag = encodeRootTagFields(filtered)
	return s
}

func (s Stack) CustomColor() (int32, bool) {
	fields, ok := parseRootTagFields(s.Tag)
	if !ok {
		return 0, false
	}
	for _, f := range fields {
		if f.name == "customColor" && f.typ == 3 && len(f.payload) == 4 {
			return int32(binary.LittleEndian.Uint32(f.payload)), true
		}
	}
	return 0, false
}

func UnbreakingConsumesDurability(stack Stack, isArmor bool, rng *rand.Rand) bool {
	lvl := int(stack.EnchantmentLevel(EnchUnbreaking))
	if lvl <= 0 {
		return true
	}
	if rng == nil {
		if isArmor {
			return rand.Float32() < 0.6+0.4/float32(lvl+1)
		}
		return rand.Intn(lvl+1) == 0
	}
	if isArmor {
		return rng.Float32() < 0.6+0.4/float32(lvl+1)
	}
	return rng.Intn(lvl+1) == 0
}

func RollEnchantments(itemID int32, tier, bookshelves int32, seed int64) []Enchantment {
	if tier < 1 {
		tier = 1
	}
	if tier > 3 {
		tier = 3
	}
	if bookshelves < 0 {
		bookshelves = 0
	}
	if bookshelves > 15 {
		bookshelves = 15
	}
	rng := rand.New(rand.NewSource(seed ^ int64(itemID)*73856093 ^ int64(tier)*19349663 ^ int64(bookshelves)*83492791))
	candidates := make([]EnchantSpec, 0, 12)
	for _, spec := range enchantSpecs {
		if spec.ID == EnchMending {
			continue
		}
		if EnchantmentAppliesTo(itemID, spec.ID) {
			candidates = append(candidates, spec)
		}
	}
	if len(candidates) == 0 {
		return nil
	}
	sort.Slice(candidates, func(i, j int) bool { return candidates[i].ID < candidates[j].ID })
	power := float64(tier*7+bookshelves*2) / 51.0
	pickOne := func(existing []Enchantment) (Enchantment, bool) {
		totalWeight := 0
		avail := make([]EnchantSpec, 0, len(candidates))
		for _, c := range candidates {
			ok := true
			for _, ex := range existing {
				if ex.ID == c.ID || !EnchantmentsCompatible(ex.ID, c.ID) {
					ok = false
					break
				}
			}
			if ok {
				avail = append(avail, c)
				totalWeight += c.Weight
			}
		}
		if totalWeight == 0 {
			return Enchantment{}, false
		}
		roll := rng.Intn(totalWeight)
		for _, c := range avail {
			roll -= c.Weight
			if roll < 0 {
				lvl := int16(1)
				if c.MaxLevel > 1 {
					scaled := int16(1 + int(power*float64(c.MaxLevel-1)+rng.Float64()*0.8))
					if scaled > c.MaxLevel {
						scaled = c.MaxLevel
					}
					if scaled < 1 {
						scaled = 1
					}
					lvl = scaled
				}
				return Enchantment{ID: c.ID, Level: lvl}, true
			}
		}
		return Enchantment{}, false
	}
	var out []Enchantment
	if e, ok := pickOne(out); ok {
		out = append(out, e)
	}
	if tier >= 2 && rng.Float64() < 0.35+power*0.35 {
		if e, ok := pickOne(out); ok {
			out = append(out, e)
		}
	}
	if tier == 3 && bookshelves >= 10 && rng.Float64() < 0.35 {
		if e, ok := pickOne(out); ok {
			out = append(out, e)
		}
	}
	return out
}

func BreakTicksWithModifiers(blockID int32, held Stack, hasteAmp, fatigueAmp int32) int32 {
	info, ok := blocks[blockID]
	if !ok {
		return 10
	}
	if info.Hardness < 0 {
		return -1
	}
	if info.Hardness == 0 {
		return 0
	}
	toolType, toolTier := ToolOf(held.ID)
	canHarvest := info.Tier == TierNone || (toolType == info.Tool && toolTier >= info.Tier)
	speed := float32(1)
	if info.Tool != ToolNone && toolType == info.Tool {
		speed = tierSpeed[toolTier]
		if eff := held.EnchantmentLevel(EnchEfficiency); eff > 0 {
			speed += float32(eff*eff + 1)
		}
	}
	if hasteAmp >= 0 {
		speed *= 1.0 + 0.2*float32(hasteAmp+1)
	}
	if fatigueAmp >= 0 {
		mult := float32(0.3)
		for i := int32(0); i < fatigueAmp && i < 3; i++ {
			mult *= 0.3
		}
		speed *= mult
	}
	mult := float32(5.0)
	if canHarvest {
		mult = 1.5
	}
	ticks := int32((info.Hardness * mult / speed) * 20)
	if ticks < 1 {
		ticks = 1
	}
	return ticks
}

func BlockDropWithEnchant(blockID, meta int32, held Stack, rng *rand.Rand) (dropID, dropMeta, count int32, ok bool) {
	if rng == nil {
		rng = rand.New(rand.NewSource(rand.Int63()))
	}
	if held.EnchantmentLevel(EnchSilkTouch) > 0 && CanHarvest(blockID, held.ID) {
		switch blockID {
		case 1, 2, 13, 16, 18, 20, 21, 56, 73, 74, 79, 89, 102, 110, 129, 130, 153, 161, 169:
			if blockID == 74 {
				blockID = 73
			}
			dm := int32(0)
			if blockID == 18 || blockID == 161 {
				dm = meta & 3
			}
			return blockID, dm, 1, true
		}
	}
	base := DropForTool(blockID, meta, held.ID)
	baseID, baseMeta, baseCount := base.ID, base.Damage, base.Count
	if baseID <= 0 || baseCount <= 0 {
		return 0, 0, 0, false
	}
	fortune := int(held.EnchantmentLevel(EnchFortune))
	if fortune > 0 {
		switch blockID {
		case 16, 21, 56, 73, 74, 129, 153:
			bonus := rng.Intn(fortune+2) - 1
			if bonus < 0 {
				bonus = 0
			}
			baseCount = baseCount * int32(bonus+1)
		case 89:
			baseCount += int32(rng.Intn(fortune + 1))
			if baseCount > 4 {
				baseCount = 4
			}
		case 13:
			if fortune >= 3 || rng.Intn(10-fortune*3) == 0 {
				return 318, 0, 1, true
			}
		}
	}
	return baseID, baseMeta, baseCount, true
}
