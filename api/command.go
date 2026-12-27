//   _____            _             _____
//  / ____|          | |           / ____|
// | |     ___  _ __ | |_ _ __ ___| |     __ _ _ __ _ __ ___
// | |    / _ \| '_ \| __| '__/ _ \ |    / _` | '__| '__/ _ \
// | |___| (_) | | | | |_| | | (_) | |___| (_| | |  | | | (_) |
//  \_____\___/|_| |_|\__|_|  \___/ \_____\__,_|_|  |_|  \___/
// author: vk.com/kamacyta

package api

import "ControCarro/command"

type CommandContext = command.CommandContext
type PermissionDefault = command.PermissionDefault

const (
	PermissionEveryone = command.PermissionEveryone
	PermissionOperator = command.PermissionOperator
	PermissionNone     = command.PermissionNone
)

type Command = command.Command
type CommandRegistry = command.CommandRegistry

func NewCommandRegistry() *CommandRegistry { return command.NewCommandRegistry() }
