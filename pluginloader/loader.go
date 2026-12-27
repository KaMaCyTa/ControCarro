//   _____            _             _____
//  / ____|          | |           / ____|
// | |     ___  _ __ | |_ _ __ ___| |     __ _ _ __ _ __ ___
// | |    / _ \| '_ \| __| '__/ _ \ |    / _` | '__| '__/ _ \
// | |___| (_) | | | | |_| | | (_) | |___| (_| | |  | | | (_) |
//  \_____\___/|_| |_|\__|_|  \___/ \_____\__,_|_|  |_|  \___/
// author: vk.com/kamacyta

package pluginloader

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	ccapi "ControCarro/api"
	"ControCarro/lang"
	"ControCarro/logger"
	"ControCarro/script"
)

const (
	DefaultPluginsDir    = "plugins"
	DefaultPluginDataDir = "plugin_data"
)

func EnsureDirs(pluginsDir, dataDir string) {
	if strings.TrimSpace(pluginsDir) == "" {
		pluginsDir = DefaultPluginsDir
	}
	if strings.TrimSpace(dataDir) == "" {
		dataDir = DefaultPluginDataDir
	}
	_ = os.MkdirAll(pluginsDir, 0755)
	_ = os.MkdirAll(dataDir, 0755)
}

func DiscoverAndRegister(rt *ccapi.Runtime, pluginsDir, dataDir string) []error {
	if rt == nil || rt.Plugins == nil {
		return nil
	}
	if strings.TrimSpace(pluginsDir) == "" {
		pluginsDir = DefaultPluginsDir
	}
	if strings.TrimSpace(dataDir) == "" {
		dataDir = DefaultPluginDataDir
	}
	EnsureDirs(pluginsDir, dataDir)
	rt.Plugins.SetDataRoot(dataDir)

	entries, err := os.ReadDir(pluginsDir)
	if err != nil {
		return []error{err}
	}
	sort.Slice(entries, func(i, j int) bool { return strings.ToLower(entries[i].Name()) < strings.ToLower(entries[j].Name()) })

	var errs []error
	for _, entry := range entries {
		name := entry.Name()
		if strings.HasPrefix(name, ".") || strings.HasPrefix(name, "_") {
			continue
		}
		full := filepath.Join(pluginsDir, name)
		if entry.IsDir() {
			p, perr := loadFolderPlugin(full, name)
			if perr != nil {
				logger.Error("%s", lang.T("server.plugin_failed", name, perr))
				errs = append(errs, perr)
				continue
			}
			if p == nil {
				continue
			}
			if rerr := rt.Plugins.Register(p); rerr != nil {
				logger.Error("%s", lang.T("server.plugin_failed", p.info.Name, rerr))
				errs = append(errs, rerr)
			}
		} else if strings.HasSuffix(strings.ToLower(name), ".lua") {
			p, perr := loadSingleFilePlugin(full, name)
			if perr != nil {
				logger.Error("%s", lang.T("server.plugin_failed", name, perr))
				errs = append(errs, perr)
				continue
			}
			if rerr := rt.Plugins.Register(p); rerr != nil {
				logger.Error("%s", lang.T("server.plugin_failed", p.info.Name, rerr))
				errs = append(errs, rerr)
			}
		}
	}
	return errs
}

type luaPlugin struct {
	info       ccapi.PluginInfo
	pluginDir  string
	entryFile  string
	source     string
	defaultCfg string
	vm         *script.VM
	ctx        *ccapi.PluginContext
	pluginObj  script.Value
}

