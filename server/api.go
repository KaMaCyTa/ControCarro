//   _____            _             _____
//  / ____|          | |           / ____|
// | |     ___  _ __ | |_ _ __ ___| |     __ _ _ __ _ __ ___
// | |    / _ \| '_ \| __| '__/ _ \ |    / _` | '__| '__/ _ \
// | |___| (_) | | | | |_| | | (_) | |___| (_| | |  | | | (_) |
//  \_____\___/|_| |_|\__|_|  \___/ \_____\__,_|_|  |_|  \___/
// author: vk.com/kamacyta

package server

import (
	"sync/atomic"
	"time"

	"ControCarro/access"
	ccapi "ControCarro/api"
	"ControCarro/config"
	"ControCarro/item"
	"ControCarro/lang"
	"ControCarro/logger"
	"ControCarro/packet"
	"ControCarro/playerdata"
	"ControCarro/world"
)

type apiPlayer struct {
	listener *Engine
	sess     *Session
}

func (p apiPlayer) Name() string        { return p.sess.Name() }
func (p apiPlayer) Identity() string    { return p.sess.Identity() }
func (p apiPlayer) IP() string          { return p.sess.IP() }
func (p apiPlayer) EntityID() int64     { return p.sess.EntityID }
func (p apiPlayer) WorldName() string   { return p.sess.WorldName() }
func (p apiPlayer) DisplayName() string { return p.sess.DisplayName() }
func (p apiPlayer) SetDisplayName(name string) {
	if p.sess != nil {
		p.sess.SetDisplayName(name)
	}
}
func (p apiPlayer) NameTag() string { return p.sess.NameTag() }
func (p apiPlayer) SetNameTag(tag string) {
	if p.listener == nil || p.sess == nil || p.sess.isClosed() {
		return
	}
	p.sess.SetNameTag(tag)
	p.listener.broadcastWorld(p.sess.WorldName(), packet.SetEntityDataWithName(p.sess.EntityID, p.sess.NameTag()))
}
func (p apiPlayer) GameMode() int32 { return p.sess.GameMode() }
func (p apiPlayer) SetGameMode(mode int32) {
	if p.listener != nil && p.sess != nil && mode >= 0 && mode <= 3 {
		p.listener.sendGameMode(p.sess, mode)
	}
}
func (p apiPlayer) Position() ccapi.Vec3 {
	x, y, z := p.sess.Position()
	return ccapi.Vec3{X: x, Y: y, Z: z}
}
func (p apiPlayer) Teleport(x, y, z float32) {
	if p.listener == nil || p.sess == nil || p.sess.isClosed() {
		return
	}
	doTeleport := func() {
		if p.sess.isClosed() {
			return
		}
		yaw, pitch := p.sess.Rotation()
		p.sess.setPosition(x, y, z, yaw, pitch)
		p.sess.resetFall(y)
		p.sess.lockMovementTo(x, y, z)
		p.sess.grantMotionGrace(1200 * time.Millisecond)
		p.listener.sendPackets(p.sess, packet.MovePlayerWithState(p.sess.EntityID, x, y, z, yaw, pitch, packet.MovePlayerModeTeleport, false))
		p.listener.broadcastWorldExcept(p.sess.WorldName(), p.sess, packet.MovePlayer(p.sess.EntityID, x, y, z, yaw, pitch))
	}
	if delay := p.sess.virtualChestClosingDelay(); delay > 0 && p.listener.conn != nil {
		time.AfterFunc(delay, doTeleport)
		return
	}
	doTeleport()
}
func (p apiPlayer) TeleportWorld(worldName string, x, y, z float32) error {
	if p.listener == nil || p.sess == nil || p.sess.isClosed() {
		return nil
	}
	if delay := p.sess.virtualChestClosingDelay(); delay > 0 && p.listener.conn != nil {
		time.AfterFunc(delay, func() {
			if !p.sess.isClosed() {
				_ = p.listener.TransferSessionToWorld(p.sess, worldName, x, y, z)
			}
		})
		return nil
	}
	return p.listener.TransferSessionToWorld(p.sess, worldName, x, y, z)
}
func (p apiPlayer) Health() float32 { return p.sess.Health() }
func (p apiPlayer) SetHealth(hp float32) {
	if p.listener == nil || p.sess == nil || p.sess.isClosed() {
		return
	}
	if hp < 0 {
		hp = 0
	}
	if hp > packet.MaxHealth {
		hp = packet.MaxHealth
	}
	p.sess.mu.Lock()
	p.sess.health = hp
	p.sess.mu.Unlock()
	p.listener.sendPackets(p.sess, packet.HealthUpdate(p.sess.EntityID, hp))
	if hp <= 0 && !p.sess.IsDead() {
		p.listener.killPlayer(p.sess, lang.T("death.generic"))
	}
}
func (p apiPlayer) MaxHealth() float32 {
	if p.sess == nil {
		return packet.MaxHealth
	}
	p.sess.mu.Lock()
	mh := p.sess.maxHealth
	p.sess.mu.Unlock()
	if mh <= 0 {
		return packet.MaxHealth
	}
	return mh
}
func (p apiPlayer) SetMaxHealth(hp float32) {
	if p.listener == nil || p.sess == nil || p.sess.isClosed() {
		return
	}
	if hp < 1 {
		hp = 1
	}
	if hp > 1000 {
		hp = 1000
	}
	p.sess.mu.Lock()
	p.sess.maxHealth = hp
	if p.sess.health > hp {
		p.sess.health = hp
	}
	cur := p.sess.health
	p.sess.mu.Unlock()
	p.listener.sendPackets(p.sess, packet.MobHealth(int32(p.sess.EntityID), cur, hp))
}
func (p apiPlayer) XPLevel() int32 {
	if p.sess == nil {
		return 0
	}
	lvl, _, _ := p.sess.XPState()
	return lvl
}
func (p apiPlayer) SetXPLevel(level int32) {
	if p.listener == nil || p.sess == nil || p.sess.isClosed() {
		return
	}
	if level < 0 {
		level = 0
	}
	p.sess.mu.Lock()
	p.sess.xpLevel = level
	p.sess.xpProgress = 0
	p.sess.mu.Unlock()
	food, sat, exh := p.sess.HungerState()
	p.listener.sendPackets(p.sess, packet.PlayerAttributes(p.sess.EntityID, p.sess.Health(), food, sat, exh, level, 0))
}
func (p apiPlayer) AddXP(amount int32) {
	if p.listener == nil || p.sess == nil || p.sess.isClosed() || amount <= 0 {
		return
	}
	lvl, _, prog := p.sess.addXP(amount)
	food, sat, exh := p.sess.HungerState()
	p.listener.sendPackets(p.sess, packet.PlayerAttributes(p.sess.EntityID, p.sess.Health(), food, sat, exh, lvl, prog))
}
func (p apiPlayer) SetPermission(node string, allowed bool) {
	if p.listener == nil || p.sess == nil {
		return
	}
	if id, ok := permissionIdentity(p.sess); ok {
		access.Permissions.Set(id, node, allowed)
		p.listener.syncCommandPermissions(p.sess)
	}
}
func (p apiPlayer) UnsetPermission(node string) {
	if p.listener == nil || p.sess == nil {
		return
	}
	if id, ok := permissionIdentity(p.sess); ok {
		access.Permissions.Unset(id, node)
		p.listener.syncCommandPermissions(p.sess)
	}
}
func (p apiPlayer) ClearPermissions() {
	if p.listener == nil || p.sess == nil {
		return
	}
	if id, ok := permissionIdentity(p.sess); ok {
		access.Permissions.Clear(id)
		p.listener.syncCommandPermissions(p.sess)
	}
}
func (p apiPlayer) PlaySound(name string, volume, pitch float32) {
	if p.listener == nil || p.sess == nil || p.sess.isClosed() || name == "" {
		return
	}
	if volume <= 0 {
		volume = 1
	}
	if pitch <= 0 {
		pitch = 1
	}
	x, y, z := p.sess.Position()
	p.listener.sendPackets(p.sess, packet.PlaySound(name, x, y, z, volume, pitch))
}
func (p apiPlayer) SpawnParticle(name string, x, y, z float32, data int32) {
	if p.listener == nil || p.sess == nil || p.sess.isClosed() {
		return
	}
	if evID, ok := packet.ParticleEventID(name); ok {
		p.listener.broadcastInWorldNear(p.listener.worldOf(p.sess), x, z, 64, packet.LevelEvent(evID, x, y, z, data))
	}
}
func (p apiPlayer) Food() float32 { return p.sess.Food() }
func (p apiPlayer) SetFood(food float32) {
	if p.listener == nil || p.sess == nil || p.sess.isClosed() {
		return
	}
	if food < 0 {
		food = 0
	}
	if food > MaxFood {
		food = MaxFood
	}
	p.sess.mu.Lock()
	p.sess.food = food
	sat := p.sess.saturation
	p.sess.mu.Unlock()
	p.listener.sendPackets(p.sess, packet.UpdateHunger(p.sess.EntityID, food, sat))
}
func (p apiPlayer) IsOperator() bool { return isAdmin(p.sess) }
func (p apiPlayer) HasPermission(node string) bool {
	return p.listener != nil && p.listener.hasPermission(p.sess, node, false)
}
func (p apiPlayer) SendMessage(text string) {
	if p.listener != nil && p.sess != nil && !p.sess.isClosed() {
		p.listener.sendMessage(p.sess, text)
	}
}
func (p apiPlayer) SendPopup(text string) {
	if p.listener != nil && p.sess != nil && !p.sess.isClosed() {
		p.listener.sendPackets(p.sess, packet.PopupText(text))
	}
}
func (p apiPlayer) SendTip(text string) {
	if p.listener != nil && p.sess != nil && !p.sess.isClosed() {
		p.listener.sendPackets(p.sess, packet.TipText(text))
	}
}
func (p apiPlayer) SendTitle(title, subtitle string, fadeIn, stay, fadeOut int32) {
	if p.listener != nil && p.sess != nil {
		p.listener.SendTitle(p.sess, title, subtitle, fadeIn, stay, fadeOut)
	}
}
func (p apiPlayer) ClearTitle() {
	if p.listener != nil && p.sess != nil {
		p.listener.ClearTitle(p.sess)
	}
}
func (p apiPlayer) SendActionBar(text string) {
	if p.listener != nil && p.sess != nil {
		p.listener.SendActionBar(p.sess, text)
	}
}
func (p apiPlayer) ShowBossBar(id, title string, healthPercent float32, color uint32) {
	if p.listener != nil && p.sess != nil {
		p.listener.ShowBossBar(p.sess, id, title, healthPercent, color)
	}
}
func (p apiPlayer) HideBossBar(id string) {
	if p.listener != nil && p.sess != nil {
		p.listener.HideBossBar(p.sess, id)
	}
}
func (p apiPlayer) Transfer(address string, port uint16) {
	if p.listener != nil && p.sess != nil {
		p.listener.TransferPlayer(p.sess, address, port)
	}
}
func (p apiPlayer) OpenChestMenu(menu ccapi.ChestMenu) {
	if p.listener == nil || p.sess == nil || p.sess.isClosed() {
		return
	}
	items := make(map[int32]item.Stack, len(menu.Items))
	for slot, snap := range menu.Items {
		st := item.Stack{ID: snap.ID, Damage: snap.Damage, Count: snap.Count}
		if snap.Name != "" || len(snap.Lore) > 0 {
			st.Tag = item.EncodeDisplayTag(snap.Name, snap.Lore)
		}
		items[slot] = st
	}
	var onClick func(slot int32, st item.Stack)
	if menu.OnClick != nil {
		onClick = func(slot int32, st item.Stack) {
			snap := menu.Items[slot]
			snap.ID = st.ID
			snap.Damage = st.Damage
			snap.Count = st.Count
			menu.OnClick(p, slot, snap)
		}
	}
	var onClose func()
	if menu.OnClose != nil {
		onClose = func() { menu.OnClose(p) }
	}
	p.listener.OpenVirtualChestWithOptions(p.sess, menu.Title, menu.Double, menu.AllowTake, items, onClick, onClose)
}
func (p apiPlayer) CloseChestMenu() {
	if p.listener != nil && p.sess != nil {
		p.listener.closeVirtualChestWithDelay(p.sess, true, true)
	}
}
func (p apiPlayer) Kick(reason string) {
	if p.listener == nil || p.sess == nil || p.sess.isClosed() {
		return
	}
	if reason == "" {
		reason = lang.T("kick.default_reason")
	}
	p.listener.sendPackets(p.sess, packet.Disconnect(reason))
	p.listener.closeSession(p.sess, reason)
}
func (p apiPlayer) HeldItem() ccapi.ItemSnapshot {
	if p.sess == nil {
		return ccapi.ItemSnapshot{}
	}
	st := p.sess.HeldItem()
	return ccapi.ItemSnapshot{ID: st.ID, Damage: st.Damage, Count: st.Count}
}
func (p apiPlayer) GiveItem(id, damage, count int32) bool {
	if p.listener == nil || p.sess == nil || p.sess.isClosed() || id <= 0 || count <= 0 {
		return false
	}
	remaining := p.listener.addItemToInventory(p.sess, item.Stack{ID: id, Damage: damage, Count: count})
	return remaining < count
}
func (p apiPlayer) GiveNamedItem(id, damage, count int32, name string, lore []string) bool {
	if p.listener == nil || p.sess == nil || p.sess.isClosed() || id <= 0 || count <= 0 {
		return false
	}
	st := item.Stack{ID: id, Damage: damage, Count: count, Tag: item.EncodeDisplayTag(name, lore)}
	remaining := p.listener.addItemToInventory(p.sess, st)
	return remaining < count
}
func (p apiPlayer) CountItem(id, damage int32) int32 {
	if p.sess == nil || id <= 0 {
		return 0
	}
	inv := p.sess.inventoryStore()
	var total int32
	for slot := int32(0); slot < int32(inv.Len()); slot++ {
		st := inv.Slot(slot)
		if !st.Empty() && st.ID == id && (damage < 0 || st.Damage == damage) {
			total += st.Count
		}
	}
	return total
}
func (p apiPlayer) HasItem(id, damage, count int32) bool {
	if count <= 0 {
		return true
	}
	return p.CountItem(id, damage) >= count
}
func (p apiPlayer) RemoveItem(id, damage, count int32) bool {
	if p.listener == nil || p.sess == nil || p.sess.isClosed() || id <= 0 || count <= 0 {
		return false
	}
	if !p.HasItem(id, damage, count) {
		return false
	}
	inv := p.sess.inventoryStore()
	rem := count
	for slot := int32(0); slot < int32(inv.Len()) && rem > 0; slot++ {
		st := inv.Slot(slot)
		if st.Empty() || st.ID != id || (damage >= 0 && st.Damage != damage) {
			continue
		}
		if st.Count <= rem {
			rem -= st.Count
			inv.Set(slot, item.Stack{})
		} else {
			st.Count -= rem
			rem = 0
			inv.Set(slot, st)
		}
	}
	p.listener.sendInventoryContent(p.sess)
	return true
}
func (p apiPlayer) SetArmor(slot, id, damage int32) {
	if p.listener == nil || p.sess == nil || p.sess.isClosed() || slot < 0 || slot >= 4 {
		return
	}
	inv := p.sess.inventoryStore()
	if id <= 0 {
		inv.SetArmor(slot, item.Stack{})
	} else {
		inv.SetArmor(slot, item.Stack{ID: id, Damage: damage, Count: 1})
	}
	p.listener.sendArmorContent(p.sess)
}
func (p apiPlayer) SetMotion(vx, vy, vz float32) {
	if p.listener == nil || p.sess == nil || p.sess.isClosed() {
		return
	}
	p.sess.grantMotionGrace(1500 * time.Millisecond)
	p.sess.setMotion(vx, vy, vz)
	p.listener.sendPackets(p.sess, packet.SetEntityMotion(p.sess.EntityID, vx, vy, vz))
}
func (p apiPlayer) SetAllowFlight(allow bool) {
	if p.listener == nil || p.sess == nil || p.sess.isClosed() {
		return
	}
	p.sess.mu.Lock()
	p.sess.allowFly = allow
	if !allow {
		p.sess.flying = false
	}
	flying := p.sess.flying
	p.sess.mu.Unlock()
	p.listener.sendPackets(p.sess, packet.AdventureSettingsCustom(p.sess.GameMode(), isAdmin(p.sess), allow, flying))
}
func (p apiPlayer) SetFlying(flying bool) {
	if p.listener == nil || p.sess == nil || p.sess.isClosed() {
		return
	}
	p.sess.mu.Lock()
	if flying {
		p.sess.allowFly = true
	}
	p.sess.flying = flying
	allow := p.sess.allowFly
	p.sess.mu.Unlock()
	p.listener.sendPackets(p.sess, packet.AdventureSettingsCustom(p.sess.GameMode(), isAdmin(p.sess), allow, flying))
}
func (p apiPlayer) IsSneaking() bool { return p.sess != nil && p.sess.Sneaking() }
func (p apiPlayer) IsSprinting() bool {
	if p.sess == nil {
		return false
	}
	return p.sess.Sprinting()
}
func (p apiPlayer) IsOnGround() bool {
	if p.sess == nil {
		return false
	}
	og, _ := p.sess.movementState()
	return og
}
func (p apiPlayer) syncVisualMeta() {
	if p.listener == nil || p.sess == nil || p.sess.isClosed() {
		return
	}
	p.sess.mu.Lock()
	sc := p.sess.scale
	if sc <= 0 {
		sc = 1.0
	}
	inv := p.sess.invisible
	imm := p.sess.immobile
	snk := p.sess.sneaking
	spr := p.sess.sprinting
	burn := p.sess.fireTicks > 0
	p.sess.mu.Unlock()
	pkt := packet.PlayerVisualMetadata(p.sess.EntityID, p.sess.NameTag(), sc, inv, imm, snk, spr, burn)
	p.listener.broadcastWorld(p.sess.WorldName(), pkt)
}
func (p apiPlayer) Scale() float32 {
	if p.sess == nil {
		return 1.0
	}
	p.sess.mu.Lock()
	sc := p.sess.scale
	p.sess.mu.Unlock()
	if sc <= 0 {
		return 1.0
	}
	return sc
}
func (p apiPlayer) SetScale(scale float32) {
	if p.sess == nil {
		return
	}
	if scale < 0.1 {
		scale = 0.1
	}
	if scale > 5.0 {
		scale = 5.0
	}
	p.sess.mu.Lock()
	p.sess.scale = scale
	p.sess.mu.Unlock()
	p.syncVisualMeta()
}
func (p apiPlayer) SetImmobile(immobile bool) {
	if p.sess == nil {
		return
	}
	p.sess.mu.Lock()
	p.sess.immobile = immobile
	p.sess.mu.Unlock()
	p.syncVisualMeta()
}
func (p apiPlayer) SetInvisible(invisible bool) {
	if p.sess == nil {
		return
	}
	p.sess.mu.Lock()
	p.sess.invisible = invisible
	p.sess.mu.Unlock()
	p.syncVisualMeta()
}
func (p apiPlayer) SetFire(seconds int32) {
	if p.sess == nil || seconds <= 0 {
		return
	}
	p.sess.mu.Lock()
	p.sess.fireTicks = seconds * 20
	p.sess.mu.Unlock()
	p.syncVisualMeta()
}
func (p apiPlayer) Extinguish() {
	if p.sess == nil {
		return
	}
	p.sess.mu.Lock()
	p.sess.fireTicks = 0
	p.sess.mu.Unlock()
	p.syncVisualMeta()
}
func (p apiPlayer) ClearInventory() {
	if p.listener == nil || p.sess == nil || p.sess.isClosed() {
		return
	}
	inv := p.sess.inventoryStore()
	for slot := int32(0); slot < int32(inv.Len()); slot++ {
		inv.Set(slot, item.Stack{})
	}
	for slot := int32(0); slot < 4; slot++ {
		inv.SetArmor(slot, item.Stack{})
	}
	p.sess.setOffhandItem(item.Stack{})
	p.listener.sendInventoryContent(p.sess)
	p.listener.sendArmorContent(p.sess)
	p.listener.sendOffhandContent(p.sess)
}
func (p apiPlayer) ApplyEffect(id, amplifier, durationTicks int32) {
	if p.listener == nil || p.sess == nil || p.sess.isClosed() {
		return
	}
	p.listener.applyEffect(p.sess, playerdata.Effect{
		ID: id, Amplifier: amplifier, Duration: durationTicks, ShowParticles: true,
	})
}
func (p apiPlayer) ClearEffects() {
	if p.listener != nil && p.sess != nil && !p.sess.isClosed() {
		p.listener.clearEffects(p.sess)
	}
}

