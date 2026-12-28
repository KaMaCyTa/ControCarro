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
	"encoding/binary"
	"math"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"ControCarro/config"
	"ControCarro/item"
	"ControCarro/logger"
	"ControCarro/packet"
	"ControCarro/protocol"
	"ControCarro/world"
)

func (l *Engine) SendTitle(sess *Session, title, subtitle string, fadeIn, stay, fadeOut int32) {
	if sess == nil || sess.isClosed() {
		return
	}
	if fadeIn < 0 {
		fadeIn = 10
	}
	if stay < 0 {
		stay = 40
	}
	if fadeOut < 0 {
		fadeOut = 10
	}
	pkts := [][]byte{
		packet.SetTitle(packet.TitleTypeTimes, "", fadeIn, stay, fadeOut),
	}
	if subtitle != "" {
		pkts = append(pkts, packet.SetTitle(packet.TitleTypeSubtitle, subtitle, fadeIn, stay, fadeOut))
	}
	if title != "" {
		pkts = append(pkts, packet.SetTitle(packet.TitleTypeTitle, title, fadeIn, stay, fadeOut))
	}
	l.sendPackets(sess, pkts...)
}

func (l *Engine) ClearTitle(sess *Session) {
	if sess == nil || sess.isClosed() {
		return
	}
	l.sendPackets(sess, packet.SetTitle(packet.TitleTypeClear, "", 0, 0, 0))
}

func (l *Engine) SendActionBar(sess *Session, text string) {
	if sess == nil || sess.isClosed() {
		return
	}
	l.sendPackets(sess, packet.SetTitle(packet.TitleTypeActionBar, text, 5, 40, 5))
}

func (l *Engine) TransferPlayer(sess *Session, address string, port uint16) {
	if sess == nil || sess.isClosed() || strings.TrimSpace(address) == "" {
		return
	}
	if port == 0 {
		port = 19132
	}
	l.sendPackets(sess, packet.Transfer(strings.TrimSpace(address), port))
}

func (l *Engine) ShowBossBar(sess *Session, id, title string, healthPercent float32, color uint32) {
	if sess == nil || sess.isClosed() || id == "" {
		return
	}
	if healthPercent < 0 {
		healthPercent = 0
	}
	if healthPercent > 1 {
		healthPercent = 1
	}

	sess.mu.Lock()
	if sess.bossBars == nil {
		sess.bossBars = make(map[string]int64)
	}
	eid, exists := sess.bossBars[id]
	if !exists {
		eid = atomic.AddInt64(&l.nextEID, 1) + 900000
		sess.bossBars[id] = eid
	}
	px, py, pz := sess.x, sess.y, sess.z
	sess.mu.Unlock()

	if !exists {
		l.sendPackets(sess,
			packet.AddBossDummyEntity(eid, px, py-6, pz, title, healthPercent),
			packet.BossDummyHealth(eid, healthPercent),
			packet.BossEventShow(eid, title, healthPercent, 0, color, 0),
		)
		return
	}
	l.sendPackets(sess,
		packet.BossDummyTitle(eid, title),
		packet.BossDummyHealth(eid, healthPercent),
		packet.BossEventTitle(eid, title),
		packet.BossEventHealth(eid, healthPercent),
	)
}

func (l *Engine) HideBossBar(sess *Session, id string) {
	if sess == nil || sess.isClosed() || id == "" {
		return
	}
	sess.mu.Lock()
	eid, ok := sess.bossBars[id]
	if ok {
		delete(sess.bossBars, id)
	}
	sess.mu.Unlock()
	if !ok {
		return
	}
	l.sendPackets(sess,
		packet.BossEventHide(eid),
		packet.RemoveEntity(int32(eid)),
	)
}

type Hologram struct {
	ID        string
	EntityID  int64
	WorldName string
	X, Y, Z   float32
	Text      string
}

type hologramStore struct {
	mu    sync.RWMutex
	items map[string]*Hologram
}

func newHologramStore() *hologramStore {
	return &hologramStore{items: make(map[string]*Hologram)}
}

func (l *Engine) hologramRegistry() *hologramStore {
	if l.holograms == nil {
		l.holograms = newHologramStore()
	}
	return l.holograms
}

