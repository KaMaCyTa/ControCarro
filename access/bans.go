//   _____            _             _____
//  / ____|          | |           / ____|
// | |     ___  _ __ | |_ _ __ ___| |     __ _ _ __ _ __ ___
// | |    / _ \| '_ \| __| '__/ _ \ |    / _` | '__| '__/ _ \
// | |___| (_) | | | | |_| | | (_) | |___| (_| | |  | | | (_) |
//  \_____\___/|_| |_|\__|_|  \___/ \_____\__,_|_|  |_|  \___/
// author: vk.com/kamacyta

package access

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

const bannedIPsFile = "banned-ips.txt"

type BanEntry struct {
	Target    string
	Reason    string
	ExpiresAt int64
}

func (e BanEntry) Expired(now time.Time) bool {
	return e.ExpiresAt > 0 && now.Unix() >= e.ExpiresAt
}

func (e BanEntry) Remaining(now time.Time) time.Duration {
	if e.ExpiresAt <= 0 {
		return 0
	}
	rem := time.Until(time.Unix(e.ExpiresAt, 0))
	if rem < 0 {
		return 0
	}
	return rem.Truncate(time.Second)
}

type BanStore struct {
	mu      sync.Mutex
	path    string
	entries map[string]BanEntry
}

func NewBanStore(path string) *BanStore {
	s := &BanStore{
		path:    path,
		entries: make(map[string]BanEntry),
	}
	s.load()
	return s
}

func (s *BanStore) load() {
	f, err := os.Open(s.path)
	if err != nil {
		return
	}
	defer f.Close()

	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now()
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		parts := strings.SplitN(line, "|", 3)
		target := strings.TrimSpace(parts[0])
		if target == "" {
			continue
		}
		var expires int64
		var reason string
		if len(parts) >= 2 {
			expires, _ = strconv.ParseInt(strings.TrimSpace(parts[1]), 10, 64)
		}
		if len(parts) >= 3 {
			reason = strings.TrimSpace(parts[2])
		}
		entry := BanEntry{Target: target, ExpiresAt: expires, Reason: reason}
		if entry.Expired(now) {
			continue
		}
		s.entries[strings.ToLower(target)] = entry
	}
}

func (s *BanStore) saveLocked() {
	keys := make([]string, 0, len(s.entries))
	for k := range s.entries {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	var b strings.Builder
	for _, k := range keys {
		e := s.entries[k]
		cleanReason := strings.ReplaceAll(strings.ReplaceAll(e.Reason, "\n", " "), "\r", " ")
		if e.ExpiresAt == 0 && cleanReason == "" {
			b.WriteString(e.Target)
		} else {
			b.WriteString(fmt.Sprintf("%s|%d|%s", e.Target, e.ExpiresAt, cleanReason))
		}
		b.WriteByte('\n')
	}
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, []byte(b.String()), 0644); err != nil {
		return
	}
	_ = os.Rename(tmp, s.path)
}

func (s *BanStore) Check(target string) (BanEntry, bool) {
	key := strings.ToLower(strings.TrimSpace(target))
	if key == "" {
		return BanEntry{}, false
	}
	s.mu.Lock()
	e, ok := s.entries[key]
	if ok && e.Expired(time.Now()) {
		delete(s.entries, key)
		s.saveLocked()
		s.mu.Unlock()
		return BanEntry{}, false
	}
	s.mu.Unlock()
	return e, ok
}

func (s *BanStore) Has(target string) bool {
	_, ok := s.Check(target)
	return ok
}

func (s *BanStore) Add(target string) {
	s.AddEntry(target, "", 0)
}

func (s *BanStore) AddEntry(target, reason string, duration time.Duration) BanEntry {
	clean := strings.TrimSpace(target)
	var exp int64
	if duration > 0 {
		exp = time.Now().Add(duration).Unix()
	}
	entry := BanEntry{
		Target:    clean,
		Reason:    strings.TrimSpace(reason),
		ExpiresAt: exp,
	}
	s.mu.Lock()
	s.entries[strings.ToLower(clean)] = entry
	s.saveLocked()
	s.mu.Unlock()
	return entry
}

func (s *BanStore) Remove(target string) bool {
	key := strings.ToLower(strings.TrimSpace(target))
	s.mu.Lock()
	_, existed := s.entries[key]
	delete(s.entries, key)
	if existed {
		s.saveLocked()
	}
	s.mu.Unlock()
	return existed
}

func (s *BanStore) All() []string {
	entries := s.Entries()
	out := make([]string, 0, len(entries))
	for _, e := range entries {
		out = append(out, e.Target)
	}
	return out
}

func (s *BanStore) Entries() []BanEntry {
	now := time.Now()
	s.mu.Lock()
	dirty := false
	out := make([]BanEntry, 0, len(s.entries))
	for k, e := range s.entries {
		if e.Expired(now) {
			delete(s.entries, k)
			dirty = true
			continue
		}
		out = append(out, e)
	}
	if dirty {
		s.saveLocked()
	}
	s.mu.Unlock()
	sort.Slice(out, func(i, j int) bool { return strings.ToLower(out[i].Target) < strings.ToLower(out[j].Target) })
	return out
}

func ParseBanDuration(raw string) (time.Duration, error) {
	s := strings.ToLower(strings.TrimSpace(raw))
	if s == "" {
		return 0, fmt.Errorf("empty duration")
	}
	var total time.Duration
	numStart := 0
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c >= '0' && c <= '9' {
			continue
		}
		if i == numStart {
			return 0, fmt.Errorf("invalid duration %q", raw)
		}
		n, err := strconv.ParseInt(s[numStart:i], 10, 64)
		if err != nil || n <= 0 {
			return 0, fmt.Errorf("invalid duration %q", raw)
		}
		switch c {
		case 's':
			total += time.Duration(n) * time.Second
		case 'm':
			total += time.Duration(n) * time.Minute
		case 'h':
			total += time.Duration(n) * time.Hour
		case 'd':
			total += time.Duration(n) * 24 * time.Hour
		case 'w':
			total += time.Duration(n) * 7 * 24 * time.Hour
		default:
			return 0, fmt.Errorf("unknown unit %q in %q", string(c), raw)
		}
		numStart = i + 1
	}
	if numStart != len(s) || total <= 0 {
		return 0, fmt.Errorf("invalid duration %q", raw)
	}
	return total, nil
}