func loadFolderPlugin(dir, folderName string) (*luaPlugin, error) {
	info := ccapi.PluginInfo{
		Name:    folderName,
		Version: "1.0.0",
		Folder:  folderName,
	}
	mainRel := "main.lua"

	ymlPath := filepath.Join(dir, "plugin.yml")
	if rawYml, err := os.ReadFile(ymlPath); err == nil {
		m := ParseSimpleYAML(string(rawYml))
		if v, ok := m["name"].(string); ok && strings.TrimSpace(v) != "" {
			info.Name = strings.TrimSpace(v)
		}
		if rawVer, ok := m["version"]; ok && rawVer != nil {
			if v := strings.TrimSpace(fmt.Sprint(rawVer)); v != "" {
				info.Version = v
			}
		}
		if v, ok := m["author"].(string); ok {
			info.Author = strings.TrimSpace(v)
		}
		if v, ok := m["description"].(string); ok {
			info.Description = strings.TrimSpace(v)
		}
		if v, ok := m["main"].(string); ok && strings.TrimSpace(v) != "" {
			mainRel = strings.TrimSpace(v)
		}
	}

	entryPath, err := safeJoinUnder(dir, mainRel)
	if err != nil {
		return nil, fmt.Errorf("invalid main script %q: %w", mainRel, err)
	}
	srcBytes, err := os.ReadFile(entryPath)
	if err != nil {
		if os.IsNotExist(err) {

			if _, ymlErr := os.Stat(ymlPath); os.IsNotExist(ymlErr) {
				return nil, nil
			}
		}
		return nil, fmt.Errorf("cannot read %s: %w", mainRel, err)
	}

	defCfg := filepath.Join(dir, "config.yml")
	if _, err := os.Stat(defCfg); err != nil {
		defCfg = ""
	}

	return &luaPlugin{
		info:       info,
		pluginDir:  dir,
		entryFile:  filepath.ToSlash(filepath.Join(folderName, mainRel)),
		source:     string(srcBytes),
		defaultCfg: defCfg,
	}, nil
}

func loadSingleFilePlugin(filePath, fileName string) (*luaPlugin, error) {
	srcBytes, err := os.ReadFile(filePath)
	if err != nil {
		return nil, err
	}
	base := strings.TrimSuffix(fileName, filepath.Ext(fileName))
	info := ccapi.PluginInfo{
		Name:    base,
		Version: "1.0.0",
		Folder:  base,
	}
	src := string(srcBytes)

	for i, rawLine := range strings.Split(src, "\n") {
		if i > 20 {
			break
		}
		line := strings.TrimSpace(rawLine)
		if !strings.HasPrefix(line, "--") {
			continue
		}
		line = strings.TrimSpace(strings.TrimPrefix(line, "--"))
		switch {
		case strings.HasPrefix(line, "@name "):
			if v := strings.TrimSpace(strings.TrimPrefix(line, "@name ")); v != "" {
				info.Name = v
			}
		case strings.HasPrefix(line, "@version "):
			if v := strings.TrimSpace(strings.TrimPrefix(line, "@version ")); v != "" {
				info.Version = v
			}
		case strings.HasPrefix(line, "@author "):
			info.Author = strings.TrimSpace(strings.TrimPrefix(line, "@author "))
		case strings.HasPrefix(line, "@description "):
			info.Description = strings.TrimSpace(strings.TrimPrefix(line, "@description "))
		}
	}
	return &luaPlugin{
		info:      info,
		pluginDir: filepath.Dir(filePath),
		entryFile: fileName,
		source:    src,
	}, nil
}

func (p *luaPlugin) Info() ccapi.PluginInfo { return p.info }

