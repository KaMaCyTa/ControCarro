//   _____            _             _____
//  / ____|          | |           / ____|
// | |     ___  _ __ | |_ _ __ ___| |     __ _ _ __ _ __ ___
// | |    / _ \| '_ \| __| '__/ _ \ |    / _` | '__| '__/ _ \
// | |___| (_) | | | | |_| | | (_) | |___| (_| | |  | | | (_) |
//  \_____\___/|_| |_|\__|_|  \___/ \_____\__,_|_|  |_|  \___/
// author: vk.com/kamacyta

package types

type Vec3 struct {
	X, Y, Z float32
}

type ItemSnapshot struct {
	ID     int32
	Damage int32
	Count  int32
	Name   string
	Lore   []string
}

type ChestMenu struct {
	Title     string
	Double    bool
	AllowTake *bool
	Items     map[int32]ItemSnapshot
	OnClick   func(player Player, slot int32, item ItemSnapshot)
	OnClose   func(player Player)
}

type NPCSpec struct {
	ID            string
	WorldName     string
	Species       string
	NameTag       string
	X, Y, Z       float32
	Yaw, Pitch    float32
	Scale         float32
	Variant       int32
	Immobile      bool
	LookAtPlayers bool
	HeldItemID    int32
	HeldItemMeta  int32
	OnInteract    func(player Player, npc NPC)
}

type NPC interface {
	ID() string
	EntityID() int64
	WorldName() string
	Species() uint32
	NameTag() string
	SetNameTag(tag string)
	Scale() float32
	SetScale(scale float32)
	Variant() int32
	SetVariant(v int32)
	Position() Vec3
	Teleport(x, y, z, yaw, pitch float32)
	SetLookAtPlayers(enabled bool)
	SetHeldItem(id, damage int32)
	SetOnInteract(fn func(player Player, npc NPC))
	Remove()
}

type Player interface {
	Name() string
	Identity() string
	IP() string
	EntityID() int64
	WorldName() string
	DisplayName() string
	SetDisplayName(name string)
	NameTag() string
	SetNameTag(tag string)
	GameMode() int32
	SetGameMode(mode int32)
	Position() Vec3
	Teleport(x, y, z float32)
	TeleportWorld(worldName string, x, y, z float32) error
	Health() float32
	SetHealth(hp float32)
	MaxHealth() float32
	SetMaxHealth(hp float32)
	Food() float32
	SetFood(food float32)
	XPLevel() int32
	SetXPLevel(level int32)
	AddXP(amount int32)
	IsOperator() bool
	HasPermission(node string) bool
	SetPermission(node string, allowed bool)
	UnsetPermission(node string)
	ClearPermissions()
	SendMessage(text string)
	SendPopup(text string)
	SendTip(text string)
	SendTitle(title, subtitle string, fadeIn, stay, fadeOut int32)
	ClearTitle()
	SendActionBar(text string)
	ShowBossBar(id, title string, healthPercent float32, color uint32)
	HideBossBar(id string)
	PlaySound(name string, volume, pitch float32)
	SpawnParticle(name string, x, y, z float32, data int32)
	Transfer(address string, port uint16)
	OpenChestMenu(menu ChestMenu)
	CloseChestMenu()
	Kick(reason string)
	HeldItem() ItemSnapshot
	GiveItem(id, damage, count int32) bool
	GiveNamedItem(id, damage, count int32, name string, lore []string) bool
	HasItem(id, damage, count int32) bool
	CountItem(id, damage int32) int32
	RemoveItem(id, damage, count int32) bool
	SetArmor(slot, id, damage int32)
	ClearInventory()
	ApplyEffect(id, amplifier, durationTicks int32)
	ClearEffects()
	SetMotion(vx, vy, vz float32)
	SetAllowFlight(allow bool)
	SetFlying(flying bool)
	IsSneaking() bool
	IsSprinting() bool
	IsOnGround() bool
	Scale() float32
	SetScale(scale float32)
	SetImmobile(immobile bool)
	SetInvisible(invisible bool)
	SetFire(seconds int32)
	Extinguish()
}

type BlockSnapshot struct {
	X, Y, Z int32
	ID      int32
	Meta    int32
}
