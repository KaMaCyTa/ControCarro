//   _____            _             _____
//  / ____|          | |           / ____|
// | |     ___  _ __ | |_ _ __ ___| |     __ _ _ __ _ __ ___
// | |    / _ \| '_ \| __| '__/ _ \ |    / _` | '__| '__/ _ \
// | |___| (_) | | | | |_| | | (_) | |___| (_| | |  | | | (_) |
//  \_____\___/|_| |_|\__|_|  \___/ \_____\__,_|_|  |_|  \___/
// author: vk.com/kamacyta

package playerdata

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"io"
	"math"
	"sort"

	"ControCarro/item"
)

const (
	tagEnd       = 0
	tagByte      = 1
	tagShort     = 2
	tagInt       = 3
	tagLong      = 4
	tagFloat     = 5
	tagDouble    = 6
	tagByteArray = 7
	tagString    = 8
	tagList      = 9
	tagCompound  = 10
	tagIntArray  = 11
)

type listValue struct {
	Type   byte
	Values []interface{}
}

func writeName(b *bytes.Buffer, name string) error {
	if len(name) > math.MaxUint16 {
		return fmt.Errorf("NBT name too long")
	}
	if err := binary.Write(b, binary.BigEndian, uint16(len(name))); err != nil {
		return err
	}
	_, err := b.WriteString(name)
	return err
}

func writeStringPayload(b *bytes.Buffer, value string) error {
	if len(value) > math.MaxUint16 {
		return fmt.Errorf("NBT string too long")
	}
	if err := binary.Write(b, binary.BigEndian, uint16(len(value))); err != nil {
		return err
	}
	_, err := b.WriteString(value)
	return err
}

func writeNamedHeader(b *bytes.Buffer, typ byte, name string) error {
	if err := b.WriteByte(typ); err != nil {
		return err
	}
	return writeName(b, name)
}

func writeByte(b *bytes.Buffer, name string, value int8) error {
	if err := writeNamedHeader(b, tagByte, name); err != nil {
		return err
	}
	return b.WriteByte(byte(value))
}

func writeShort(b *bytes.Buffer, name string, value int16) error {
	if err := writeNamedHeader(b, tagShort, name); err != nil {
		return err
	}
	return binary.Write(b, binary.BigEndian, value)
}

func writeInt(b *bytes.Buffer, name string, value int32) error {
	if err := writeNamedHeader(b, tagInt, name); err != nil {
		return err
	}
	return binary.Write(b, binary.BigEndian, value)
}

func writeLong(b *bytes.Buffer, name string, value int64) error {
	if err := writeNamedHeader(b, tagLong, name); err != nil {
		return err
	}
	return binary.Write(b, binary.BigEndian, value)
}

func writeFloat(b *bytes.Buffer, name string, value float32) error {
	if err := writeNamedHeader(b, tagFloat, name); err != nil {
		return err
	}
	return binary.Write(b, binary.BigEndian, value)
}

func writeString(b *bytes.Buffer, name, value string) error {
	if err := writeNamedHeader(b, tagString, name); err != nil {
		return err
	}
	return writeStringPayload(b, value)
}

func writeByteArray(b *bytes.Buffer, name string, value []byte) error {
	if err := writeNamedHeader(b, tagByteArray, name); err != nil {
		return err
	}
	if err := binary.Write(b, binary.BigEndian, int32(len(value))); err != nil {
		return err
	}
	_, err := b.Write(value)
	return err
}

func writeDoubleList(b *bytes.Buffer, name string, values ...float64) error {
	if err := writeNamedHeader(b, tagList, name); err != nil {
		return err
	}
	if err := b.WriteByte(tagDouble); err != nil {
		return err
	}
	if err := binary.Write(b, binary.BigEndian, int32(len(values))); err != nil {
		return err
	}
	for _, v := range values {
		if err := binary.Write(b, binary.BigEndian, v); err != nil {
			return err
		}
	}
	return nil
}

