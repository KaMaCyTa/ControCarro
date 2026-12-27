//   _____            _             _____
//  / ____|          | |           / ____|
// | |     ___  _ __ | |_ _ __ ___| |     __ _ _ __ _ __ ___
// | |    / _ \| '_ \| __| '__/ _ \ |    / _` | '__| '__/ _ \
// | |___| (_) | | | | |_| | | (_) | |___| (_| | |  | | | (_) |
//  \_____\___/|_| |_|\__|_|  \___/ \_____\__,_|_|  |_|  \___/
// author: vk.com/kamacyta

package server

import (
	"fmt"
	"math"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	ccapi "ControCarro/api"
	"ControCarro/item"
	"ControCarro/logger"
	"ControCarro/packet"
)

type npcRecord struct {
	ID            string
	EntityID      int64
	WorldName     string
	Species       uint32
	NameTag       string
	X, Y, Z       float32
	Yaw, Pitch    float32
	HeadYaw       float32
	Scale         float32
	Variant       int32
	Immobile      bool
	LookAtPlayers bool
	HeldItem      item.Stack
	OnInteract    func(player ccapi.Player, npc ccapi.NPC)
	lastClick     map[string]time.Time
}

type npcStore struct {
	mu    sync.RWMutex
	byID  map[string]*npcRecord
	byEID map[int64]*npcRecord
	seq   int64
}

func newNPCStore() *npcStore {
	return &npcStore{
		byID:  make(map[string]*npcRecord),
		byEID: make(map[int64]*npcRecord),
	}
}

func (l *Engine) npcRegistry() *npcStore {
	if l.npcs == nil {
		l.npcs = newNPCStore()
	}
	return l.npcs
}

func (l *Engine) npcCount() int {
	if l.npcs == nil {
		return 0
	}
	l.npcs.mu.RLock()
	n := len(l.npcs.byID)
	l.npcs.mu.RUnlock()
	return n
}

func parseNPCSpecies(raw string) (uint32, bool) {
	if sp, ok := parseMobSpeciesName(raw); ok {
		return uint32(sp), true
	}
	return 0, false
}

func npcSpawnPackets(n *npcRecord) [][]byte {
	pkts := [][]byte{
		packet.AddNPC(n.EntityID, n.Species, n.X, n.Y, n.Z, n.Yaw, n.Pitch, n.Scale, n.Variant, n.NameTag, n.Immobile),
	}
	if !n.HeldItem.Empty() {
		pkts = append(pkts, packet.MobEquipment(n.EntityID, n.HeldItem, 0, 0))
	}
	return pkts
}

func (l *Engine) SpawnNPC(spec ccapi.NPCSpec) (ccapi.NPC, error) {
	species, ok := parseNPCSpecies(spec.Species)
	if !ok {
		return nil, fmt.Errorf("unknown NPC species: %q", spec.Species)
	}
	reg := l.npcRegistry()
	id := strings.TrimSpace(spec.ID)
	if id == "" {
		seq := atomic.AddInt64(&reg.seq, 1)
		id = fmt.Sprintf("npc_%d", seq)
	}
	worldName := strings.TrimSpace(spec.WorldName)
	if worldName == "" {
		worldName = worldDirectoryName()
	}
	scale := spec.Scale
	if scale <= 0 {
		scale = 1.0
	}
	if scale < 0.1 {
		scale = 0.1
	}
	if scale > 10.0 {
		scale = 10.0
	}

	var held item.Stack
	if spec.HeldItemID > 0 {
		held = item.Stack{ID: spec.HeldItemID, Damage: spec.HeldItemMeta, Count: 1}
	}

	reg.mu.Lock()
	if old, exists := reg.byID[id]; exists {
		delete(reg.byEID, old.EntityID)
		delete(reg.byID, id)
		reg.mu.Unlock()
		l.broadcastWorld(old.WorldName, packet.RemoveEntity(int32(old.EntityID)))
		reg.mu.Lock()
	}
	eid := atomic.AddInt64(&l.nextEID, 1) + 750000
	rec := &npcRecord{
		ID:            id,
		EntityID:      eid,
		WorldName:     worldName,
		Species:       species,
		NameTag:       spec.NameTag,
		X:             spec.X,
		Y:             spec.Y,
		Z:             spec.Z,
		Yaw:           spec.Yaw,
		Pitch:         spec.Pitch,
		HeadYaw:       spec.Yaw,
		Scale:         scale,
		Variant:       spec.Variant,
		Immobile:      spec.Immobile,
		LookAtPlayers: spec.LookAtPlayers,
		HeldItem:      held,
		OnInteract:    spec.OnInteract,
		lastClick:     make(map[string]time.Time),
	}
	reg.byID[id] = rec
	reg.byEID[eid] = rec
	pkts := npcSpawnPackets(rec)
	reg.mu.Unlock()

	l.broadcastWorld(worldName, pkts...)
	return apiNPC{listener: l, id: id}, nil
}