func (l *Engine) SpawnHologram(worldName, id string, x, y, z float32, text string) {
	if strings.TrimSpace(id) == "" {
		return
	}
	if strings.TrimSpace(worldName) == "" {
		worldName = worldDirectoryName()
	}
	reg := l.hologramRegistry()
	reg.mu.Lock()
	if old, ok := reg.items[id]; ok {
		old.WorldName = worldName
		old.X, old.Y, old.Z = x, y, z
		old.Text = text
		eid := old.EntityID
		reg.mu.Unlock()
		l.broadcastWorld(worldName, packet.RemoveEntity(int32(eid)), packet.AddFloatingText(eid, x, y, z, text))
		return
	}
	eid := atomic.AddInt64(&l.nextEID, 1) + 700000
	h := &Hologram{ID: id, EntityID: eid, WorldName: worldName, X: x, Y: y, Z: z, Text: text}
	reg.items[id] = h
	reg.mu.Unlock()

	l.broadcastWorld(worldName, packet.AddFloatingText(eid, x, y, z, text))
}

func (l *Engine) UpdateHologram(id, text string) bool {
	reg := l.hologramRegistry()
	reg.mu.Lock()
	h, ok := reg.items[id]
	if !ok {
		reg.mu.Unlock()
		return false
	}
	h.Text = text
	eid, wn, x, y, z := h.EntityID, h.WorldName, h.X, h.Y, h.Z
	reg.mu.Unlock()
	l.broadcastWorld(wn, packet.RemoveEntity(int32(eid)), packet.AddFloatingText(eid, x, y, z, text))
	return true
}

func (l *Engine) RemoveHologram(id string) bool {
	reg := l.hologramRegistry()
	reg.mu.Lock()
	h, ok := reg.items[id]
	if ok {
		delete(reg.items, id)
	}
	reg.mu.Unlock()
	if !ok {
		return false
	}
	l.broadcastWorld(h.WorldName, packet.RemoveEntity(int32(h.EntityID)))
	return true
}

func (l *Engine) sendExistingHolograms(sess *Session) {
	if sess == nil || sess.isClosed() || l.holograms == nil {
		return
	}
	wn := sess.WorldName()
	l.holograms.mu.RLock()
	var pkts [][]byte
	for _, h := range l.holograms.items {
		if strings.EqualFold(h.WorldName, wn) {
			pkts = append(pkts, packet.AddFloatingText(h.EntityID, h.X, h.Y, h.Z, h.Text))
		}
	}
	l.holograms.mu.RUnlock()
	if len(pkts) > 0 {
		l.sendPackets(sess, pkts...)
	}
}

func (l *Engine) clearHologramsFor(sess *Session, worldName string) {
	if sess == nil || sess.isClosed() || l.holograms == nil {
		return
	}
	l.holograms.mu.RLock()
	var pkts [][]byte
	for _, h := range l.holograms.items {
		if strings.EqualFold(h.WorldName, worldName) {
			pkts = append(pkts, packet.RemoveEntity(int32(h.EntityID)))
		}
	}
	l.holograms.mu.RUnlock()
	if len(pkts) > 0 {
		l.sendPackets(sess, pkts...)
	}
}

type virtualChestSession struct {
	windowID  byte
	worldName string
	x, y, z   int32
	openX     int32
	double    bool
	allowTake bool
	title     string
	slots     []item.Stack
	onClick   func(slot int32, stack item.Stack)
	onClose   func()
}

func (s *Session) masksVirtualChestBlock(w *world.World, x, y, z int32) bool {
	if s == nil {
		return false
	}
	s.mu.Lock()
	vc := s.virtualChest
	if vc == nil {
		s.mu.Unlock()
		return false
	}
	vx, vy, vz, dbl, wn := vc.x, vc.y, vc.z, vc.double, vc.worldName
	s.mu.Unlock()
	if wn != "" && !strings.EqualFold(wn, worldNameFor(w)) {
		return false
	}
	if z != vz || (y != vy && y != vy+1) {
		return false
	}
	if x == vx {
		return true
	}
	return dbl && x == vx+1
}

func (s *Session) virtualChestClosingDelay() time.Duration {
	if s == nil {
		return 0
	}
	s.mu.Lock()
	until := s.virtualChestClosingUntil
	s.mu.Unlock()
	if until.IsZero() {
		return 0
	}
	rem := time.Until(until)
	if rem <= 0 {
		return 0
	}
	return rem
}

