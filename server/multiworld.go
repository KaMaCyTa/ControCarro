//   _____            _             _____
//  / ____|          | |           / ____|
// | |     ___  _ __ | |_ _ __ ___| |     __ _ _ __ _ __ ___
// | |    / _ \| '_ \| __| '__/ _ \ |    / _` | '__| '__/ _ \
// | |___| (_) | | | | |_| | | (_) | |___| (_| | |  | | | (_) |
//  \_____\___/|_| |_|\__|_|  \___/ \_____\__,_|_|  |_|  \___/
// author: vk.com/kamacyta

package server

import (
	"bytes"
	"fmt"
	"strconv"
	"strings"
	"time"

	ccapi "ControCarro/api"
	"ControCarro/config"
	"ControCarro/lang"
	"ControCarro/logger"
	"ControCarro/packet"
	"ControCarro/protocol"
	"ControCarro/world"
)

var emptyChunkPayload = make([]byte, 1+512+256+2)

func emptyChunkPacket(cx, cz int32) []byte {
	pk := new(bytes.Buffer)
	pk.WriteByte(0x3a)
	protocol.WriteSignedVarInt(pk, cx)
	protocol.WriteSignedVarInt(pk, cz)
	protocol.WriteByteArray(pk, emptyChunkPayload)
	return pk.Bytes()
}

func worldNameFor(w *world.World) string {
	if w == nil || w == world.Default {
		if p := world.Worlds.Primary(); p != nil {
			return p.Name
		}
		return ""
	}
	for _, mw := range world.Worlds.All() {
		if mw != nil && mw.World == w {
			return mw.Name
		}
	}
	return ""
}

func (l *Engine) worldOf(sess *Session) *world.World {
	if sess == nil {
		return world.Default
	}
	if mw, ok := world.Worlds.Get(sess.WorldName()); ok && mw != nil && mw.World != nil {
		return mw.World
	}
	return world.Default
}

func (l *Engine) broadcastBlockUpdate(w *world.World, x, y, z, id, meta int32) {
	if l.sessions == nil {
		return
	}
	if w == nil {
		w = world.Default
	}
	batch := packet.Batch([][]byte{packet.UpdateBlock(x, y, z, id, meta)})
	for _, s := range l.sessions.all() {
		if s == nil || s.Conn == nil || s.isClosed() || s.State() != StateSpawned {
			continue
		}
		if l.worldOf(s) != w {
			continue
		}
		if s.masksVirtualChestBlock(w, x, y, z) {
			continue
		}
		s.Conn.Send(batch)
	}
}

func (l *Engine) broadcastInWorld(w *world.World, packets ...[]byte) {
	if l.sessions == nil || len(packets) == 0 {
		return
	}
	if w == nil {
		w = world.Default
	}
	batch := packet.Batch(packets)
	for _, s := range l.sessions.all() {
		if s == nil || s.Conn == nil || s.isClosed() || s.State() != StateSpawned {
			continue
		}
		if l.worldOf(s) != w {
			continue
		}
		s.Conn.Send(batch)
	}
}

func (l *Engine) broadcastInWorldNear(w *world.World, x, z, radius float32, packets ...[]byte) {
	if l.sessions == nil || len(packets) == 0 {
		return
	}
	if w == nil {
		w = world.Default
	}
	batch := packet.Batch(packets)
	for _, s := range l.sessions.all() {
		if s == nil || s.Conn == nil || s.isClosed() || s.State() != StateSpawned {
			continue
		}
		if l.worldOf(s) != w {
			continue
		}
		r := radius
		if r <= 0 {
			r = float32(s.ViewDistance()*16 + 32)
		}
		px, _, pz := s.Position()
		dx, dz := px-x, pz-z
		if dx*dx+dz*dz > r*r {
			continue
		}
		s.Conn.Send(batch)
	}
}

func (l *Engine) broadcastWorldSound(w *world.World, soundID byte, x, y, z float32, extraData int32) {
	l.broadcastInWorldNear(w, x, z, 64, packet.LevelSoundEvent(soundID, x, y, z, extraData, 1))
}

func (l *Engine) broadcastWorldLevelEvent(w *world.World, eventID int32, x, y, z float32, data int32) {
	l.broadcastInWorldNear(w, x, z, 128, packet.LevelEvent(eventID, x, y, z, data))
}