type apiCommandContext struct {
	listener *Engine
	sess     *Session
	source   string
	args     []string
	replyFn  func(string)
}

func (c *apiCommandContext) SenderName() string { return c.source }
func (c *apiCommandContext) Player() ccapi.Player {
	if c.sess == nil {
		return nil
	}
	return apiPlayer{listener: c.listener, sess: c.sess}
}
func (c *apiCommandContext) Args() []string { return append([]string(nil), c.args...) }
func (c *apiCommandContext) Reply(text string) {
	if c.replyFn != nil {
		c.replyFn(text)
		return
	}
	if c.sess != nil {
		c.listener.sendMessage(c.sess, text)
		return
	}
	logger.Plain(stripColors(text))
}
func (c *apiCommandContext) IsConsole() bool  { return c.sess == nil }
func (c *apiCommandContext) IsOperator() bool { return isAdmin(c.sess) }
func (c *apiCommandContext) HasPermission(node string) bool {
	return c.listener != nil && c.listener.hasPermission(c.sess, node, false)
}

type apiServer struct{ listener *Engine }

func (s apiServer) Players() []ccapi.Player {
	if s.listener == nil {
		return nil
	}
	sessions := s.listener.sessions.all()
	out := make([]ccapi.Player, 0, len(sessions))
	for _, sess := range sessions {
		if sess == nil || sess.isClosed() || sess.State() != StateSpawned {
			continue
		}
		out = append(out, apiPlayer{listener: s.listener, sess: sess})
	}
	return out
}

