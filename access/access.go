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
	"os"
	"strings"
	"sync"
)

const (
	whitelistFile = "whitelist.txt"
	bannedFile    = "banned.txt"
	opsFile       = "ops.txt"
)

type List struct {
	mu    sync.Mutex
	path  string
	names map[string]bool
}

func newList(path string) *List {
	s := &List{
		path:  path,
		names: make(map[string]bool),
	}

	s.load()

	return s
}

func (s *List) load() {
	f, err := os.Open(s.path)
	if err != nil {
		return
	}

	defer f.Close()

	s.mu.Lock()
	defer s.mu.Unlock()

	scanner := bufio.NewScanner(f)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())

		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		s.names[strings.ToLower(line)] = true
	}
}

func (s *List) save() {
	s.mu.Lock()
	defer s.mu.Unlock()

	var b strings.Builder

	for name := range s.names {
		b.WriteString(name)
		b.WriteByte('\n')
	}

	tmp := s.path + ".tmp"

	if err := os.WriteFile(tmp, []byte(b.String()), 0644); err != nil {
		return
	}

	_ = os.Rename(tmp, s.path)
}

func (s *List) Has(name string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.names[strings.ToLower(name)]
}

func (s *List) Add(name string) {
	s.mu.Lock()
	s.names[strings.ToLower(name)] = true
	s.mu.Unlock()

	s.save()
}

func (s *List) Remove(name string) bool {
	s.mu.Lock()

	key := strings.ToLower(name)
	existed := s.names[key]

	delete(s.names, key)

	s.mu.Unlock()

	if existed {
		s.save()
	}

	return existed
}

func (s *List) All() []string {
	s.mu.Lock()
	defer s.mu.Unlock()

	out := make([]string, 0, len(s.names))

	for name := range s.names {
		out = append(out, name)
	}

	return out
}

var (
	Whitelist = newList(whitelistFile)
	Banned    = NewBanStore(bannedFile)
	BannedIPs = NewBanStore(bannedIPsFile)
	Ops       = newList(opsFile)
)

func EnsureFiles() {
	for _, path := range []string{opsFile, whitelistFile, bannedFile, bannedIPsFile} {
		f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0644)
		if err == nil {
			_ = f.Close()
		}
	}
}