func (l *Engine) broadcastWorld(worldName string, packets ...[]byte) {
	if l.sessions == nil || len(packets) == 0 {
		return
	}
	batch := packet.Batch(packets)
	for _, s := range l.sessions.all() {
		if s == nil || s.Conn == nil || s.isClosed() || s.State() != StateSpawned {
			continue
		}
		if worldName != "" && !strings.EqualFold(s.WorldName(), worldName) {
			continue
		}
		s.Conn.Send(batch)
	}
}

func (l *Engine) broadcastWorldExcept(worldName string, except *Session, packets ...[]byte) {
	if l.sessions == nil || len(packets) == 0 {
		return
	}
	batch := packet.Batch(packets)
	for _, s := range l.sessions.all() {
		if s == except || s == nil || s.Conn == nil || s.isClosed() || s.State() != StateSpawned {
			continue
		}
		if worldName != "" && !strings.EqualFold(s.WorldName(), worldName) {
			continue
		}
		s.Conn.Send(batch)
	}
}

func (l *Engine) despawnVisibleMobsFor(sess *Session) {
	if sess == nil || sess.isClosed() {
		return
	}
	sess.mu.Lock()
	if len(sess.visibleMobs) == 0 {
		sess.mu.Unlock()
		return
	}
	var pkts [][]byte
	for eid := range sess.visibleMobs {
		pkts = append(pkts, packet.RemoveEntity(eid))
	}
	sess.visibleMobs = make(map[int32]bool)
	sess.mu.Unlock()
	if len(pkts) > 0 {
		l.sendPackets(sess, pkts...)
	}
}