func (p *luaPlugin) OnEnable(ctx *ccapi.PluginContext) error {
	p.ctx = ctx
	vm := script.NewVM()
	vm.PrintFn = func(line string) {
		ctx.Logger.Info("%s", line)
	}
	vm.RequireFn = func(modName string) (string, string, error) {
		rel := strings.ReplaceAll(modName, ".", "/")
		if !strings.HasSuffix(strings.ToLower(rel), ".lua") {
			rel += ".lua"
		}
		target, err := safeJoinUnder(p.pluginDir, rel)
		if err != nil {
			return "", "", fmt.Errorf("require(%q): path outside plugin directory", modName)
		}
		raw, err := os.ReadFile(target)
		if err != nil {
			return "", "", fmt.Errorf("require(%q): %w", modName, err)
		}
		return filepath.ToSlash(rel), string(raw), nil
	}
	p.vm = vm

	p.pluginObj = p.buildPluginHandle(ctx, vm)
	vm.SetGlobal("plugin", p.pluginObj)
	if ctx.Server != nil {
		vm.SetGlobal("server", wrapServer(ctx.Server, ctx.Commands, ctx, vm, ctx.Logger))
		if ctx.Server.World() != nil {
			vm.SetGlobal("world", wrapWorld(ctx.Server.World()))
		}
	}

	if p.defaultCfg != "" {
		_ = p.ensureDefaultConfig(ctx.DataDir, "config.yml")
	}

	if _, err := vm.DoString(p.entryFile, p.source); err != nil {
		return err
	}
	if _, found, err := vm.CallGlobal("onEnable", p.pluginObj); found && err != nil {
		return err
	}
	return nil
}

func (p *luaPlugin) OnDisable() {
	if p.vm == nil {
		return
	}
	if _, found, err := p.vm.CallGlobal("onDisable", p.pluginObj); found && err != nil && p.ctx != nil {
		p.ctx.Logger.Error("onDisable error: %v", err)
	}
}

func (p *luaPlugin) ensureDefaultConfig(dataDir, fileName string) error {
	if p.defaultCfg == "" {
		return nil
	}
	dst, err := safeJoinUnder(dataDir, fileName)
	if err != nil {
		return err
	}
	if _, err := os.Stat(dst); err == nil {
		return nil
	}
	raw, err := os.ReadFile(p.defaultCfg)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0755); err != nil {
		return err
	}
	return os.WriteFile(dst, raw, 0644)
}