func writeFloatList(b *bytes.Buffer, name string, values ...float32) error {
	if err := writeNamedHeader(b, tagList, name); err != nil {
		return err
	}
	if err := b.WriteByte(tagFloat); err != nil {
		return err
	}
	if err := binary.Write(b, binary.BigEndian, int32(len(values))); err != nil {
		return err
	}
	for _, v := range values {
		if err := binary.Write(b, binary.BigEndian, v); err != nil {
			return err
		}
	}
	return nil
}

func writeItemPayload(b *bytes.Buffer, stack item.Stack, slot int8, trueSlot *int8) error {
	if err := writeShort(b, "id", int16(stack.ID)); err != nil {
		return err
	}
	if err := writeByte(b, "Count", int8(stack.Count)); err != nil {
		return err
	}
	if err := writeShort(b, "Damage", int16(stack.Damage)); err != nil {
		return err
	}
	if err := writeByte(b, "Slot", slot); err != nil {
		return err
	}
	if trueSlot != nil {
		if err := writeByte(b, "TrueSlot", *trueSlot); err != nil {
			return err
		}
	}
	if len(stack.Tag) > 0 {
		if err := writeByteArray(b, "CCNetTag", []byte(stack.Tag)); err != nil {
			return err
		}
	}
	return b.WriteByte(tagEnd)
}

func writeInventory(b *bytes.Buffer, d Data) error {
	if err := writeNamedHeader(b, tagList, "Inventory"); err != nil {
		return err
	}
	if err := b.WriteByte(tagCompound); err != nil {
		return err
	}
	entries := 9
	for _, stack := range d.Inventory {
		if !stack.Empty() {
			entries++
		}
	}
	for _, stack := range d.Armor {
		if !stack.Empty() {
			entries++
		}
	}
	if err := binary.Write(b, binary.BigEndian, int32(entries)); err != nil {
		return err
	}
	for slot := 0; slot < 9; slot++ {
		mapped := d.Hotbar[slot]
		var stack item.Stack
		if mapped >= 0 && mapped < int32(len(d.Inventory)) {
			stack = d.Inventory[mapped]
		}
		trueSlot := int8(mapped)
		if err := writeItemPayload(b, stack, int8(slot), &trueSlot); err != nil {
			return err
		}
	}
	for slot, stack := range d.Inventory {
		if stack.Empty() {
			continue
		}
		if err := writeItemPayload(b, stack, int8(slot+9), nil); err != nil {
			return err
		}
	}
	for slot, stack := range d.Armor {
		if stack.Empty() {
			continue
		}
		if err := writeItemPayload(b, stack, int8(100+slot), nil); err != nil {
			return err
		}
	}
	return nil
}

func writeEnderChest(b *bytes.Buffer, d Data) error {
	if err := writeNamedHeader(b, tagList, "EnderChestInventory"); err != nil {
		return err
	}
	if err := b.WriteByte(tagCompound); err != nil {
		return err
	}
	count := 0
	for _, stack := range d.EnderChest {
		if !stack.Empty() {
			count++
		}
	}
	if err := binary.Write(b, binary.BigEndian, int32(count)); err != nil {
		return err
	}
	for slot, stack := range d.EnderChest {
		if stack.Empty() {
			continue
		}
		if err := writeItemPayload(b, stack, int8(slot), nil); err != nil {
			return err
		}
	}
	return nil
}

func writeOffhand(b *bytes.Buffer, d Data) error {
	if err := writeNamedHeader(b, tagCompound, "OffHandItem"); err != nil {
		return err
	}
	return writeItemPayload(b, d.Offhand, 0, nil)
}