func (l *Engine) TransferSessionToWorld(sess *Session, targetName string, tx, ty, tz float32) error {
	if sess == nil || sess.isClosed() {
		return fmt.Errorf("session closed")
	}
	mw, ok := world.Worlds.Get(targetName)
	if !ok || mw == nil || mw.World == nil {
		return fmt.Errorf("world %q not found", targetName)
	}

	oldWorld := sess.WorldName()
	oldDim := sess.Dimension()
	newDim := int32(mw.Dimension)

	if l.apiRuntime != nil {
		ev := &ccapi.PlayerWorldChangeEvent{
			Player: apiPlayer{listener: l, sess: sess},
			From:   oldWorld,
			To:     mw.Name,
		}
		l.apiRuntime.Events.EmitPlayerWorldChange(ev)
		if ev.Cancelled() {
			return fmt.Errorf("world change cancelled")
		}
	}

	l.dismountSessionVehicle(sess, false)
	if !strings.EqualFold(oldWorld, mw.Name) {
		l.despawnVisibleMobsFor(sess)
		l.clearHologramsFor(sess, oldWorld)
		l.clearNPCsFor(sess, oldWorld)
		for _, other := range l.sessions.all() {
			if other == sess || other == nil || other.isClosed() || other.State() != StateSpawned {
				continue
			}
			if strings.EqualFold(other.WorldName(), oldWorld) {
				l.sendPackets(other, packet.RemoveEntity(int32(sess.EntityID)))
				l.sendPackets(sess, packet.RemoveEntity(int32(other.EntityID)))
			}
		}
	}

	sess.mu.Lock()
	oldSent := make([][2]int32, 0, len(sess.sentChunks))
	for c := range sess.sentChunks {
		oldSent = append(oldSent, c)
	}
	sess.sentChunks = make(map[[2]int32]bool)
	sess.queuedChunks = make(map[[2]int32]bool)
	sess.chunkQueue = nil
	sess.lastChunkX = chunkCoord(tx)
	sess.lastChunkZ = chunkCoord(tz)
	sess.mu.Unlock()

	sess.setWorld(mw.Name, newDim)
	yaw, pitch := sess.Rotation()
	sess.setPosition(tx, ty, tz, yaw, pitch)
	sess.resetFall(ty)
	sess.lockMovementTo(tx, ty, tz)
	sess.grantMotionGrace(2 * time.Second)

	radius := sess.ViewDistance()
	if radius < 2 {
		radius = 4
	}
	clientRadius := radius + 2
	if clientRadius > 12 {
		clientRadius = 12
	}
	makeChunkRadiusPkt := func(r int32) []byte {
		b := new(bytes.Buffer)
		b.WriteByte(0x46)
		protocol.WriteSignedVarInt(b, r)
		return b.Bytes()
	}

	if oldDim != newDim {
		sess.mu.Lock()
		sess.dimChangingUntil = time.Now().Add(3 * time.Second)
		sess.mu.Unlock()
		newCX, newCZ := chunkCoord(tx), chunkCoord(tz)
		for dx := int32(-1); dx <= 1; dx++ {
			for dz := int32(-1); dz <= 1; dz++ {
				_ = l.encodedChunkInWorld(mw.World, newCX+dx, newCZ+dz)
			}
		}
		l.sendPackets(sess, packet.ChangeDimension(newDim, tx, ty, tz, false))
		l.sendPackets(sess,
			makeChunkRadiusPkt(clientRadius),
			packet.SetTime(world.Time()),
		)
	} else if !strings.EqualFold(oldWorld, mw.Name) {

		l.sendPackets(sess, makeChunkRadiusPkt(0))
		newCX, newCZ := chunkCoord(tx), chunkCoord(tz)
		var clears [][]byte
		for _, c := range oldSent {
			dx, dz := abs32(c[0]-newCX), abs32(c[1]-newCZ)
			if dx > radius || dz > radius {
				clears = append(clears, emptyChunkPacket(c[0], c[1]))
				if len(clears) >= 16 {
					l.sendPackets(sess, clears...)
					clears = clears[:0]
				}
			}
		}
		if len(clears) > 0 {
			l.sendPackets(sess, clears...)
		}
		l.sendPackets(sess, makeChunkRadiusPkt(clientRadius), packet.SetTime(world.Time()))
	} else {
		l.sendPackets(sess, makeChunkRadiusPkt(clientRadius), packet.SetTime(world.Time()))
	}

	if mw.Dimension == world.DimensionNether {
		l.sendPackets(sess,
			packet.LevelEvent(levelEventStopThunder, 0, 0, 0, 0),
			packet.LevelEvent(levelEventStopRain, 0, 0, 0, 0),
		)
	} else {
		l.syncWeatherTo(sess)
	}

	l.queueChunks(sess, chunkCoord(tx), chunkCoord(tz), radius)
	l.flushChunkQueue(sess, chunkBytesPerFlush*8)

	if oldDim != newDim {
		l.sendPackets(sess,
			packet.PlayStatus(3),
			packet.MovePlayerWithState(sess.EntityID, tx, ty, tz, yaw, pitch, packet.MovePlayerModeTeleport, false),
		)
	} else {
		l.sendPackets(sess, packet.MovePlayerWithState(sess.EntityID, tx, ty, tz, yaw, pitch, packet.MovePlayerModeTeleport, false))
	}
	l.sendExistingDrops(sess)
	l.sendExistingXPOrbs(sess)
	l.sendExistingHolograms(sess)
	l.sendExistingNPCs(sess)
	l.sendExistingVehicles(sess)

	if EnablePlayerEntities && !strings.EqualFold(oldWorld, mw.Name) {
		for _, other := range l.sessions.all() {
			if other == sess || other == nil || other.isClosed() || other.State() != StateSpawned {
				continue
			}
			if strings.EqualFold(other.WorldName(), mw.Name) {
				sUUID, _, _ := sess.Profile()
				oUUID, _, _ := other.Profile()
				l.sendPackets(other,
					packet.AddPlayer(sess.EntityID, sUUID, sess.Name(), tx, ty, tz, yaw, pitch),
					packet.SetEntityFlags(sess.EntityID, sess.playerFlags()),
					packet.MobArmorEquipment(sess.EntityID, sess.ArmorSnapshot()),
					l.heldEquipmentPacket(sess),
					l.offhandEquipmentPacket(sess),
				)
				ox, oy, oz := other.Position()
				oyaw, opitch := other.Rotation()
				l.sendPackets(sess,
					packet.AddPlayer(other.EntityID, oUUID, other.Name(), ox, oy, oz, oyaw, opitch),
					packet.SetEntityFlags(other.EntityID, other.playerFlags()),
					packet.MobArmorEquipment(other.EntityID, other.ArmorSnapshot()),
					l.heldEquipmentPacket(other),
					l.offhandEquipmentPacket(other),
				)
			}
		}
	}

	logger.Debug("%s moved to world %q (dim=%d) at %.1f %.1f %.1f", sess.Name(), mw.Name, newDim, tx, ty, tz)
	return nil
}

