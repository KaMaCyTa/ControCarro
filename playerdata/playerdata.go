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
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"ControCarro/item"
)

const Dir = "players"
const EnderChestSlots = 27

type Effect struct {
	ID            int32
	Amplifier     int32
	Duration      int32
	Ambient       bool
	ShowParticles bool
}

type Data struct {
	FirstPlayed int64
	LastPlayed  int64
	NameTag     string
	Level       string

	X, Y, Z    float32
	MotionX    float32
	MotionY    float32
	MotionZ    float32
	Yaw, Pitch float32
	GameMode   int32
	Health     float32
	MaxHealth  float32
	Absorption float32

	Food          float32
	Saturation    float32
	Exhaustion    float32
	FoodTickTimer int32

	FallDistance float32
	Fire         int32
	Air          int32
	OnGround     bool
	Invulnerable bool

	SpawnLevel             string
	SpawnX, SpawnY, SpawnZ int32
	HasSpawn               bool

	Inventory      [36]item.Stack
	Armor          [4]item.Stack
	Hotbar         [9]int32
	SelectedHotbar int32
	Offhand        item.Stack
	EnderChest     [EnderChestSlots]item.Stack

	XpLevel    int32
	XpTotal    int32
	XpProgress float32
	XpSeed     int32

	Effects      []Effect
	Achievements map[string]bool
	SkinID       string
	SkinData     []byte
}

func path(identity string) string {
	return filepath.Join(Dir, storageKey(identity)+".dat")
}

func storageKey(identity string) string {
	safe := strings.ToLower(strings.TrimSpace(identity))
	if safe == "" {
		return "unknown"
	}
	if safePlayerFileName(safe) {
		return safe
	}
	sum := sha256.Sum256([]byte(safe))
	return "~ccid-" + hex.EncodeToString(sum[:16])
}

func safePlayerFileName(v string) bool {
	if v == "" || v == "." || v == ".." || strings.ContainsAny(v, `/\`) {
		return false
	}
	if strings.HasSuffix(v, ".") || strings.HasSuffix(v, " ") {
		return false
	}
	for _, r := range v {
		if r < 0x20 || r == 0x7f || strings.ContainsRune(`<>:"|?*`, r) {
			return false
		}
	}
	base := v
	if i := strings.IndexByte(base, '.'); i >= 0 {
		base = base[:i]
	}
	switch base {
	case "con", "prn", "aux", "nul", "com1", "com2", "com3", "com4", "com5", "com6", "com7", "com8", "com9", "lpt1", "lpt2", "lpt3", "lpt4", "lpt5", "lpt6", "lpt7", "lpt8", "lpt9":
		return false
	}
	return true
}

func Save(identity string, d Data) error {
	now := time.Now().UnixMilli()
	if d.FirstPlayed == 0 {
		d.FirstPlayed = now
	}
	d.LastPlayed = now
	if d.MaxHealth <= 0 {
		d.MaxHealth = 20
	}
	payload, err := marshal(d)
	if err != nil {
		return err
	}
	var compressed bytes.Buffer
	zw, err := gzip.NewWriterLevel(&compressed, 7)
	if err != nil {
		return err
	}
	if _, err := zw.Write(payload); err != nil {
		_ = zw.Close()
		return err
	}
	if err := zw.Close(); err != nil {
		return err
	}
	p := path(identity)
	if err := os.MkdirAll(filepath.Dir(p), 0755); err != nil {
		return err
	}
	tmp := p + ".tmp"
	if err := os.WriteFile(tmp, compressed.Bytes(), 0644); err != nil {
		return err
	}
	for attempt := 0; attempt < 12; attempt++ {
		err = os.Rename(tmp, p)
		if err == nil {
			return nil
		}
		if attempt < 11 {
			time.Sleep(time.Duration(attempt+1) * 15 * time.Millisecond)
		}
	}
	_ = os.Remove(tmp)
	return err
}

func Load(identity string) (Data, bool) {
	var d Data
	raw, err := os.ReadFile(path(identity))
	if err != nil {
		return d, false
	}
	zr, err := gzip.NewReader(bytes.NewReader(raw))
	if err != nil {
		return d, false
	}
	payload, err := io.ReadAll(io.LimitReader(zr, 8*1024*1024))
	closeErr := zr.Close()
	if err != nil || closeErr != nil {
		return d, false
	}
	d, err = unmarshal(payload)
	if err != nil {
		return Data{}, false
	}
	return d, true
}

func CountItems(inv [36]item.Stack) int {
	n := 0
	for _, it := range inv {
		if it.ID > 0 && it.Count > 0 {
			n++
		}
	}
	return n
}