func writeEffects(b *bytes.Buffer, effects []Effect) error {
	if len(effects) == 0 {
		return nil
	}
	effects = append([]Effect(nil), effects...)
	sort.Slice(effects, func(i, j int) bool { return effects[i].ID < effects[j].ID })
	if err := writeNamedHeader(b, tagList, "ActiveEffects"); err != nil {
		return err
	}
	if err := b.WriteByte(tagCompound); err != nil {
		return err
	}
	if err := binary.Write(b, binary.BigEndian, int32(len(effects))); err != nil {
		return err
	}
	for _, effect := range effects {
		if err := writeByte(b, "Id", int8(effect.ID)); err != nil {
			return err
		}
		if err := writeByte(b, "Amplifier", int8(effect.Amplifier)); err != nil {
			return err
		}
		if err := writeInt(b, "Duration", effect.Duration); err != nil {
			return err
		}
		if err := writeByte(b, "Ambient", boolByte(effect.Ambient)); err != nil {
			return err
		}
		if err := writeByte(b, "ShowParticles", boolByte(effect.ShowParticles)); err != nil {
			return err
		}
		if err := b.WriteByte(tagEnd); err != nil {
			return err
		}
	}
	return nil
}

func writeAchievements(b *bytes.Buffer, achievements map[string]bool) error {
	if err := writeNamedHeader(b, tagCompound, "Achievements"); err != nil {
		return err
	}
	keys := make([]string, 0, len(achievements))
	for key := range achievements {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		if err := writeByte(b, key, boolByte(achievements[key])); err != nil {
			return err
		}
	}
	return b.WriteByte(tagEnd)
}

func writeSkin(b *bytes.Buffer, d Data) error {
	if len(d.SkinData) == 0 {
		return nil
	}
	if err := writeNamedHeader(b, tagCompound, "Skin"); err != nil {
		return err
	}
	if err := writeByteArray(b, "Data", d.SkinData); err != nil {
		return err
	}
	if err := writeString(b, "Name", d.SkinID); err != nil {
		return err
	}
	return b.WriteByte(tagEnd)
}

func boolByte(v bool) int8 {
	if v {
		return 1
	}
	return 0
}

func marshal(d Data) ([]byte, error) {
	b := new(bytes.Buffer)
	if err := writeNamedHeader(b, tagCompound, ""); err != nil {
		return nil, err
	}
	writers := []func() error{
		func() error { return writeLong(b, "firstPlayed", d.FirstPlayed) },
		func() error { return writeLong(b, "lastPlayed", d.LastPlayed) },
		func() error { return writeString(b, "NameTag", d.NameTag) },
		func() error { return writeString(b, "Level", d.Level) },
		func() error { return writeDoubleList(b, "Pos", float64(d.X), float64(d.Y), float64(d.Z)) },
		func() error {
			return writeDoubleList(b, "Motion", float64(d.MotionX), float64(d.MotionY), float64(d.MotionZ))
		},
		func() error { return writeFloatList(b, "Rotation", d.Yaw, d.Pitch) },
		func() error { return writeFloat(b, "FallDistance", d.FallDistance) },
		func() error { return writeShort(b, "Fire", int16(d.Fire)) },
		func() error { return writeShort(b, "Air", int16(d.Air)) },
		func() error { return writeByte(b, "OnGround", boolByte(d.OnGround)) },
		func() error { return writeByte(b, "Invulnerable", boolByte(d.Invulnerable)) },
		func() error { return writeShort(b, "Health", int16(math.Round(float64(d.Health)))) },
		func() error { return writeShort(b, "MaxHealth", int16(math.Round(float64(d.MaxHealth)))) },
		func() error { return writeFloat(b, "AbsorptionAmount", d.Absorption) },
		func() error { return writeInt(b, "playerGameType", d.GameMode) },
		func() error { return writeInt(b, "foodLevel", int32(math.Round(float64(d.Food)))) },
		func() error { return writeFloat(b, "foodSaturationLevel", d.Saturation) },
		func() error { return writeFloat(b, "foodExhaustionLevel", d.Exhaustion) },
		func() error { return writeInt(b, "foodTickTimer", d.FoodTickTimer) },
		func() error { return writeInt(b, "XpLevel", d.XpLevel) },
		func() error { return writeInt(b, "XpTotal", d.XpTotal) },
		func() error { return writeFloat(b, "XpP", d.XpProgress) },
		func() error { return writeInt(b, "XpSeed", d.XpSeed) },
		func() error { return writeInt(b, "SelectedInventorySlot", d.SelectedHotbar) },
		func() error { return writeInventory(b, d) },
		func() error { return writeEnderChest(b, d) },
		func() error { return writeOffhand(b, d) },
		func() error { return writeEffects(b, d.Effects) },
		func() error { return writeAchievements(b, d.Achievements) },
		func() error { return writeSkin(b, d) },
	}
	if d.HasSpawn {
		writers = append(writers,
			func() error { return writeString(b, "SpawnLevel", d.SpawnLevel) },
			func() error { return writeInt(b, "SpawnX", d.SpawnX) },
			func() error { return writeInt(b, "SpawnY", d.SpawnY) },
			func() error { return writeInt(b, "SpawnZ", d.SpawnZ) },
		)
	}
	for _, writer := range writers {
		if err := writer(); err != nil {
			return nil, err
		}
	}
	if err := b.WriteByte(tagEnd); err != nil {
		return nil, err
	}
	return b.Bytes(), nil
}

