//   _____            _             _____
//  / ____|          | |           / ____|
// | |     ___  _ __ | |_ _ __ ___| |     __ _ _ __ _ __ ___
// | |    / _ \| '_ \| __| '__/ _ \ |    / _` | '__| '__/ _ \
// | |___| (_) | | | | |_| | | (_) | |___| (_| | |  | | | (_) |
//  \_____\___/|_| |_|\__|_|  \___/ \_____\__,_|_|  |_|  \___/
// author: vk.com/kamacyta

package command

import (
	"ControCarro/api/types"
	"errors"
	"strings"
	"sync"
)

type CommandContext interface {
	SenderName() string
	Player() types.Player
	Args() []string
	Reply(text string)
	IsConsole() bool
	IsOperator() bool
	HasPermission(node string) bool
}

type PermissionDefault uint8

const (
	PermissionEveryone PermissionDefault = iota
	PermissionOperator
	PermissionNone
)

type Command struct {
	Name        string
	Aliases     []string
	Description string
	ParamType   string
	Permission  string
	Default     PermissionDefault
	PlayerOnly  bool
	ConsoleOnly bool
	Override    bool
	Handler     func(CommandContext)
}

type CommandRegistry struct {
	mu       sync.RWMutex
	byName   map[string]Command
	primary  map[string]Command
	reserved map[string]struct{}
	disabled map[string]struct{}
}

func NewCommandRegistry() *CommandRegistry {
	return &CommandRegistry{
		byName:   make(map[string]Command),
		primary:  make(map[string]Command),
		reserved: make(map[string]struct{}),
		disabled: make(map[string]struct{}),
	}
}

func (r *CommandRegistry) Reserve(names ...string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, name := range names {
		name = normalizeCommandName(name)
		if name != "" {
			r.reserved[name] = struct{}{}
		}
	}
}

func normalizeCommandName(v string) string {
	return strings.ToLower(strings.TrimSpace(strings.TrimPrefix(v, "/")))
}

func (r *CommandRegistry) Register(cmd Command) error {
	cmd.Name = normalizeCommandName(cmd.Name)
	if cmd.Name == "" || cmd.Handler == nil {
		return errors.New("command name and handler are required")
	}
	if cmd.ParamType == "" {
		cmd.ParamType = "rawtext"
	}
	aliases := make([]string, 0, len(cmd.Aliases))
	for _, a := range cmd.Aliases {
		a = normalizeCommandName(a)
		if a != "" && a != cmd.Name {
			aliases = append(aliases, a)
		}
	}
	cmd.Aliases = aliases

	r.mu.Lock()
	defer r.mu.Unlock()
	if !cmd.Override {
		if _, reserved := r.reserved[cmd.Name]; reserved {
			return errors.New("command name is reserved: " + cmd.Name)
		}
		if _, exists := r.byName[cmd.Name]; exists {
			return errors.New("command already registered: " + cmd.Name)
		}
		for _, a := range cmd.Aliases {
			if _, reserved := r.reserved[a]; reserved {
				return errors.New("command alias is reserved: " + a)
			}
			if _, exists := r.byName[a]; exists {
				return errors.New("command alias already registered: " + a)
			}
		}
	} else {
		if old, exists := r.byName[cmd.Name]; exists {
			delete(r.primary, old.Name)
			delete(r.byName, old.Name)
			for _, oa := range old.Aliases {
				delete(r.byName, oa)
			}
		}
		for _, a := range cmd.Aliases {
			if old, exists := r.byName[a]; exists {
				delete(r.primary, old.Name)
				delete(r.byName, old.Name)
				for _, oa := range old.Aliases {
					delete(r.byName, oa)
				}
			}
		}
	}
	r.primary[cmd.Name] = cmd
	r.byName[cmd.Name] = cmd
	for _, a := range cmd.Aliases {
		r.byName[a] = cmd
	}
	return nil
}

func (r *CommandRegistry) DisableBuiltin(name string) {
	name = normalizeCommandName(name)
	if name == "" {
		return
	}
	r.mu.Lock()
	r.disabled[name] = struct{}{}
	r.mu.Unlock()
}

func (r *CommandRegistry) RestoreBuiltin(name string) {
	name = normalizeCommandName(name)
	if name == "" {
		return
	}
	r.mu.Lock()
	delete(r.disabled, name)
	r.mu.Unlock()
}

func (r *CommandRegistry) IsBuiltinDisabled(name string) bool {
	name = normalizeCommandName(name)
	if name == "" {
		return false
	}
	r.mu.RLock()
	_, ok := r.disabled[name]
	r.mu.RUnlock()
	return ok
}

func (r *CommandRegistry) IsReserved(name string) bool {
	name = normalizeCommandName(name)
	if name == "" {
		return false
	}
	r.mu.RLock()
	_, ok := r.reserved[name]
	r.mu.RUnlock()
	return ok
}

func (r *CommandRegistry) Unregister(name string) {
	name = normalizeCommandName(name)
	if name == "" {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	cmd, ok := r.byName[name]
	if !ok {
		return
	}
	delete(r.primary, cmd.Name)
	delete(r.byName, cmd.Name)
	for _, a := range cmd.Aliases {
		delete(r.byName, a)
	}
}

func (r *CommandRegistry) Lookup(name string) (Command, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	cmd, ok := r.byName[normalizeCommandName(name)]
	return cmd, ok
}

func (r *CommandRegistry) Has(name string) bool {
	_, ok := r.Lookup(name)
	return ok
}

func (r *CommandRegistry) Commands() []Command {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]Command, 0, len(r.primary))
	for _, cmd := range r.primary {
		out = append(out, cmd)
	}
	return out
}
