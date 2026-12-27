//   _____            _             _____
//  / ____|          | |           / ____|
// | |     ___  _ __ | |_ _ __ ___| |     __ _ _ __ _ __ ___
// | |    / _ \| '_ \| __| '__/ _ \ |    / _` | '__| '__/ _ \
// | |___| (_) | | | | |_| | | (_) | |___| (_| | |  | | | (_) |
//  \_____\___/|_| |_|\__|_|  \___/ \_____\__,_|_|  |_|  \___/
// author: vk.com/kamacyta

package api

import "ControCarro/event"

type Cancellable = event.Cancellable
type PlayerJoinEvent = event.PlayerJoinEvent
type PlayerQuitEvent = event.PlayerQuitEvent
type PlayerChatEvent = event.PlayerChatEvent
type PlayerMoveEvent = event.PlayerMoveEvent
type PlayerDamageEvent = event.PlayerDamageEvent
type PlayerDeathEvent = event.PlayerDeathEvent
type CommandPreprocessEvent = event.CommandPreprocessEvent
type BlockBreakEvent = event.BlockBreakEvent
type BlockPlaceEvent = event.BlockPlaceEvent
type EntityExplodeEvent = event.EntityExplodeEvent
type WeatherChangeEvent = event.WeatherChangeEvent
type MobSpawnEvent = event.MobSpawnEvent
type MobDeathEvent = event.MobDeathEvent
type PlayerPreLoginEvent = event.PlayerPreLoginEvent
type PlayerRespawnEvent = event.PlayerRespawnEvent
type PlayerInteractEvent = event.PlayerInteractEvent
type PlayerDropItemEvent = event.PlayerDropItemEvent
type PlayerPickupItemEvent = event.PlayerPickupItemEvent
type PlayerConsumeEvent = event.PlayerConsumeEvent
type PlayerWorldChangeEvent = event.PlayerWorldChangeEvent
type EntityDamageByEntityEvent = event.EntityDamageByEntityEvent
type ContainerOpenEvent = event.ContainerOpenEvent
type ContainerCloseEvent = event.ContainerCloseEvent
type SignChangeEvent = event.SignChangeEvent
type ProjectileHitEvent = event.ProjectileHitEvent
type NPCInteractEvent = event.NPCInteractEvent

type PlayerJoinHandler = event.PlayerJoinHandler
type PlayerQuitHandler = event.PlayerQuitHandler
type PlayerChatHandler = event.PlayerChatHandler
type PlayerMoveHandler = event.PlayerMoveHandler
type PlayerDamageHandler = event.PlayerDamageHandler
type PlayerDeathHandler = event.PlayerDeathHandler
type BlockBreakHandler = event.BlockBreakHandler
type BlockPlaceHandler = event.BlockPlaceHandler
type CommandPreprocessHandler = event.CommandPreprocessHandler
type EntityExplodeHandler = event.EntityExplodeHandler
type WeatherChangeHandler = event.WeatherChangeHandler
type MobSpawnHandler = event.MobSpawnHandler
type MobDeathHandler = event.MobDeathHandler
type PlayerPreLoginHandler = event.PlayerPreLoginHandler
type PlayerRespawnHandler = event.PlayerRespawnHandler
type PlayerInteractHandler = event.PlayerInteractHandler
type PlayerDropItemHandler = event.PlayerDropItemHandler
type PlayerPickupItemHandler = event.PlayerPickupItemHandler
type PlayerConsumeHandler = event.PlayerConsumeHandler
type PlayerWorldChangeHandler = event.PlayerWorldChangeHandler
type EntityDamageByEntityHandler = event.EntityDamageByEntityHandler
type ContainerOpenHandler = event.ContainerOpenHandler
type ContainerCloseHandler = event.ContainerCloseHandler
type SignChangeHandler = event.SignChangeHandler
type ProjectileHitHandler = event.ProjectileHitHandler
type NPCInteractHandler = event.NPCInteractHandler
type EventBus = event.EventBus

func NewEventBus() *EventBus { return event.NewEventBus() }