func readString(r *bytes.Reader) (string, error) {
	var n uint16
	if err := binary.Read(r, binary.BigEndian, &n); err != nil {
		return "", err
	}
	v := make([]byte, int(n))
	if _, err := io.ReadFull(r, v); err != nil {
		return "", err
	}
	return string(v), nil
}

func readPayload(r *bytes.Reader, typ byte) (interface{}, error) {
	switch typ {
	case tagByte:
		v, err := r.ReadByte()
		return int8(v), err
	case tagShort:
		var v int16
		err := binary.Read(r, binary.BigEndian, &v)
		return v, err
	case tagInt:
		var v int32
		err := binary.Read(r, binary.BigEndian, &v)
		return v, err
	case tagLong:
		var v int64
		err := binary.Read(r, binary.BigEndian, &v)
		return v, err
	case tagFloat:
		var v float32
		err := binary.Read(r, binary.BigEndian, &v)
		return v, err
	case tagDouble:
		var v float64
		err := binary.Read(r, binary.BigEndian, &v)
		return v, err
	case tagByteArray:
		var n int32
		if err := binary.Read(r, binary.BigEndian, &n); err != nil || n < 0 || n > 8*1024*1024 {
			if err == nil {
				err = fmt.Errorf("invalid byte array length %d", n)
			}
			return nil, err
		}
		v := make([]byte, int(n))
		_, err := io.ReadFull(r, v)
		return v, err
	case tagString:
		return readString(r)
	case tagList:
		elem, err := r.ReadByte()
		if err != nil {
			return nil, err
		}
		var n int32
		if err := binary.Read(r, binary.BigEndian, &n); err != nil || n < 0 || n > 1_000_000 {
			if err == nil {
				err = fmt.Errorf("invalid list length %d", n)
			}
			return nil, err
		}
		values := make([]interface{}, 0, int(n))
		for i := int32(0); i < n; i++ {
			value, err := readPayload(r, elem)
			if err != nil {
				return nil, err
			}
			values = append(values, value)
		}
		return listValue{Type: elem, Values: values}, nil
	case tagCompound:
		return readCompound(r)
	case tagIntArray:
		var n int32
		if err := binary.Read(r, binary.BigEndian, &n); err != nil || n < 0 || n > 1_000_000 {
			if err == nil {
				err = fmt.Errorf("invalid int array length %d", n)
			}
			return nil, err
		}
		values := make([]int32, n)
		for i := range values {
			if err := binary.Read(r, binary.BigEndian, &values[i]); err != nil {
				return nil, err
			}
		}
		return values, nil
	default:
		return nil, fmt.Errorf("unsupported NBT tag %d", typ)
	}
}