func (p *luaPlugin) buildPluginHandle(ctx *ccapi.PluginContext, vm *script.VM) script.Value {
	methods := map[string]script.GoFunc{
		"name": func(_ *script.VM, _ []script.Value) ([]script.Value, error) {
			return []script.Value{script.Str(p.info.Name)}, nil
		},
		"version": func(_ *script.VM, _ []script.Value) ([]script.Value, error) {
			return []script.Value{script.Str(p.info.Version)}, nil
		},
		"author": func(_ *script.VM, _ []script.Value) ([]script.Value, error) {
			return []script.Value{script.Str(p.info.Author)}, nil
		},
		"description": func(_ *script.VM, _ []script.Value) ([]script.Value, error) {
			return []script.Value{script.Str(p.info.Description)}, nil
		},
		"folder": func(_ *script.VM, _ []script.Value) ([]script.Value, error) {
			return []script.Value{script.Str(p.info.Folder)}, nil
		},
		"dataDir": func(_ *script.VM, _ []script.Value) ([]script.Value, error) {
			return []script.Value{script.Str(filepath.ToSlash(ctx.DataDir))}, nil
		},

		"info": func(_ *script.VM, args []script.Value) ([]script.Value, error) {
			ctx.Logger.Info("%s", script.FormatValues(args[1:]))
			return nil, nil
		},
		"warn": func(_ *script.VM, args []script.Value) ([]script.Value, error) {
			ctx.Logger.Warn("%s", script.FormatValues(args[1:]))
			return nil, nil
		},
		"error": func(_ *script.VM, args []script.Value) ([]script.Value, error) {
			ctx.Logger.Error("%s", script.FormatValues(args[1:]))
			return nil, nil
		},

		"on": func(_ *script.VM, args []script.Value) ([]script.Value, error) {
			if len(args) < 3 {
				return nil, fmt.Errorf("plugin:on(eventName, callback) requires 2 arguments")
			}
			unsub, err := bindEvent(ctx, vm, args[1].String(), args[2])
			if err != nil {
				return nil, err
			}
			ctx.Track(unsub)
			return []script.Value{script.Native(func(_ *script.VM, _ []script.Value) ([]script.Value, error) {
				unsub()
				return nil, nil
			})}, nil
		},

		"registerCommand": func(_ *script.VM, args []script.Value) ([]script.Value, error) {
			if len(args) < 3 {
				return nil, fmt.Errorf("plugin:registerCommand(name, [opts], handler) requires at least 2 arguments")
			}
			var cmdName string
			var opts *script.Table
			var handler script.Value
			if args[1].Kind == script.KindTable && args[1].T != nil {
				opts = args[1].T
				cmdName = strings.TrimSpace(opts.GetStr("name").String())
				handler = args[2]
			} else {
				cmdName = strings.TrimSpace(args[1].String())
				if len(args) >= 4 && args[2].Kind == script.KindTable {
					opts = args[2].T
					handler = args[3]
				} else {
					handler = args[2]
				}
			}
			if handler.Kind != script.KindFunc && handler.Kind != script.KindGoFunc {
				return nil, fmt.Errorf("plugin:registerCommand(%q): callback function expected", cmdName)
			}
			cmd := ccapi.Command{
				Name:    cmdName,
				Default: ccapi.PermissionEveryone,
				Handler: func(cc ccapi.CommandContext) {
					argsTbl := script.NewTable()
					for i, a := range cc.Args() {
						argsTbl.SetInt(i+1, script.Str(a))
					}
					if _, err := vm.Call(handler, wrapCommandSender(cc, vm, ctx.Logger), script.Tbl(argsTbl)); err != nil {
						ctx.Logger.Error("Command /%s error: %v", cmdName, err)
					}
				},
			}
			if opts != nil {
				if v := opts.GetStr("description"); !v.IsNil() {
					cmd.Description = v.String()
				}
				if v := opts.GetStr("permission"); !v.IsNil() {
					cmd.Permission = v.String()
				}
				if v := opts.GetStr("playerOnly"); !v.IsNil() {
					cmd.PlayerOnly = v.Truthy()
				}
				if v := opts.GetStr("consoleOnly"); !v.IsNil() {
					cmd.ConsoleOnly = v.Truthy()
				}
				if v := opts.GetStr("override"); !v.IsNil() {
					cmd.Override = v.Truthy()
				}
				if v := opts.GetStr("default"); !v.IsNil() {
					switch strings.ToLower(strings.TrimSpace(v.String())) {
					case "op", "operator":
						cmd.Default = ccapi.PermissionOperator
					case "none":
						cmd.Default = ccapi.PermissionNone
					default:
						cmd.Default = ccapi.PermissionEveryone
					}
				}
				if al := opts.GetStr("aliases"); al.Kind == script.KindTable && al.T != nil {
					for i := 1; i <= al.T.Len(); i++ {
						if a := strings.TrimSpace(al.T.GetInt(i).String()); a != "" {
							cmd.Aliases = append(cmd.Aliases, a)
						}
					}
				}
			}
			if err := ctx.Commands.Register(cmd); err != nil {
				return []script.Value{script.Bool(false), script.Str(err.Error())}, nil
			}
			ctx.Track(func() { ctx.Commands.Unregister(cmd.Name) })
			return []script.Value{script.Bool(true)}, nil
		},

		"unregisterCommand": func(_ *script.VM, args []script.Value) ([]script.Value, error) {
			name := strings.TrimSpace(script.ArgStr(args, 1, ""))
			if name == "" {
				return []script.Value{script.Bool(false)}, nil
			}
			if ctx.Commands.Has(name) {
				ctx.Commands.Unregister(name)
				return []script.Value{script.Bool(true)}, nil
			}
			if ctx.Commands.IsReserved(name) {
				ctx.Commands.DisableBuiltin(name)
				ctx.Track(func() { ctx.Commands.RestoreBuiltin(name) })
				return []script.Value{script.Bool(true)}, nil
			}
			return []script.Value{script.Bool(false)}, nil
		},

		"after": func(_ *script.VM, args []script.Value) ([]script.Value, error) {
			if len(args) < 3 {
				return nil, fmt.Errorf("plugin:after(ticks, callback) requires 2 arguments")
			}
			ticks := script.ArgInt(args, 1, 1)
			cb := args[2]
			if cb.Kind != script.KindFunc && cb.Kind != script.KindGoFunc {
				return nil, fmt.Errorf("plugin:after: callback function expected")
			}
			id := ctx.Scheduler.After(ticks, func() {
				if _, err := vm.Call(cb); err != nil {
					ctx.Logger.Error("Scheduled after() error: %v", err)
				}
			})
			ctx.Track(func() { ctx.Scheduler.Cancel(id) })
			return []script.Value{wrapTask(ctx.Scheduler, id)}, nil
		},

		"every": func(_ *script.VM, args []script.Value) ([]script.Value, error) {
			if len(args) < 3 {
				return nil, fmt.Errorf("plugin:every(ticks, callback) requires 2 arguments")
			}
			ticks := script.ArgInt(args, 1, 20)
			cb := args[2]
			if cb.Kind != script.KindFunc && cb.Kind != script.KindGoFunc {
				return nil, fmt.Errorf("plugin:every: callback function expected")
			}
			id := ctx.Scheduler.Every(ticks, func() {
				if _, err := vm.Call(cb); err != nil {
					ctx.Logger.Error("Scheduled every() error: %v", err)
				}
			})
			ctx.Track(func() { ctx.Scheduler.Cancel(id) })
			return []script.Value{wrapTask(ctx.Scheduler, id)}, nil
		},

		"saveDefaultConfig": func(_ *script.VM, args []script.Value) ([]script.Value, error) {
			fileName := script.ArgStr(args, 1, "config.yml")
			if err := p.ensureDefaultConfig(ctx.DataDir, fileName); err != nil {
				return []script.Value{script.Bool(false), script.Str(err.Error())}, nil
			}
			return []script.Value{script.Bool(true)}, nil
		},

		"getConfig": func(_ *script.VM, args []script.Value) ([]script.Value, error) {
			fileName := script.ArgStr(args, 1, "config.yml")
			var defaults *script.Table
			if len(args) >= 2 && args[1].Kind == script.KindTable {
				fileName = "config.yml"
				defaults = args[1].T
			} else if len(args) >= 3 && args[2].Kind == script.KindTable {
				defaults = args[2].T
			}
			dst, err := safeJoinUnder(ctx.DataDir, fileName)
			if err != nil {
				return nil, err
			}
			raw, err := os.ReadFile(dst)
			if err != nil {
				if os.IsNotExist(err) {
					if defaults != nil {
						if m, ok := script.Tbl(defaults).ToGo().(map[string]interface{}); ok {
							_ = os.MkdirAll(filepath.Dir(dst), 0755)
							_ = os.WriteFile(dst, []byte(MarshalSimpleYAML(m)), 0644)
							return []script.Value{script.FromGo(m)}, nil
						}
					}
					return []script.Value{script.Tbl(script.NewTable())}, nil
				}
				return nil, err
			}
			parsed := ParseSimpleYAML(string(raw))

			if defaults != nil {
				if dm, ok := script.Tbl(defaults).ToGo().(map[string]interface{}); ok {
					changed := mergeDefaults(parsed, dm)
					if changed {
						_ = os.WriteFile(dst, []byte(MarshalSimpleYAML(parsed)), 0644)
					}
				}
			}
			return []script.Value{script.FromGo(parsed)}, nil
		},

		"saveConfig": func(_ *script.VM, args []script.Value) ([]script.Value, error) {
			if len(args) < 2 || args[1].Kind != script.KindTable {
				return nil, fmt.Errorf("plugin:saveConfig(table, [filename]) requires a config table")
			}
			fileName := script.ArgStr(args, 2, "config.yml")
			dst, err := safeJoinUnder(ctx.DataDir, fileName)
			if err != nil {
				return nil, err
			}
			m, ok := args[1].ToGo().(map[string]interface{})
			if !ok {
				return nil, fmt.Errorf("plugin:saveConfig: root config must be a key-value table")
			}
			if err := os.MkdirAll(filepath.Dir(dst), 0755); err != nil {
				return []script.Value{script.Bool(false), script.Str(err.Error())}, nil
			}
			if err := os.WriteFile(dst, []byte(MarshalSimpleYAML(m)), 0644); err != nil {
				return []script.Value{script.Bool(false), script.Str(err.Error())}, nil
			}
			return []script.Value{script.Bool(true)}, nil
		},

		"readFile": func(_ *script.VM, args []script.Value) ([]script.Value, error) {
			rel := script.ArgStr(args, 1, "")
			dst, err := safeJoinUnder(ctx.DataDir, rel)
			if err != nil {
				return []script.Value{script.Nil(), script.Str(err.Error())}, nil
			}
			raw, err := os.ReadFile(dst)
			if err != nil {
				return []script.Value{script.Nil(), script.Str(err.Error())}, nil
			}
			return []script.Value{script.Str(string(raw))}, nil
		},

		"writeFile": func(_ *script.VM, args []script.Value) ([]script.Value, error) {
			rel := script.ArgStr(args, 1, "")
			content := script.ArgStr(args, 2, "")
			dst, err := safeJoinUnder(ctx.DataDir, rel)
			if err != nil {
				return []script.Value{script.Bool(false), script.Str(err.Error())}, nil
			}
			if err := os.MkdirAll(filepath.Dir(dst), 0755); err != nil {
				return []script.Value{script.Bool(false), script.Str(err.Error())}, nil
			}
			if err := os.WriteFile(dst, []byte(content), 0644); err != nil {
				return []script.Value{script.Bool(false), script.Str(err.Error())}, nil
			}
			return []script.Value{script.Bool(true)}, nil
		},
	}

	return script.User(&script.UserData{
		TypeName: "Plugin",
		Methods:  methods,
		ToString: func() string { return fmt.Sprintf("Plugin(%s v%s)", p.info.Name, p.info.Version) },
	})
}

