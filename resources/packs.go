//   _____            _             _____
//  / ____|          | |           / ____|
// | |     ___  _ __ | |_ _ __ ___| |     __ _ _ __ _ __ ___
// | |    / _ \| '_ \| __| '__/ _ \ |    / _` | '__| '__/ _ \
// | |___| (_) | | | | |_| | | (_) | |___| (_| | |  | | | (_) |
//  \_____\___/|_| |_|\__|_|  \___/ \_____\__,_|_|  |_|  \___/
// author: vk.com/kamacyta

package resources

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"

	"ControCarro/logger"
)

const DefaultPackChunkSize uint32 = 1048576

type Pack struct {
	UUID      string
	Version   string
	Name      string
	Size      uint64
	SHA256    [32]byte
	Data      []byte
	ChunkSize uint32
}

func (p *Pack) ChunkCount() uint32 {
	if p == nil || len(p.Data) == 0 {
		return 0
	}
	cs := p.ChunkSize
	if cs == 0 {
		cs = DefaultPackChunkSize
	}
	return uint32((uint64(len(p.Data)) + uint64(cs) - 1) / uint64(cs))
}

func (p *Pack) Chunk(index uint32) (data []byte, offset uint64, ok bool) {
	if p == nil || len(p.Data) == 0 {
		return nil, 0, false
	}
	cs := p.ChunkSize
	if cs == 0 {
		cs = DefaultPackChunkSize
	}
	start := uint64(index) * uint64(cs)
	if start >= uint64(len(p.Data)) {
		return nil, 0, false
	}
	end := start + uint64(cs)
	if end > uint64(len(p.Data)) {
		end = uint64(len(p.Data))
	}
	return p.Data[start:end], start, true
}

type Manager struct {
	mu     sync.RWMutex
	packs  []*Pack
	byUUID map[string]*Pack
}

func NewManager() *Manager {
	return &Manager{byUUID: make(map[string]*Pack)}
}

func (m *Manager) LoadDir(dir string) error {
	if strings.TrimSpace(dir) == "" {
		dir = "resource_packs"
	}
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}

	var loaded []*Pack
	byUUID := make(map[string]*Pack)

	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		ext := strings.ToLower(filepath.Ext(e.Name()))
		if ext != ".zip" && ext != ".mcpack" {
			continue
		}
		full := filepath.Join(dir, e.Name())
		pack, err := LoadPackFile(full)
		if err != nil {
			logger.Warn("Skipping resource pack %s: %v", e.Name(), err)
			continue
		}
		key := strings.ToLower(pack.UUID)
		if _, dup := byUUID[key]; dup {
			logger.Warn("Duplicate resource pack UUID %s (%s), skipping", pack.UUID, e.Name())
			continue
		}
		byUUID[key] = pack
		loaded = append(loaded, pack)
		logger.Info("Loaded resource pack: %s v%s (%s, %d bytes)", pack.Name, pack.Version, pack.UUID, pack.Size)
	}

	sort.Slice(loaded, func(i, j int) bool { return loaded[i].Name < loaded[j].Name })
	m.mu.Lock()
	m.packs = loaded
	m.byUUID = byUUID
	m.mu.Unlock()
	return nil
}

func (m *Manager) Add(p *Pack) {
	if m == nil || p == nil || p.UUID == "" {
		return
	}
	if p.ChunkSize == 0 {
		p.ChunkSize = DefaultPackChunkSize
	}
	m.mu.Lock()
	m.byUUID[strings.ToLower(p.UUID)] = p
	m.packs = append(m.packs, p)
	m.mu.Unlock()
}

func (m *Manager) All() []*Pack {
	if m == nil {
		return nil
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	return append([]*Pack(nil), m.packs...)
}

func (m *Manager) Lookup(id string) (*Pack, bool) {
	if m == nil {
		return nil, false
	}
	key := strings.ToLower(strings.TrimSpace(id))
	if idx := strings.IndexByte(key, '_'); idx > 0 {
		key = key[:idx]
	}
	m.mu.RLock()
	p, ok := m.byUUID[key]
	m.mu.RUnlock()
	return p, ok
}

type manifestJSON struct {
	Header struct {
		Name    string `json:"name"`
		UUID    string `json:"uuid"`
		Version []int  `json:"version"`

		PackID string `json:"pack_id"`
	} `json:"header"`
}

func LoadPackFile(path string) (*Pack, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	if len(raw) == 0 {
		return nil, fmt.Errorf("empty archive")
	}
	zr, err := zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
	if err != nil {
		return nil, fmt.Errorf("invalid zip: %w", err)
	}

	var mf *zip.File
	for _, f := range zr.File {
		base := strings.ToLower(filepath.Base(f.Name))
		if base == "manifest.json" || base == "pack_manifest.json" {
			mf = f
			break
		}
	}
	if mf == nil {
		return nil, fmt.Errorf("manifest.json not found in pack")
	}
	rc, err := mf.Open()
	if err != nil {
		return nil, err
	}
	defer rc.Close()

	mfBytes, err := io.ReadAll(io.LimitReader(rc, 256*1024))
	if err != nil {
		return nil, err
	}

	mfBytes = bytes.TrimPrefix(mfBytes, []byte{0xef, 0xbb, 0xbf})

	var parsed manifestJSON
	if err := json.Unmarshal(mfBytes, &parsed); err != nil {
		return nil, fmt.Errorf("invalid manifest.json: %w", err)
	}
	uuid := strings.TrimSpace(parsed.Header.UUID)
	if uuid == "" {
		uuid = strings.TrimSpace(parsed.Header.PackID)
	}
	if uuid == "" {
		return nil, fmt.Errorf("manifest.json missing header.uuid")
	}
	ver := "1.0.0"
	if len(parsed.Header.Version) >= 3 {
		ver = fmt.Sprintf("%d.%d.%d", parsed.Header.Version[0], parsed.Header.Version[1], parsed.Header.Version[2])
	}
	name := strings.TrimSpace(parsed.Header.Name)
	if name == "" {
		name = strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	}
	return &Pack{
		UUID:      uuid,
		Version:   ver,
		Name:      name,
		Size:      uint64(len(raw)),
		SHA256:    sha256.Sum256(raw),
		Data:      raw,
		ChunkSize: DefaultPackChunkSize,
	}, nil
}
