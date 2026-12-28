//   _____            _             _____
//  / ____|          | |           / ____|
// | |     ___  _ __ | |_ _ __ ___| |     __ _ _ __ _ __ ___
// | |    / _ \| '_ \| __| '__/ _ \ |    / _` | '__| '__/ _ \
// | |___| (_) | | | | |_| | | (_) | |___| (_| | |  | | | (_) |
//  \_____\___/|_| |_|\__|_|  \___/ \_____\__,_|_|  |_|  \___/
// author: vk.com/kamacyta

package access

import (
	"encoding/json"
	"os"
	"sort"
	"strings"
	"sync"
)

type PermissionStore struct {
	mu      sync.RWMutex
	path    string
	loadFn  func() ([]byte, bool, error)
	saveFn  func([]byte) error
	players map[string]map[string]bool
}

type permissionDisk struct {
	Players map[string]permissionEntry `json:"players"`
}

type permissionEntry struct {
	Allow []string `json:"allow,omitempty"`
	Deny  []string `json:"deny,omitempty"`
}

func NewPermissionStore(path string) *PermissionStore {
	s := &PermissionStore{path: path, players: make(map[string]map[string]bool)}
	s.load()
	return s
}

func normalizePermissionName(v string) string { return strings.ToLower(strings.TrimSpace(v)) }
func normalizePermissionNode(v string) string { return strings.ToLower(strings.TrimSpace(v)) }

func validPermissionNode(v string) bool {
	if v == "" {
		return false
	}
	for _, r := range v {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '.' || r == '_' || r == '-' || r == '*' {
			continue
		}
		return false
	}
	return true
}

func (s *PermissionStore) SetBackend(loadFn func() ([]byte, bool, error), saveFn func([]byte) error) {
	s.mu.Lock()
	s.loadFn = loadFn
	s.saveFn = saveFn
	s.mu.Unlock()
	s.load()
}

func (s *PermissionStore) load() {
	s.mu.RLock()
	loadFn := s.loadFn
	path := s.path
	s.mu.RUnlock()

	var data []byte
	var err error
	if loadFn != nil {
		var ok bool
		data, ok, err = loadFn()
		if err != nil || !ok {
			return
		}
	} else if path != "" {
		data, err = os.ReadFile(path)
		if err != nil {
			return
		}
	} else {
		return
	}
	var disk permissionDisk
	if json.Unmarshal(data, &disk) != nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.players = make(map[string]map[string]bool, len(disk.Players))
	for name, entry := range disk.Players {
		key := normalizePermissionName(name)
		if key == "" {
			continue
		}
		nodes := make(map[string]bool)
		for _, node := range entry.Allow {
			node = normalizePermissionNode(node)
			if validPermissionNode(node) {
				nodes[node] = true
			}
		}
		for _, node := range entry.Deny {
			node = normalizePermissionNode(node)
			if validPermissionNode(node) {
				nodes[node] = false
			}
		}
		if len(nodes) != 0 {
			s.players[key] = nodes
		}
	}
}

func (s *PermissionStore) save() error {
	s.mu.RLock()
	saveFn := s.saveFn
	path := s.path
	if saveFn == nil && path == "" {
		s.mu.RUnlock()
		return nil
	}
	disk := permissionDisk{Players: make(map[string]permissionEntry, len(s.players))}
	for player, nodes := range s.players {
		entry := permissionEntry{}
		for node, allow := range nodes {
			if allow {
				entry.Allow = append(entry.Allow, node)
			} else {
				entry.Deny = append(entry.Deny, node)
			}
		}
		sort.Strings(entry.Allow)
		sort.Strings(entry.Deny)
		disk.Players[player] = entry
	}
	s.mu.RUnlock()

	data, err := json.MarshalIndent(disk, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	if saveFn != nil {
		return saveFn(data)
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

func (s *PermissionStore) Set(player, node string, allow bool) bool {
	player = normalizePermissionName(player)
	node = normalizePermissionNode(node)
	if player == "" || !validPermissionNode(node) {
		return false
	}
	s.mu.Lock()
	nodes := s.players[player]
	if nodes == nil {
		nodes = make(map[string]bool)
		s.players[player] = nodes
	}
	nodes[node] = allow
	s.mu.Unlock()
	_ = s.save()
	return true
}

func (s *PermissionStore) Unset(player, node string) bool {
	player = normalizePermissionName(player)
	node = normalizePermissionNode(node)
	s.mu.Lock()
	nodes := s.players[player]
	if nodes == nil {
		s.mu.Unlock()
		return false
	}
	_, existed := nodes[node]
	delete(nodes, node)
	if len(nodes) == 0 {
		delete(s.players, player)
	}
	s.mu.Unlock()
	if existed {
		_ = s.save()
	}
	return existed
}

func (s *PermissionStore) Clear(player string) bool {
	player = normalizePermissionName(player)
	s.mu.Lock()
	_, existed := s.players[player]
	delete(s.players, player)
	s.mu.Unlock()
	if existed {
		_ = s.save()
	}
	return existed
}

func (s *PermissionStore) Explicit(player, node string) (bool, bool) {
	player = normalizePermissionName(player)
	node = normalizePermissionNode(node)
	s.mu.RLock()
	nodes := s.players[player]
	if nodes == nil {
		s.mu.RUnlock()
		return false, false
	}

	if value, ok := nodes[node]; ok {
		s.mu.RUnlock()
		return value, true
	}

	parts := strings.Split(node, ".")
	for i := len(parts) - 1; i >= 1; i-- {
		candidate := strings.Join(parts[:i], ".") + ".*"
		if value, ok := nodes[candidate]; ok {
			s.mu.RUnlock()
			return value, true
		}
	}
	if value, ok := nodes["*"]; ok {
		s.mu.RUnlock()
		return value, true
	}
	s.mu.RUnlock()
	return false, false
}

func (s *PermissionStore) List(player string) map[string]bool {
	player = normalizePermissionName(player)
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make(map[string]bool)
	for node, value := range s.players[player] {
		out[node] = value
	}
	return out
}

var Permissions = NewPermissionStore("")
