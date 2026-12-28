//   _____            _             _____
//  / ____|          | |           / ____|
// | |     ___  _ __ | |_ _ __ ___| |     __ _ _ __ _ __ ___
// | |    / _ \| '_ \| __| '__/ _ \ |    / _` | '__| '__/ _ \
// | |___| (_) | | | | |_| | | (_) | |___| (_| | |  | | | (_) |
//  \_____\___/|_| |_|\__|_|  \___/ \_____\__,_|_|  |_|  \___/
// author: vk.com/kamacyta

package api

type World interface {
	GetBlock(x, y, z int32) int32
	GetMeta(x, y, z int32) int32
	SetBlock(x, y, z, id, meta int32)
	HighestBlock(x, z int32) int32
	Spawn() Vec3
	Time() int32
	SetTime(t int32)
	Weather() string
	SetWeather(kind string, durationSeconds int32) bool
	GameRule(name string) (bool, bool)
	SetGameRule(name string, value bool) bool
	SpawnMob(species string, x, y, z float32, baby bool) (int32, bool)
	Explode(x, y, z, radius float32, breakBlocks bool)
	PlaySound(name string, x, y, z, volume, pitch float32)
	SpawnParticle(name string, x, y, z float32, data int32)
	DropItem(x, y, z float32, id, damage, count int32)
	StrikeLightning(x, y, z float32)
}

type Server interface {
	Players() []Player
	PlayerByName(name string) Player
	PlayerByEntityID(eid int64) Player
	OnlineCount() int
	MaxPlayers() int
	BroadcastMessage(text string)
	DispatchCommand(command string)
	Version() string
	World() World
	Worlds() []string
	LoadWorld(name, generator string, seed int64) error
	SpawnHologram(worldName, id string, x, y, z float32, text string)
	UpdateHologram(id, text string) bool
	RemoveHologram(id string) bool
	SpawnNPC(spec NPCSpec) (NPC, error)
	NPC(id string) (NPC, bool)
	NPCs() []NPC
	RemoveNPC(id string) bool
	Plugins() []PluginStatus
}