func (l *Engine) GetNPC(id string) (ccapi.NPC, bool) {
	reg := l.npcRegistry()
	reg.mu.RLock()
	_, ok := reg.byID[id]
	reg.mu.RUnlock()
	if !ok {
		return nil, false
	}
	return apiNPC{listener: l, id: id}, true
}

func (l *Engine) ListNPCs() []ccapi.NPC {
	reg := l.npcRegistry()
	reg.mu.RLock()
	ids := make([]string, 0, len(reg.byID))
	for id := range reg.byID {
		ids = append(ids, id)
	}
	reg.mu.RUnlock()
	sort.Strings(ids)
	out := make([]ccapi.NPC, 0, len(ids))
	for _, id := range ids {
		out = append(out, apiNPC{listener: l, id: id})
	}
	return out
}

func (l *Engine) RemoveNPC(id string) bool {
	reg := l.npcRegistry()
	reg.mu.Lock()
	rec, ok := reg.byID[id]
	if ok {
		delete(reg.byID, id)
		delete(reg.byEID, rec.EntityID)
	}
	reg.mu.Unlock()
	if !ok {
		return false
	}
	l.broadcastWorld(rec.WorldName, packet.RemoveEntity(int32(rec.EntityID)))
	return true
}

func (l *Engine) sendExistingNPCs(sess *Session) {
	if sess == nil || sess.isClosed() || l.npcs == nil {
		return
	}
	wn := sess.WorldName()
	l.npcs.mu.RLock()
	var pkts [][]byte
	for _, n := range l.npcs.byID {
		if strings.EqualFold(n.WorldName, wn) {
			pkts = append(pkts, npcSpawnPackets(n)...)
		}
	}
	l.npcs.mu.RUnlock()
	if len(pkts) > 0 {
		l.sendPackets(sess, pkts...)
	}
}

func (l *Engine) clearNPCsFor(sess *Session, worldName string) {
	if sess == nil || sess.isClosed() || l.npcs == nil {
		return
	}
	l.npcs.mu.RLock()
	var pkts [][]byte
	for _, n := range l.npcs.byID {
		if strings.EqualFold(n.WorldName, worldName) {
			pkts = append(pkts, packet.RemoveEntity(int32(n.EntityID)))
		}
	}
	l.npcs.mu.RUnlock()
	if len(pkts) > 0 {
		l.sendPackets(sess, pkts...)
	}
}

func (l *Engine) handleNPCInteract(sess *Session, targetEID int64) bool {
	if sess == nil || l.npcs == nil {
		return false
	}
	l.npcs.mu.Lock()
	rec, ok := l.npcs.byEID[targetEID]
	if !ok {
		l.npcs.mu.Unlock()
		return false
	}
	now := time.Now()
	if prev, seen := rec.lastClick[sess.Key]; seen && now.Sub(prev) < 250*time.Millisecond {
		l.npcs.mu.Unlock()
		return true
	}
	rec.lastClick[sess.Key] = now
	id := rec.ID
	cb := rec.OnInteract
	l.npcs.mu.Unlock()

	pl := apiPlayer{listener: l, sess: sess}
	handle := apiNPC{listener: l, id: id}
	if l.apiRuntime != nil {
		ev := &ccapi.NPCInteractEvent{Player: pl, NPC: handle}
		l.apiRuntime.Events.EmitNPCInteract(ev)
		if ev.Cancelled() {
			return true
		}
	}
	if cb != nil {
		func() {
			defer func() {
				if r := recover(); r != nil {
					logger.Warn("Recovered from panic in NPC %q onInteract: %v", id, r)
				}
			}()
			cb(pl, handle)
		}()
	}
	return true
}

