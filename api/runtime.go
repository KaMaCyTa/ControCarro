//   _____            _             _____
//  / ____|          | |           / ____|
// | |     ___  _ __ | |_ _ __ ___| |     __ _ _ __ _ __ ___
// | |    / _ \| '_ \| __| '__/ _ \ |    / _` | '__| '__/ _ \
// | |___| (_) | | | | |_| | | (_) | |___| (_| | |  | | | (_) |
//  \_____\___/|_| |_|\__|_|  \___/ \_____\__,_|_|  |_|  \___/
// author: vk.com/kamacyta

package api

type Runtime struct {
	Events    *EventBus
	Commands  *CommandRegistry
	Scheduler *Scheduler
	Plugins   *PluginManager
	Server    Server
}

func NewRuntime() *Runtime {
	return &Runtime{
		Events:    NewEventBus(),
		Commands:  NewCommandRegistry(),
		Scheduler: NewScheduler(),
		Plugins:   NewPluginManager(),
	}
}