func (s *Session) virtualChestOutOfRange(x, y, z float32) bool {
	if s == nil {
		return false
	}
	s.mu.Lock()
	vc := s.virtualChest
	if vc == nil {
		s.mu.Unlock()
		return false
	}
	dx := x - (float32(vc.x) + 0.5)
	dy := (y + packet.EyeHeight) - (float32(vc.y) + 0.5)
	dz := z - (float32(vc.z) + 0.5)
	s.mu.Unlock()
	return dx*dx+dy*dy+dz*dz > 49.0
}

func (s *Session) hasVirtualChest() bool {
	if s == nil {
		return false
	}
	s.mu.Lock()
	ok := s.virtualChest != nil
	s.mu.Unlock()
	return ok
}

func (s *Session) virtualChestAllowTake() bool {
	if s == nil {
		return false
	}
	s.mu.Lock()
	allow := s.virtualChest != nil && s.virtualChest.allowTake
	s.mu.Unlock()
	return allow
}

func encodeNamedChestNBT(x, y, z int32, customName string, paired bool, pairX, pairZ int32, lead bool) []byte {
	var b bytes.Buffer
	writeStr := func(s string) {
		protocol.WriteVarInt(&b, uint32(len(s)))
		b.WriteString(s)
	}
	b.WriteByte(10)
	writeStr("")
	b.WriteByte(1)
	writeStr("Findable")
	b.WriteByte(0)
	b.WriteByte(1)
	writeStr("isMovable")
	b.WriteByte(1)
	b.WriteByte(8)
	writeStr("id")
	writeStr("Chest")
	if customName != "" {
		b.WriteByte(8)
		writeStr("CustomName")
		writeStr(customName)
	}
	b.WriteByte(3)
	writeStr("x")
	protocol.WriteSignedVarInt(&b, x)
	b.WriteByte(3)
	writeStr("y")
	protocol.WriteSignedVarInt(&b, y)
	b.WriteByte(3)
	writeStr("z")
	protocol.WriteSignedVarInt(&b, z)
	b.WriteByte(9)
	writeStr("Items")
	b.WriteByte(10)
	protocol.WriteSignedVarInt(&b, 0)
	if paired {
		b.WriteByte(1)
		writeStr("pairlead")
		if lead {
			b.WriteByte(1)
		} else {
			b.WriteByte(0)
		}
		b.WriteByte(3)
		writeStr("pairx")
		protocol.WriteSignedVarInt(&b, pairX)
		b.WriteByte(3)
		writeStr("pairz")
		protocol.WriteSignedVarInt(&b, pairZ)
	}
	b.WriteByte(0)
	return b.Bytes()
}

func (l *Engine) OpenVirtualChest(sess *Session, title string, items map[int32]item.Stack, onClick func(slot int32, clicked item.Stack), onClose func()) {
	autoDouble := false
	for slot := range items {
		if slot >= 27 {
			autoDouble = true
			break
		}
	}
	l.OpenVirtualChestSized(sess, title, autoDouble, items, onClick, onClose)
}

func (l *Engine) OpenVirtualChestSized(sess *Session, title string, double bool, items map[int32]item.Stack, onClick func(slot int32, clicked item.Stack), onClose func()) {
	l.OpenVirtualChestWithOptions(sess, title, double, nil, items, onClick, onClose)
}

