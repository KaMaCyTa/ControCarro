//   _____            _             _____
//  / ____|          | |           / ____|
// | |     ___  _ __ | |_ _ __ ___| |     __ _ _ __ _ __ ___
// | |    / _ \| '_ \| __| '__/ _ \ |    / _` | '__| '__/ _ \
// | |___| (_) | | | | |_| | | (_) | |___| (_| | |  | | | (_) |
//  \_____\___/|_| |_|\__|_|  \___/ \_____\__,_|_|  |_|  \___/
// author: vk.com/kamacyta

package api

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"

	"ControCarro/lang"
	"ControCarro/logger"
)

type PluginInfo struct {
	Name        string
	Version     string
	Author      string
	Description string
	Folder      string
}

type PluginStatus struct {
	PluginInfo
	Enabled bool
}

type PluginLogger struct {
	prefix string
}

func (l PluginLogger) Info(format string, args ...interface{}) {
	logger.Info("[%s] "+format, append([]interface{}{l.prefix}, args...)...)
}
func (l PluginLogger) Warn(format string, args ...interface{}) {
	logger.Warn("[%s] "+format, append([]interface{}{l.prefix}, args...)...)
}
func (l PluginLogger) Error(format string, args ...interface{}) {
	logger.Error("[%s] "+format, append([]interface{}{l.prefix}, args...)...)
}

type PluginContext struct {
	Server    Server
	Events    *EventBus
	Commands  *CommandRegistry
	Scheduler *Scheduler
	Logger    PluginLogger
	DataDir   string

	mu       sync.Mutex
	cleanups []func()
}

func (c *PluginContext) Track(fn func()) {
	if fn == nil {
		return
	}
	c.mu.Lock()
	c.cleanups = append(c.cleanups, fn)
	c.mu.Unlock()
}

func (c *PluginContext) runCleanups() {
	c.mu.Lock()
	fns := append([]func(){}, c.cleanups...)
	c.cleanups = nil
	c.mu.Unlock()
	for i := len(fns) - 1; i >= 0; i-- {
		fns[i]()
	}
}

type Plugin interface {
	Info() PluginInfo
	OnEnable(ctx *PluginContext) error
	OnDisable()
}

type pluginEntry struct {
	plugin  Plugin
	info    PluginInfo
	ctx     *PluginContext
	enabled bool
}

type PluginManager struct {
	mu      sync.RWMutex
	entries map[string]*pluginEntry
	order   []string
	dataDir string
}

func NewPluginManager() *PluginManager {
	return &PluginManager{
		entries: make(map[string]*pluginEntry),
		dataDir: "plugin_data",
	}
}

func (m *PluginManager) SetDataRoot(dir string) {
	m.mu.Lock()
	if strings.TrimSpace(dir) != "" {
		m.dataDir = dir
	}
	m.mu.Unlock()
}

func (m *PluginManager) Register(p Plugin) error {
	if p == nil {
		return fmt.Errorf("plugin is nil")
	}
	info := p.Info()
	info.Name = strings.TrimSpace(info.Name)
	if info.Name == "" {
		return fmt.Errorf("plugin name must not be empty")
	}
	if info.Version == "" {
		info.Version = "1.0.0"
	}
	key := strings.ToLower(info.Name)
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, exists := m.entries[key]; exists {
		return fmt.Errorf("plugin %q already registered", info.Name)
	}
	m.entries[key] = &pluginEntry{plugin: p, info: info}
	m.order = append(m.order, key)
	return nil
}

func (m *PluginManager) EnableAll(rt *Runtime) []error {
	if rt == nil {
		return nil
	}
	m.mu.Lock()
	keys := append([]string(nil), m.order...)
	rootDir := m.dataDir
	m.mu.Unlock()

	var errs []error
	for _, key := range keys {
		m.mu.Lock()
		entry := m.entries[key]
		if entry == nil || entry.enabled {
			m.mu.Unlock()
			continue
		}
		folderName := strings.TrimSpace(entry.info.Folder)
		if folderName == "" {
			folderName = entry.info.Name
		}
		dataDir := filepath.Join(rootDir, folderName)
		ctx := &PluginContext{
			Server:    rt.Server,
			Events:    rt.Events,
			Commands:  rt.Commands,
			Scheduler: rt.Scheduler,
			Logger:    PluginLogger{prefix: entry.info.Name},
			DataDir:   dataDir,
		}
		entry.ctx = ctx
		m.mu.Unlock()

		_ = os.MkdirAll(dataDir, 0755)
		var enableErr error
		func() {
			defer func() {
				if r := recover(); r != nil {
					enableErr = fmt.Errorf("panic in plugin %q OnEnable: %v", entry.info.Name, r)
				}
			}()
			enableErr = entry.plugin.OnEnable(ctx)
		}()
		if enableErr != nil {
			ctx.runCleanups()
			logger.Error("%s", lang.T("server.plugin_failed", entry.info.Name, enableErr))
			errs = append(errs, enableErr)
			continue
		}
		m.mu.Lock()
		entry.enabled = true
		m.mu.Unlock()
		logger.Info("%s", lang.T("server.plugin_enabled", entry.info.Name, entry.info.Version))
	}
	return errs
}

func (m *PluginManager) EnabledCount() int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	n := 0
	for _, e := range m.entries {
		if e != nil && e.enabled {
			n++
		}
	}
	return n
}

func (m *PluginManager) DisableAll() {
	m.mu.Lock()
	keys := append([]string(nil), m.order...)
	m.mu.Unlock()

	for i := len(keys) - 1; i >= 0; i-- {
		key := keys[i]
		m.mu.Lock()
		entry := m.entries[key]
		if entry == nil || !entry.enabled {
			m.mu.Unlock()
			continue
		}
		entry.enabled = false
		ctx := entry.ctx
		m.mu.Unlock()

		func() {
			defer func() {
				if r := recover(); r != nil {
					logger.Warn("Recovered from panic in plugin %q OnDisable: %v", entry.info.Name, r)
				}
			}()
			entry.plugin.OnDisable()
		}()
		if ctx != nil {
			ctx.runCleanups()
		}
		logger.Info("%s", lang.T("server.plugin_disabled", entry.info.Name))
	}
}

func (m *PluginManager) Get(name string) (Plugin, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if e, ok := m.entries[strings.ToLower(strings.TrimSpace(name))]; ok {
		return e.plugin, true
	}
	return nil, false
}

func (m *PluginManager) List() []PluginStatus {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]PluginStatus, 0, len(m.entries))
	for _, e := range m.entries {
		out = append(out, PluginStatus{PluginInfo: e.info, Enabled: e.enabled})
	}
	sort.Slice(out, func(i, j int) bool { return strings.ToLower(out[i].Name) < strings.ToLower(out[j].Name) })
	return out
}

var (
	globalPluginsMu sync.Mutex
	globalPlugins   []Plugin
)

func RegisterPlugin(p Plugin) {
	if p == nil {
		return
	}
	globalPluginsMu.Lock()
	globalPlugins = append(globalPlugins, p)
	globalPluginsMu.Unlock()
}

func RegisteredPlugins() []Plugin {
	globalPluginsMu.Lock()
	defer globalPluginsMu.Unlock()
	return append([]Plugin(nil), globalPlugins...)
}