func (l *Engine) ensureNetherWorld() (*world.ManagedWorld, error) {
	name := config.Core.World.NetherName
	if strings.TrimSpace(name) == "" {
		name = "nether"
	}
	if mw, ok := world.Worlds.Get(name); ok {
		return mw, nil
	}
	seed := world.Default.Seed()
	if seed == 0 {
		seed = 115115
	}
	return world.Worlds.LoadOrCreate(name, "nether", seed)
}

func (l *Engine) handleWorldCommand(cmd string, args []string, sess *Session, reply func(string)) bool {
	if cmd != "world" && cmd != "mw" {
		return false
	}
	if len(args) < 2 {
		reply(lang.T("cmd.world.usage"))
		return true
	}

	switch strings.ToLower(args[1]) {
	case "list":
		all := world.Worlds.All()
		parts := make([]string, 0, len(all))
		for _, mw := range all {
			dimLabel := "overworld"
			if mw.Dimension == world.DimensionNether {
				dimLabel = "nether"
			} else if mw.Dimension == world.DimensionEnd {
				dimLabel = "end"
			}
			parts = append(parts, fmt.Sprintf("%s §7(%s)§f", mw.Name, dimLabel))
		}
		reply(lang.T("cmd.world.list", len(all), strings.Join(parts, ", ")))
		return true

	case "create":
		if len(args) < 4 {
			reply(lang.T("cmd.world.usage"))
			return true
		}
		name := args[2]
		gen := strings.ToLower(args[3])
		seed := world.Default.Seed() + int64(len(name)*31)
		if len(args) >= 5 {
			if parsed, err := strconv.ParseInt(args[4], 10, 64); err == nil {
				seed = parsed
			}
		}
		mw, err := world.Worlds.LoadOrCreate(name, gen, seed)
		if err != nil {
			reply(lang.T("cmd.world.create_err", err.Error()))
			return true
		}
		reply(lang.T("cmd.world.created", mw.Name, gen, seed))
		return true

	case "tp", "go":
		if len(args) < 3 {
			reply(lang.T("cmd.world.usage"))
			return true
		}
		targetWorld := args[2]
		player := sess
		if len(args) >= 4 {
			player = l.sessions.byName(args[3])
			if player == nil {
				reply(lang.T("cmd.player_not_found_name", args[3]))
				return true
			}
		}
		if player == nil {
			reply(lang.T("cmd.world.usage"))
			return true
		}
		mw, ok := world.Worlds.Get(targetWorld)
		if !ok {
			if strings.EqualFold(targetWorld, config.Core.World.NetherName) && config.Core.World.AllowNether {
				loaded, err := l.ensureNetherWorld()
				if err == nil {
					mw, ok = loaded, true
				}
			}
		}
		if !ok || mw == nil {
			reply(lang.T("cmd.world.not_found", targetWorld))
			return true
		}
		sx, sy, sz, hasSpawn := mw.World.Spawn()
		if !hasSpawn {
			if mw.Dimension == world.DimensionNether {
				sx, sy, sz = mw.World.FindSafeNetherSpawn(0, 0, 16)
			} else {
				sx, sy, sz = mw.World.FindSafeSpawn(0, 0, 24)
			}
			mw.World.SetSpawn(sx, sy, sz)
		}
		if err := l.TransferSessionToWorld(player, mw.Name, float32(sx)+0.5, float32(sy), float32(sz)+0.5); err != nil {
			reply(lang.T("cmd.world.create_err", err.Error()))
			return true
		}
		reply(lang.T("cmd.world.teleported", player.Name(), mw.Name))
		return true

	default:
		reply(lang.T("cmd.world.usage"))
		return true
	}
}

const timeSyncInterval = 200

func (l *Engine) tickWorldTime(tick int64) {
	if l.gameRuleBool("doDaylightCycle") {
		world.AdvanceTime()
	}

	if tick%timeSyncInterval != 0 {
		return
	}

	if l.sessions.count() == 0 {
		return
	}

	l.broadcast(packet.SetTime(world.Time()))
}