func (l *Engine) tickNPCs(sessions []*Session) {
	if l.npcs == nil || len(sessions) == 0 {
		return
	}
	type moveJob struct {
		world string
		pkt   []byte
	}
	var jobs []moveJob

	l.npcs.mu.Lock()
	for _, n := range l.npcs.byID {
		if !n.LookAtPlayers {
			continue
		}
		var nearest *Session
		bestDistSq := float32(100.0)
		for _, s := range sessions {
			if s == nil || s.isClosed() || s.State() != StateSpawned {
				continue
			}
			if !strings.EqualFold(s.WorldName(), n.WorldName) {
				continue
			}
			px, py, pz := s.Position()
			dx, dy, dz := px-n.X, (py+1.62)-(n.Y+1.62*n.Scale), pz-n.Z
			d2 := dx*dx + dy*dy + dz*dz
			if d2 < bestDistSq {
				bestDistSq = d2
				nearest = s
			}
		}
		if nearest == nil {
			continue
		}
		px, py, pz := nearest.Position()
		dx, dy, dz := px-n.X, (py+1.62)-(n.Y+1.62*n.Scale), pz-n.Z
		horiz := float32(math.Sqrt(float64(dx*dx + dz*dz)))
		wantYaw := float32(math.Atan2(float64(-dx), float64(dz)) * 180 / math.Pi)
		wantPitch := float32(-math.Atan2(float64(dy), float64(horiz)) * 180 / math.Pi)
		if math.Abs(float64(normalizeMobYawDelta(wantYaw-n.HeadYaw))) < 2.5 && math.Abs(float64(wantPitch-n.Pitch)) < 2.5 {
			continue
		}
		n.HeadYaw = wantYaw
		n.Yaw = wantYaw
		n.Pitch = wantPitch
		jobs = append(jobs, moveJob{
			world: n.WorldName,
			pkt:   packet.MoveMobOrientation(int32(n.EntityID), n.X, n.Y, n.Z, n.Yaw, n.Pitch, n.HeadYaw, true),
		})
	}
	l.npcs.mu.Unlock()

	for _, j := range jobs {
		l.broadcastWorld(j.world, j.pkt)
	}
}

type apiNPC struct {
	listener *Engine
	id       string
}

func (n apiNPC) withRead(fn func(*npcRecord)) {
	if n.listener == nil || n.listener.npcs == nil {
		return
	}
	n.listener.npcs.mu.RLock()
	if rec, ok := n.listener.npcs.byID[n.id]; ok {
		fn(rec)
	}
	n.listener.npcs.mu.RUnlock()
}