func (s apiServer) PlayerByName(name string) ccapi.Player {
	if s.listener == nil || s.listener.sessions == nil {
		return nil
	}
	sess := s.listener.sessions.byName(name)
	if sess == nil || sess.isClosed() || sess.State() != StateSpawned {
		return nil
	}
	return apiPlayer{listener: s.listener, sess: sess}
}

func (s apiServer) PlayerByEntityID(eid int64) ccapi.Player {
	if s.listener == nil || s.listener.sessions == nil {
		return nil
	}
	sess := s.listener.sessions.byEntityID(eid)
	if sess == nil || sess.isClosed() || sess.State() != StateSpawned {
		return nil
	}
	return apiPlayer{listener: s.listener, sess: sess}
}

func (s apiServer) OnlineCount() int {
	if s.listener == nil || s.listener.sessions == nil {
		return 0
	}
	return s.listener.sessions.onlineCount()
}

func (s apiServer) MaxPlayers() int { return config.Properties.MaxPlayers }

func (s apiServer) BroadcastMessage(text string) {
	if s.listener != nil {
		s.listener.broadcastMessage(text)
	}
}

func (s apiServer) DispatchCommand(command string) {
	if s.listener != nil {
		s.listener.safeCommand("PLUGIN", nil, command)
	}
}