func wrapTask(sched *ccapi.Scheduler, id ccapi.TaskID) script.Value {
	return script.User(&script.UserData{
		TypeName: "Task",
		Methods: map[string]script.GoFunc{
			"cancel": func(_ *script.VM, _ []script.Value) ([]script.Value, error) {
				sched.Cancel(id)
				return nil, nil
			},
		},
	})
}

func safeJoinUnder(baseDir, rel string) (string, error) {
	rel = strings.TrimSpace(rel)
	if rel == "" {
		return "", fmt.Errorf("empty relative path")
	}
	absBase, err := filepath.Abs(baseDir)
	if err != nil {
		return "", err
	}
	absTarget, err := filepath.Abs(filepath.Join(absBase, filepath.FromSlash(rel)))
	if err != nil {
		return "", err
	}
	relCheck, err := filepath.Rel(absBase, absTarget)
	if err != nil || relCheck == ".." || strings.HasPrefix(relCheck, ".."+string(filepath.Separator)) || filepath.IsAbs(relCheck) {
		return "", fmt.Errorf("path escapes plugin sandbox")
	}
	return absTarget, nil
}

func mergeDefaults(dst, defaults map[string]interface{}) bool {
	changed := false
	for k, dv := range defaults {
		existing, exists := dst[k]
		if !exists {
			dst[k] = dv
			changed = true
			continue
		}
		dm, okD := dv.(map[string]interface{})
		em, okE := existing.(map[string]interface{})
		if okD && okE && mergeDefaults(em, dm) {
			changed = true
		}
	}
	return changed
}