func (l *Engine) OpenVirtualChestWithOptions(sess *Session, title string, double bool, allowTakeOverride *bool, items map[int32]item.Stack, onClick func(slot int32, clicked item.Stack), onClose func()) {
	if sess == nil || sess.isClosed() {
		return
	}
	allowTake := config.Core.Settings.VirtualChestAllowTake
	if allowTakeOverride != nil {
		allowTake = *allowTakeOverride
	}
	for slot := range items {
		if slot >= 27 {
			double = true
			break
		}
	}
	l.closeOldContainerForChest(sess)
	l.closeVirtualChest(sess, false)

	px, py, pz := sess.Position()
	vx := int32(math.Floor(float64(px)))

	if double && (vx&15) == 15 {
		vx--
	}
	vy := int32(math.Floor(float64(py))) + 3
	if vy >= world.Height-2 {
		vy = int32(math.Floor(float64(py))) - 4
	}
	if vy < 1 {
		vy = 1
	}
	vz := int32(math.Floor(float64(pz)))

	size := 27
	openX := vx
	if double {
		size = 54

		openX = vx + 1
	}
	contents := make([]item.Stack, size)
	for slot, st := range items {
		if slot >= 0 && int(slot) < size {
			contents[slot] = st
		}
	}

	vc := &virtualChestSession{
		windowID:  0,
		worldName: sess.WorldName(),
		x:         vx,
		y:         vy,
		z:         vz,
		openX:     openX,
		double:    double,
		allowTake: allowTake,
		title:     title,
		slots:     contents,
		onClick:   onClick,
		onClose:   onClose,
	}
	sess.mu.Lock()
	winID := sess.nextContainerWindowIDLocked()
	vc.windowID = winID
	sess.chestOpen = false
	sess.furnaceOpen = false
	sess.extraOpen = false
	sess.virtualChest = vc
	sess.mu.Unlock()

	if double {

		l.sendPackets(sess,
			packet.UpdateBlock(vx, vy, vz, IDChestBlock, 2),
			packet.UpdateBlock(vx+1, vy, vz, IDChestBlock, 2),
			packet.UpdateBlock(vx, vy+1, vz, 0, 0),
			packet.UpdateBlock(vx+1, vy+1, vz, 0, 0),
			packet.BlockEntityData(vx+1, vy, vz, encodeNamedChestNBT(vx+1, vy, vz, title, true, vx, vz, true)),
			packet.BlockEntityData(vx, vy, vz, encodeNamedChestNBT(vx, vy, vz, title, true, vx+1, vz, false)),
		)
	} else {
		l.sendPackets(sess,
			packet.UpdateBlock(vx, vy, vz, IDChestBlock, 2),
			packet.UpdateBlock(vx, vy+1, vz, 0, 0),
			packet.BlockEntityData(vx, vy, vz, encodeNamedChestNBT(vx, vy, vz, title, false, 0, 0, false)),
		)
	}

	sendOpen := func() {
		if sess.isClosed() {
			return
		}
		sess.mu.Lock()
		stillSame := sess.virtualChest == vc
		sess.mu.Unlock()
		if !stillSame {
			return
		}
		l.sendPackets(sess,
			packet.ContainerOpen(winID, packet.ContainerTypeChest, openX, vy, vz),
			packet.ContainerContent(winID, sess.EntityID, contents),
		)
	}

	if l.conn == nil {
		sendOpen()
		return
	}
	time.AfterFunc(300*time.Millisecond, sendOpen)
}

func (l *Engine) handleVirtualChestSlot(sess *Session, windowID byte, stream *protocol.Reader) bool {
	now := time.Now()
	sess.mu.Lock()
	vc := sess.virtualChest
	if vc == nil || vc.windowID != windowID {
		sess.mu.Unlock()
		return false
	}
	slotsCopy := make([]item.Stack, len(vc.slots))
	copy(slotsCopy, vc.slots)
	allowTake := vc.allowTake
	cb := vc.onClick
	debounced := !allowTake && !sess.virtualChestLastClick.IsZero() && now.Sub(sess.virtualChestLastClick) < 200*time.Millisecond
	if !debounced {
		sess.virtualChestLastClick = now
	}
	sess.mu.Unlock()

	slot := stream.SignedVarInt()
	_ = stream.SignedVarInt()
	incoming := readSlot(stream)
	if stream.Err() != nil {
		return true
	}
	if debounced {
		l.sendPackets(sess, packet.ContainerContent(windowID, sess.EntityID, slotsCopy))
		l.sendInventoryContent(sess)
		return true
	}

	var clicked item.Stack
	if slot >= 0 && int(slot) < len(slotsCopy) {
		clicked = slotsCopy[slot]
	}

	if allowTake && slot >= 0 && int(slot) < len(slotsCopy) {
		if incoming.Empty() && !clicked.Empty() {
			sess.mu.Lock()
			if sess.virtualChest == vc {
				vc.slots[slot] = item.Stack{}
			}
			sess.mu.Unlock()
			l.addItemToInventory(sess, clicked)
			slotsCopy[slot] = item.Stack{}
		} else if !incoming.Empty() && validClientInventoryStack(incoming) {
			sess.mu.Lock()
			if sess.virtualChest == vc {
				vc.slots[slot] = incoming
			}
			sess.mu.Unlock()
			slotsCopy[slot] = incoming
		}
	}

	if slot >= 0 && int(slot) < len(slotsCopy) && cb != nil {
		func() {
			defer func() {
				if r := recover(); r != nil {
					logger.Warn("Recovered from panic in VirtualChest onClick: %v", r)
				}
			}()
			cb(slot, clicked)
		}()
	}

	sess.mu.Lock()
	stillOpen := sess.virtualChest == vc
	if stillOpen {
		slotsCopy = make([]item.Stack, len(vc.slots))
		copy(slotsCopy, vc.slots)
	}
	sess.mu.Unlock()

	if stillOpen {
		l.sendPackets(sess, packet.ContainerContent(windowID, sess.EntityID, slotsCopy))
		l.sendInventoryContent(sess)
	}
	return true
}