func (s apiServer) Version() string { return config.Version }

func (s apiServer) Worlds() []string { return world.Worlds.Names() }

func (s apiServer) LoadWorld(name, generator string, seed int64) error {
	_, err := world.Worlds.LoadOrCreate(name, generator, seed)
	return err
}

func (s apiServer) SpawnHologram(worldName, id string, x, y, z float32, text string) {
	if s.listener != nil {
		s.listener.SpawnHologram(worldName, id, x, y, z, text)
	}
}

func (s apiServer) UpdateHologram(id, text string) bool {
	return s.listener != nil && s.listener.UpdateHologram(id, text)
}

func (s apiServer) RemoveHologram(id string) bool {
	return s.listener != nil && s.listener.RemoveHologram(id)
}

func (s apiServer) SpawnNPC(spec ccapi.NPCSpec) (ccapi.NPC, error) {
	if s.listener == nil {
		return nil, nil
	}
	return s.listener.SpawnNPC(spec)
}

func (s apiServer) NPC(id string) (ccapi.NPC, bool) {
	if s.listener == nil {
		return nil, false
	}
	return s.listener.GetNPC(id)
}

func (s apiServer) NPCs() []ccapi.NPC {
	if s.listener == nil {
		return nil
	}
	return s.listener.ListNPCs()
}