func (n apiNPC) ID() string { return n.id }
func (n apiNPC) EntityID() int64 {
	var eid int64
	n.withRead(func(r *npcRecord) { eid = r.EntityID })
	return eid
}
func (n apiNPC) WorldName() string {
	var wn string
	n.withRead(func(r *npcRecord) { wn = r.WorldName })
	return wn
}
func (n apiNPC) Species() uint32 {
	var sp uint32
	n.withRead(func(r *npcRecord) { sp = r.Species })
	return sp
}
func (n apiNPC) NameTag() string {
	var tag string
	n.withRead(func(r *npcRecord) { tag = r.NameTag })
	return tag
}
func (n apiNPC) SetNameTag(tag string) {
	if n.listener == nil || n.listener.npcs == nil {
		return
	}
	n.listener.npcs.mu.Lock()
	rec, ok := n.listener.npcs.byID[n.id]
	if !ok {
		n.listener.npcs.mu.Unlock()
		return
	}
	rec.NameTag = tag
	wn := rec.WorldName
	pkt := packet.NPCMetadata(rec.EntityID, rec.Species, rec.Scale, rec.Variant, rec.NameTag, rec.Immobile)
	n.listener.npcs.mu.Unlock()
	n.listener.broadcastWorld(wn, pkt)
}
func (n apiNPC) Scale() float32 {
	var sc float32 = 1.0
	n.withRead(func(r *npcRecord) { sc = r.Scale })
	return sc
}
func (n apiNPC) SetScale(scale float32) {
	if n.listener == nil || n.listener.npcs == nil {
		return
	}
	if scale < 0.1 {
		scale = 0.1
	}
	if scale > 10.0 {
		scale = 10.0
	}
	n.listener.npcs.mu.Lock()
	rec, ok := n.listener.npcs.byID[n.id]
	if !ok {
		n.listener.npcs.mu.Unlock()
		return
	}
	rec.Scale = scale
	wn := rec.WorldName
	pkt := packet.NPCMetadata(rec.EntityID, rec.Species, rec.Scale, rec.Variant, rec.NameTag, rec.Immobile)
	n.listener.npcs.mu.Unlock()
	n.listener.broadcastWorld(wn, pkt)
}
func (n apiNPC) Variant() int32 {
	var v int32
	n.withRead(func(r *npcRecord) { v = r.Variant })
	return v
}
func (n apiNPC) SetVariant(v int32) {
	if n.listener == nil || n.listener.npcs == nil {
		return
	}
	n.listener.npcs.mu.Lock()
	rec, ok := n.listener.npcs.byID[n.id]
	if !ok {
		n.listener.npcs.mu.Unlock()
		return
	}
	rec.Variant = v
	wn := rec.WorldName
	pkt := packet.NPCMetadata(rec.EntityID, rec.Species, rec.Scale, rec.Variant, rec.NameTag, rec.Immobile)
	n.listener.npcs.mu.Unlock()
	n.listener.broadcastWorld(wn, pkt)
}
func (n apiNPC) Position() ccapi.Vec3 {
	var v ccapi.Vec3
	n.withRead(func(r *npcRecord) { v = ccapi.Vec3{X: r.X, Y: r.Y, Z: r.Z} })
	return v
}
func (n apiNPC) Teleport(x, y, z, yaw, pitch float32) {
	if n.listener == nil || n.listener.npcs == nil {
		return
	}
	n.listener.npcs.mu.Lock()
	rec, ok := n.listener.npcs.byID[n.id]
	if !ok {
		n.listener.npcs.mu.Unlock()
		return
	}
	rec.X, rec.Y, rec.Z, rec.Yaw, rec.Pitch, rec.HeadYaw = x, y, z, yaw, pitch, yaw
	wn := rec.WorldName
	pkt := packet.MoveMobOrientation(int32(rec.EntityID), x, y, z, yaw, pitch, yaw, true)
	n.listener.npcs.mu.Unlock()
	n.listener.broadcastWorld(wn, pkt)
}
func (n apiNPC) SetLookAtPlayers(enabled bool) {
	if n.listener == nil || n.listener.npcs == nil {
		return
	}
	n.listener.npcs.mu.Lock()
	if rec, ok := n.listener.npcs.byID[n.id]; ok {
		rec.LookAtPlayers = enabled
	}
	n.listener.npcs.mu.Unlock()
}
func (n apiNPC) SetHeldItem(id, damage int32) {
	if n.listener == nil || n.listener.npcs == nil {
		return
	}
	var st item.Stack
	if id > 0 {
		st = item.Stack{ID: id, Damage: damage, Count: 1}
	}
	n.listener.npcs.mu.Lock()
	rec, ok := n.listener.npcs.byID[n.id]
	if !ok {
		n.listener.npcs.mu.Unlock()
		return
	}
	rec.HeldItem = st
	wn := rec.WorldName
	pkt := packet.MobEquipment(rec.EntityID, st, 0, 0)
	n.listener.npcs.mu.Unlock()
	n.listener.broadcastWorld(wn, pkt)
}
func (n apiNPC) SetOnInteract(fn func(player ccapi.Player, npc ccapi.NPC)) {
	if n.listener == nil || n.listener.npcs == nil {
		return
	}
	n.listener.npcs.mu.Lock()
	if rec, ok := n.listener.npcs.byID[n.id]; ok {
		rec.OnInteract = fn
	}
	n.listener.npcs.mu.Unlock()
}
func (n apiNPC) Remove() {
	if n.listener != nil {
		n.listener.RemoveNPC(n.id)
	}
}