func readCompound(r *bytes.Reader) (map[string]interface{}, error) {
	out := make(map[string]interface{})
	for {
		typ, err := r.ReadByte()
		if err != nil {
			return nil, err
		}
		if typ == tagEnd {
			return out, nil
		}
		name, err := readString(r)
		if err != nil {
			return nil, err
		}
		value, err := readPayload(r, typ)
		if err != nil {
			return nil, err
		}
		out[name] = value
	}
}

func readRoot(data []byte) (map[string]interface{}, error) {
	r := bytes.NewReader(data)
	typ, err := r.ReadByte()
	if err != nil {
		return nil, err
	}
	if typ != tagCompound {
		return nil, fmt.Errorf("root tag %d is not compound", typ)
	}
	if _, err := readString(r); err != nil {
		return nil, err
	}
	root, err := readCompound(r)
	if err != nil {
		return nil, err
	}
	return root, nil
}

func getInt(v interface{}) (int32, bool) {
	switch n := v.(type) {
	case int8:
		return int32(n), true
	case int16:
		return int32(n), true
	case int32:
		return n, true
	case int64:
		return int32(n), true
	}
	return 0, false
}

func getFloat(v interface{}) (float32, bool) {
	switch n := v.(type) {
	case float32:
		return n, true
	case float64:
		return float32(n), true
	case int8:
		return float32(n), true
	case int16:
		return float32(n), true
	case int32:
		return float32(n), true
	}
	return 0, false
}

func parseItem(comp map[string]interface{}) (item.Stack, int32, int32, bool) {
	id, ok := getInt(comp["id"])
	if !ok {
		return item.Stack{}, 0, 0, false
	}
	count, _ := getInt(comp["Count"])
	damage, _ := getInt(comp["Damage"])
	slot, _ := getInt(comp["Slot"])
	trueSlot, hasTrue := getInt(comp["TrueSlot"])
	if id <= 0 || count <= 0 {
		return item.Stack{}, slot, trueSlot, hasTrue
	}
	st := item.Stack{ID: id & 0xffff, Count: count & 0xff, Damage: damage}
	if b, ok := comp["CCNetTag"].([]byte); ok && len(b) <= 8192 {
		st.Tag = string(b)
	}
	return st, slot, trueSlot, hasTrue
}