func (s apiServer) RemoveNPC(id string) bool {
	return s.listener != nil && s.listener.RemoveNPC(id)
}

func (s apiServer) Plugins() []ccapi.PluginStatus {
	if s.listener == nil || s.listener.apiRuntime == nil || s.listener.apiRuntime.Plugins == nil {
		return nil
	}
	return s.listener.apiRuntime.Plugins.List()
}

type apiWorld struct {
	listener *Engine
}

func (w apiWorld) GetBlock(x, y, z int32) int32 { return world.Default.GetBlock(x, y, z) }
func (w apiWorld) GetMeta(x, y, z int32) int32  { return world.Default.GetMeta(x, y, z) }
func (w apiWorld) HighestBlock(x, z int32) int32 {
	return world.Default.HighestBlock(x, z)
}
func (w apiWorld) Spawn() ccapi.Vec3 {
	return ccapi.Vec3{X: SpawnX, Y: spawnY(), Z: SpawnZ}
}
func (w apiWorld) SetBlock(x, y, z, id, meta int32) {
	if w.listener != nil {
		w.listener.applyBlock(nil, x, y, z, id, meta)
		return
	}
	world.Default.SetBlock(x, y, z, id, meta)
}
func (w apiWorld) Time() int32 { return world.Time() }
func (w apiWorld) SetTime(t int32) {
	world.SetTime(t)
	if w.listener != nil {
		w.listener.broadcast(packet.SetTime(world.Time()))
	}
}
func (w apiWorld) Weather() string {
	if w.listener == nil {
		return "clear"
	}
	return w.listener.Weather().String()
}
func (w apiWorld) SetWeather(kind string, durationSeconds int32) bool {
	if w.listener == nil {
		return false
	}
	k, ok := ParseWeatherKind(kind)
	if !ok {
		return false
	}
	w.listener.SetWeather(k, durationSeconds)
	return true
}
func (w apiWorld) GameRule(name string) (bool, bool) {
	if w.listener == nil {
		return false, false
	}
	return w.listener.GameRule(name)
}
func (w apiWorld) SetGameRule(name string, value bool) bool {
	if w.listener == nil {
		return false
	}
	_, ok := w.listener.SetGameRule(name, value)
	return ok
}
func (w apiWorld) SpawnMob(species string, x, y, z float32, baby bool) (int32, bool) {
	if w.listener == nil {
		return 0, false
	}
	k, ok := parseMobSpeciesName(species)
	if !ok {
		return 0, false
	}
	return w.listener.spawnMob(k, x, y, z, baby)
}
func (w apiWorld) Explode(x, y, z, radius float32, breakBlocks bool) {
	if w.listener != nil {
		w.listener.explodeAt(x, y, z, radius, breakBlocks, false)
	}
}
func (w apiWorld) PlaySound(name string, x, y, z, volume, pitch float32) {
	if w.listener == nil || name == "" {
		return
	}
	if volume <= 0 {
		volume = 1
	}
	if pitch <= 0 {
		pitch = 1
	}
	w.listener.broadcastInWorldNear(world.Default, x, z, 64, packet.PlaySound(name, x, y, z, volume, pitch))
}
func (w apiWorld) SpawnParticle(name string, x, y, z float32, data int32) {
	if w.listener == nil {
		return
	}
	if evID, ok := packet.ParticleEventID(name); ok {
		w.listener.broadcastInWorldNear(world.Default, x, z, 64, packet.LevelEvent(evID, x, y, z, data))
	}
}
func (w apiWorld) DropItem(x, y, z float32, id, damage, count int32) {
	if w.listener == nil || id <= 0 || count <= 0 {
		return
	}
	w.listener.spawnDroppedItem(item.Stack{ID: id, Damage: damage, Count: count}, x, y, z, 0, 0.15, 0, 10)
}
func (w apiWorld) StrikeLightning(x, y, z float32) {
	if w.listener == nil {
		return
	}
	eid := atomic.AddInt64(&w.listener.nextEID, 1) + 850000
	w.listener.broadcastInWorldNear(world.Default, x, z, 128,
		packet.AddLightningBolt(eid, x, y, z),
		packet.PlaySound("ambient.weather.thunder", x, y, z, 2.0, 1.0),
	)
	time.AfterFunc(1200*time.Millisecond, func() {
		w.listener.broadcastInWorldNear(world.Default, x, z, 128, packet.RemoveEntity(int32(eid)))
	})
}

func (s apiServer) World() ccapi.World { return apiWorld{listener: s.listener} }