func (l *Engine) closeVirtualChest(sess *Session, sendClosePacket bool) bool {
	return l.closeVirtualChestWithDelay(sess, sendClosePacket, false)
}

func (l *Engine) closeVirtualChestWithDelay(sess *Session, sendClosePacket bool, delayClose bool) bool {
	if sess == nil {
		return false
	}
	sess.mu.Lock()
	vc := sess.virtualChest
	if vc == nil {
		sess.mu.Unlock()
		return false
	}
	sess.virtualChest = nil
	if !sess.chestOpen && !sess.furnaceOpen && !sess.extraOpen {
		sess.containerWindowID = 0
	}
	if sendClosePacket && delayClose && l.conn != nil {
		sess.virtualChestClosingUntil = time.Now().Add(250 * time.Millisecond)
	}
	sess.mu.Unlock()

	restoreBlocks := func() {
		if sess.isClosed() {
			return
		}
		if vc.worldName != "" && !strings.EqualFold(sess.WorldName(), vc.worldName) {
			return
		}
		sess.mu.Lock()
		replacedSame := sess.virtualChest != nil && sess.virtualChest.x == vc.x && sess.virtualChest.y == vc.y && sess.virtualChest.z == vc.z
		sess.mu.Unlock()
		if replacedSame {
			return
		}
		w := l.dropWorld(vc.worldName)
		realID := w.GetBlock(vc.x, vc.y, vc.z)
		realMeta := w.GetMeta(vc.x, vc.y, vc.z)
		aboveID := w.GetBlock(vc.x, vc.y+1, vc.z)
		aboveMeta := w.GetMeta(vc.x, vc.y+1, vc.z)
		pkts := [][]byte{
			packet.UpdateBlock(vc.x, vc.y, vc.z, realID, realMeta),
			packet.UpdateBlock(vc.x, vc.y+1, vc.z, aboveID, aboveMeta),
		}
		if vc.double {
			realID2 := w.GetBlock(vc.x+1, vc.y, vc.z)
			realMeta2 := w.GetMeta(vc.x+1, vc.y, vc.z)
			aboveID2 := w.GetBlock(vc.x+1, vc.y+1, vc.z)
			aboveMeta2 := w.GetMeta(vc.x+1, vc.y+1, vc.z)
			pkts = append(pkts,
				packet.UpdateBlock(vc.x+1, vc.y, vc.z, realID2, realMeta2),
				packet.UpdateBlock(vc.x+1, vc.y+1, vc.z, aboveID2, aboveMeta2),
			)
		}
		l.sendPackets(sess, pkts...)
	}

	if !sess.isClosed() {
		if sendClosePacket && delayClose && l.conn != nil {
			winID := vc.windowID
			time.AfterFunc(100*time.Millisecond, func() {
				if sess.isClosed() {
					return
				}
				l.sendPackets(sess, packet.ContainerClose(winID))
				l.sendInventoryContent(sess)
				time.AfterFunc(150*time.Millisecond, restoreBlocks)
			})
		} else {
			if sendClosePacket {
				l.sendPackets(sess, packet.ContainerClose(vc.windowID))
			}
			l.sendInventoryContent(sess)
			if l.conn == nil || !sendClosePacket {
				restoreBlocks()
			} else {
				time.AfterFunc(150*time.Millisecond, restoreBlocks)
			}
		}
	}

	if vc.onClose != nil {
		func() {
			defer func() {
				if r := recover(); r != nil {
					logger.Warn("Recovered from panic in VirtualChest onClose: %v", r)
				}
			}()
			vc.onClose()
		}()
	}
	return true
}

var _ = binary.LittleEndian