func unmarshal(data []byte) (Data, error) {
	root, err := readRoot(data)
	if err != nil {
		return Data{}, err
	}
	d := Data{Health: 20, MaxHealth: 20, Food: 20, Saturation: 20, Air: 400, OnGround: true, Achievements: make(map[string]bool)}
	for i := 0; i < 9; i++ {
		d.Hotbar[i] = int32(i)
	}
	if v, ok := root["firstPlayed"].(int64); ok {
		d.FirstPlayed = v
	}
	if v, ok := root["lastPlayed"].(int64); ok {
		d.LastPlayed = v
	}
	if v, ok := root["NameTag"].(string); ok {
		d.NameTag = v
	}
	if v, ok := root["Level"].(string); ok {
		d.Level = v
	}
	if v, ok := root["SpawnLevel"].(string); ok {
		d.SpawnLevel = v
	}
	if x, ok := getInt(root["SpawnX"]); ok {
		d.SpawnX = x
		if y, ok := getInt(root["SpawnY"]); ok {
			d.SpawnY = y
			if z, ok := getInt(root["SpawnZ"]); ok {
				d.SpawnZ = z
				d.HasSpawn = true
			}
		}
	}
	if list, ok := root["Pos"].(listValue); ok && len(list.Values) >= 3 {
		d.X, _ = getFloat(list.Values[0])
		d.Y, _ = getFloat(list.Values[1])
		d.Z, _ = getFloat(list.Values[2])
	}
	if list, ok := root["Motion"].(listValue); ok && len(list.Values) >= 3 {
		d.MotionX, _ = getFloat(list.Values[0])
		d.MotionY, _ = getFloat(list.Values[1])
		d.MotionZ, _ = getFloat(list.Values[2])
	}
	if list, ok := root["Rotation"].(listValue); ok && len(list.Values) >= 2 {
		d.Yaw, _ = getFloat(list.Values[0])
		d.Pitch, _ = getFloat(list.Values[1])
	}
	d.GameMode, _ = getInt(root["playerGameType"])
	d.Health, _ = getFloat(root["Health"])
	d.MaxHealth, _ = getFloat(root["MaxHealth"])
	d.Absorption, _ = getFloat(root["AbsorptionAmount"])
	d.Food, _ = getFloat(root["foodLevel"])
	d.Saturation, _ = getFloat(root["foodSaturationLevel"])
	d.Exhaustion, _ = getFloat(root["foodExhaustionLevel"])
	d.FoodTickTimer, _ = getInt(root["foodTickTimer"])
	d.FallDistance, _ = getFloat(root["FallDistance"])
	d.Fire, _ = getInt(root["Fire"])
	d.Air, _ = getInt(root["Air"])
	if v, ok := getInt(root["OnGround"]); ok {
		d.OnGround = v != 0
	}
	if v, ok := getInt(root["Invulnerable"]); ok {
		d.Invulnerable = v != 0
	}
	d.XpLevel, _ = getInt(root["XpLevel"])
	d.XpTotal, _ = getInt(root["XpTotal"])
	d.XpProgress, _ = getFloat(root["XpP"])
	d.XpSeed, _ = getInt(root["XpSeed"])
	d.SelectedHotbar, _ = getInt(root["SelectedInventorySlot"])
	if d.SelectedHotbar < 0 || d.SelectedHotbar > 8 {
		d.SelectedHotbar = 0
	}
	if list, ok := root["Inventory"].(listValue); ok && list.Type == tagCompound {
		for _, raw := range list.Values {
			comp, ok := raw.(map[string]interface{})
			if !ok {
				continue
			}
			stack, slot, trueSlot, hasTrue := parseItem(comp)
			switch {
			case slot >= 0 && slot < 9:
				if hasTrue && trueSlot >= -1 && trueSlot < 36 {
					d.Hotbar[slot] = trueSlot
				}
			case slot >= 100 && slot < 104:
				d.Armor[slot-100] = stack
			case slot >= 9 && slot < 45:
				d.Inventory[slot-9] = stack
			}
		}
	}
	if comp, ok := root["OffHandItem"].(map[string]interface{}); ok {
		d.Offhand, _, _, _ = parseItem(comp)
	}
	if list, ok := root["EnderChestInventory"].(listValue); ok && list.Type == tagCompound {
		for _, raw := range list.Values {
			comp, ok := raw.(map[string]interface{})
			if !ok {
				continue
			}
			stack, slot, _, _ := parseItem(comp)
			if slot >= 0 && slot < EnderChestSlots {
				d.EnderChest[slot] = stack
			}
		}
	}
	if list, ok := root["ActiveEffects"].(listValue); ok && list.Type == tagCompound {
		for _, raw := range list.Values {
			comp, ok := raw.(map[string]interface{})
			if !ok {
				continue
			}
			id, ok := getInt(comp["Id"])
			if !ok || id <= 0 {
				continue
			}
			amp, _ := getInt(comp["Amplifier"])
			duration, _ := getInt(comp["Duration"])
			ambient, _ := getInt(comp["Ambient"])
			particles, hasParticles := getInt(comp["ShowParticles"])
			d.Effects = append(d.Effects, Effect{ID: id, Amplifier: amp, Duration: duration, Ambient: ambient != 0, ShowParticles: !hasParticles || particles != 0})
		}
	}
	if comp, ok := root["Achievements"].(map[string]interface{}); ok {
		for name, raw := range comp {
			v, ok := getInt(raw)
			if ok {
				d.Achievements[name] = v != 0
			}
		}
	}
	if comp, ok := root["Skin"].(map[string]interface{}); ok {
		if v, ok := comp["Name"].(string); ok {
			d.SkinID = v
		}
		if v, ok := comp["Data"].([]byte); ok {
			d.SkinData = append([]byte(nil), v...)
		}
	}
	return d, nil
}
