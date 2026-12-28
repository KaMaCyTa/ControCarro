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
	"compress/zlib"
	cryptorand "crypto/rand"
	"encoding/binary"
	"fmt"
	"io"
	"math"
	"net"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"ControCarro/access"
	ccapi "ControCarro/api"
	"ControCarro/config"
	"ControCarro/entity"
	"ControCarro/item"
	"ControCarro/lang"
	"ControCarro/logger"
	"ControCarro/mobs"
	"ControCarro/network"
	"ControCarro/packet"
	"ControCarro/protocol"
	"ControCarro/raknet"
	"ControCarro/resources"
	"ControCarro/world"
)

const DebugPackets = false

const maxDecompressed = 2 * 1024 * 1024

const (
	sessionTimeout   = 10 * time.Second
	handshakeTimeout = 12 * time.Second

	chunkBytesPerFlush = 16 * 1024
	chunkFlushInterval = 20 * time.Millisecond
	udpSocketBuffer    = 4 * 1024 * 1024

	autosaveTicks = 1200
)

var MagicBytes = []byte{
	0x00, 0xff, 0xff, 0x00,
	0xfe, 0xfe, 0xfe, 0xfe,
	0xfd, 0xfd, 0xfd, 0xfd,
	0x12, 0x34, 0x56, 0x78,
}

type Engine struct {
	IP       string
	Port     int
	ServerID uint64

	conn          *net.UDPConn
	sessions      *sessionManager
	entities      *entity.Manager
	mobs          *mobs.World
	mobDeathsMu   sync.Mutex
	mobDeaths     []mobDeathPending
	startedAt     time.Time
	tickCounter   int64
	tpsHundredths int64
	tickMicros    int64
	apiRuntime    *ccapi.Runtime

	nextEID       int64
	running       int32
	closing       int32
	asyncDispatch int32
	inboundQueue  chan inboundGamePacket

	rtMu          sync.Mutex
	rt            *worldRuntime
	containerTxMu sync.Mutex

	rcon          *network.RCONServer
	query         network.QueryHandler
	timings       *timingsProfiler
	holograms     *hologramStore
	npcs          *npcStore
	resourcePacks *resources.Manager
	itemFrames    *itemFrameStore
	vehicles      *vehicleStore

	done     chan struct{}
	stopOnce sync.Once
	wg       sync.WaitGroup
}

type inboundGamePacket struct {
	sess *Session
	data []byte
}

func randomServerID() uint64 {
	var b [8]byte
	if _, err := cryptorand.Read(b[:]); err == nil {
		if id := binary.BigEndian.Uint64(b[:]); id != 0 {
			return id
		}
	}
	return uint64(time.Now().UnixNano()) | 1
}

func newEngine(ip string, port int) *Engine {
	l := &Engine{
		IP:            ip,
		Port:          port,
		ServerID:      randomServerID(),
		sessions:      newSessionManager(),
		entities:      entity.NewManager(400000),
		mobs:          mobs.NewWorld(),
		startedAt:     time.Now(),
		apiRuntime:    ccapi.NewRuntime(),
		rt:            newWorldRuntime(),
		timings:       newTimingsProfiler(),
		holograms:     newHologramStore(),
		npcs:          newNPCStore(),
		resourcePacks: resources.NewManager(),
		itemFrames:    newItemFrameStore(),
		vehicles:      newVehicleStore(),
		done:          make(chan struct{}),
	}
	for _, spec := range commandSpecs {
		names := append([]string{spec.Name}, spec.Aliases...)
		l.apiRuntime.Commands.Reserve(names...)
	}
	l.apiRuntime.Scheduler.SetPanicHandler(func(v interface{}) {
		logger.Warn("Recovered from panic in API scheduled task: %v", v)
	})
	l.apiRuntime.Events.SetPanicHandler(func(v interface{}) {
		logger.Warn("Recovered from panic in API event handler: %v", v)
	})
	l.apiRuntime.Server = apiServer{listener: l}
	return l
}

func (l *Engine) API() *ccapi.Runtime { return l.apiRuntime }

func (l *Engine) Listen() error {
	addr, err := net.ResolveUDPAddr("udp4", fmt.Sprintf("%s:%d", l.IP, l.Port))
	if err != nil {
		return fmt.Errorf("ошибка ResolveUDPAddr: %w", err)
	}

	conn, err := net.ListenUDP("udp4", addr)
	if err != nil {
		return fmt.Errorf("ошибка ListenUDP на %s: %w", addr.String(), err)
	}

	if err := conn.SetReadBuffer(udpSocketBuffer); err != nil {
		logger.Debug("Could not enlarge UDP read buffer: %v", err)
	}
	if err := conn.SetWriteBuffer(udpSocketBuffer); err != nil {
		logger.Debug("Could not enlarge UDP write buffer: %v", err)
	}

	l.conn = conn
	logger.Info("%s", lang.T("server.listening", addr.String()))

	for _, p := range item.ValidateRecipes() {
		logger.Warn("Recipe table: %s", p)
	}

	if err := loadConfiguredWorld(); err != nil {
		_ = conn.Close()
		l.conn = nil
		return err
	}

	if err := l.loadMobs(); err != nil {
		_ = conn.Close()
		l.conn = nil
		return fmt.Errorf("failed to load mobs: %w", err)
	}
	if err := l.loadGameRules(); err != nil {
		logger.Warn("Failed to load gamerules: %v", err)
	}
	l.loadResourcePacks()
	l.inboundQueue = make(chan inboundGamePacket, 4096)
	atomic.StoreInt32(&l.asyncDispatch, 1)
	atomic.StoreInt32(&l.running, 1)

	if config.Core.Settings.EnableQuery {
		logger.Info("%s", lang.T("server.query_enabled", l.Port))
	}
	if config.Properties.EnableRCON {
		rconAddr := fmt.Sprintf("%s:%d", l.IP, config.Properties.RCONPort)
		rconSrv, err := network.NewRCONServer(rconAddr, config.Properties.RCONPassword, l.executeRCONCommand)
		if err != nil {
			logger.Warn("Failed to start RCON on %s: %v", rconAddr, err)
		} else {
			l.rcon = rconSrv
		}
	}

	l.wg.Add(3)

	go l.readLoop()
	go l.tickLoop()
	go l.chunkLoop()
	go l.handleConsole()

	return nil
}

func (l *Engine) LogStartupDone() {
	logger.Info("%s", lang.T("server.done", time.Since(l.startedAt).Seconds()))
}

func (l *Engine) Stopped() <-chan struct{} {
	return l.done
}

func (l *Engine) Close() {
	l.stopOnce.Do(func() {
		atomic.StoreInt32(&l.closing, 1)
		atomic.StoreInt32(&l.running, 0)

		if l.sessions != nil {
			for _, s := range l.sessions.all() {
				if s == nil || s.isClosed() {
					continue
				}
				if s.State() == StateSpawned {
					l.returnAnvilInputs(s)
					l.returnEnchantInputs(s)
					l.returnFloating(s)
					l.savePlayer(s)
				}
				s.clearOpenChest()
				s.clearOpenFurnace()
				s.clearOpenExtra()
				l.closeVirtualChest(s, false)
				shutdownMsg := config.Core.Messages.Shutdown
				if shutdownMsg == "" {
					shutdownMsg = lang.T("kick.default_reason")
				}
				l.sendPackets(s, packet.Disconnect(shutdownMsg))
				s.markClosed()
			}
		}

		if err := l.saveMobs(); err != nil {
			logger.Warn("Failed to save mobs: %v", err)
		}
		if err := l.saveGameRules(); err != nil {
			logger.Warn("Failed to save gamerules: %v", err)
		}
		if err := world.Default.Save(worldDirPath()); err != nil {
			logger.Warn("Failed to save world: %v", err)
		} else {
			logger.Info("%s", lang.T("server.world_saved", world.Default.DirtyCount()))
		}
		if err := world.Worlds.SaveAll(); err != nil {
			logger.Warn("Failed to save secondary worlds: %v", err)
		}

		if l.conn != nil {
			time.Sleep(150 * time.Millisecond)
		}

		if l.rcon != nil {
			l.rcon.Close()
		}

		close(l.done)

		if l.conn != nil {
			_ = l.conn.Close()
		}
	})
}

func (l *Engine) Wait() {
	l.wg.Wait()
}

func (l *Engine) write(data []byte, addr *net.UDPAddr) {
	if l.conn == nil || len(data) == 0 {
		return
	}

	_, _ = l.conn.WriteToUDP(data, addr)
}

func (l *Engine) readLoop() {
	defer l.wg.Done()

	buf := make([]byte, 4096)

	for {
		select {
		case <-l.done:
			return
		default:
		}

		_ = l.conn.SetReadDeadline(time.Now().Add(time.Second))

		n, addr, err := l.conn.ReadFromUDP(buf)
		if err != nil {
			if ne, ok := err.(net.Error); ok && ne.Timeout() {
				continue
			}

			if atomic.LoadInt32(&l.running) == 0 {
				return
			}

			logger.Error("UDP read error: %v", err)

			continue
		}

		if n <= 0 {
			continue
		}

		pk := make([]byte, n)
		copy(pk, buf[:n])

		l.safeRoute(pk, addr)
	}
}

func (l *Engine) safeRoute(pk []byte, addr *net.UDPAddr) {
	defer func() {
		if r := recover(); r != nil {
			logger.Warn("Recovered from panic while parsing packet from %s: %v", addr.String(), r)
		}
	}()

	l.routePacket(pk, addr)
}

func (l *Engine) routePacket(pk []byte, addr *net.UDPAddr) {
	if len(pk) == 0 || atomic.LoadInt32(&l.closing) != 0 {
		return
	}
	if len(pk) >= 2 && pk[0] == 0xFE && pk[1] == 0xFD {
		if resp := l.query.HandlePacket(pk, addr, l.querySnapshot); len(resp) > 0 {
			l.write(resp, addr)
		}
		return
	}
	id := pk[0]

	if id&0x80 != 0 {
		sess := l.sessions.get(addr.String())
		if sess == nil || sess.isClosed() {
			return
		}

		sess.touch()

		switch {
		case id&0x40 != 0:
			sess.Conn.HandleAck(pk)
		case id&0x20 != 0:
			sess.Conn.HandleNack(pk)
		default:
			for _, payload := range sess.Conn.HandleDatagram(pk) {
				l.handleConnectedPacket(sess, payload)
			}
		}

		return
	}

	switch id {
	case 0x01, 0x02:
		l.handleUnconnectedPing(pk, addr)
	case 0x05:
		l.handleOpen1(pk, addr)
	case 0x07:
		l.handleOpen2(pk, addr)
	}
}

func (l *Engine) handleConnectedPacket(sess *Session, payload []byte) {
	if len(payload) == 0 {
		return
	}
	switch payload[0] {
	case 0x00:
		if len(payload) >= 9 {
			l.sendConnectedPong(sess, payload[1:9])
		}

	case 0x03:

	case 0x09:
		l.sendAccept(sess, payload)

	case 0x13:
		if sess.State() == StateConnecting {
			sess.setState(StateConnected)
		}

	case 0x15:
		l.closeSession(sess, lang.T("reason.quit"))

	case 0xfe:
		l.processGame(sess, payload[1:])
	}
}

func (l *Engine) handleUnconnectedPing(data []byte, addr *net.UDPAddr) {
	if len(data) < 9 {
		return
	}

	b := new(bytes.Buffer)

	b.WriteByte(0x1c)
	b.Write(data[1:9])

	g := make([]byte, 8)
	binary.BigEndian.PutUint64(g, l.ServerID)

	b.Write(g)
	b.Write(MagicBytes)

	s := []byte(fmt.Sprintf(
		"MCPE;%s;113;1.1.5;%d;%d;%d;%s;Survival",
		config.Properties.Motd,
		l.sessions.onlineCount(),
		config.Properties.MaxPlayers,
		l.ServerID,
		config.Properties.LevelName,
	))

	_ = binary.Write(b, binary.BigEndian, uint16(len(s)))
	b.Write(s)

	l.write(b.Bytes(), addr)
}

func (l *Engine) handleOpen1(d []byte, a *net.UDPAddr) {
	if len(d) < 18 || d[0] != 0x05 || !bytes.Equal(d[1:17], MagicBytes) {
		return
	}
	mtu := len(d) + 28
	if mtu < 576 {
		mtu = 576
	}
	maxMTU := config.Core.Network.MaxMTU
	if maxMTU < 576 || maxMTU > 1492 {
		maxMTU = 1492
	}
	if mtu > maxMTU {
		mtu = maxMTU
	}

	b := new(bytes.Buffer)

	b.WriteByte(0x06)
	b.Write(MagicBytes)

	g := make([]byte, 8)
	binary.BigEndian.PutUint64(g, l.ServerID)

	b.Write(g)
	b.WriteByte(0x00)

	_ = binary.Write(b, binary.BigEndian, uint16(mtu))

	l.write(b.Bytes(), a)
}

func requestedRakNetMTU(d []byte) (int, bool) {
	if len(d) < 34 || d[0] != 0x07 || !bytes.Equal(d[1:17], MagicBytes) {
		return 0, false
	}
	if d[17] != 4 {
		return 0, false
	}
	mtu := int(binary.BigEndian.Uint16(d[24:26]))
	if mtu < 576 {
		return 0, false
	}
	maxMTU := config.Core.Network.MaxMTU
	if maxMTU < 576 || maxMTU > 1492 {
		maxMTU = 1492
	}
	if mtu > maxMTU {
		mtu = maxMTU
	}
	return mtu, true
}

func (l *Engine) handleOpen2(d []byte, a *net.UDPAddr) {
	mtu, valid := requestedRakNetMTU(d)
	if !valid {
		return
	}
	key := a.String()

	if old := l.sessions.get(key); old != nil {

		if old.idleFor(time.Now()) > handshakeTimeout && old.State() != StateSpawned {
			l.closeSession(old, lang.T("reason.expired_handshake"))
		} else {
			old.touch()
		}
	}
	if l.sessions.get(key) == nil {
		if l.sessions.count() >= config.Properties.MaxPlayers {
			l.sendNoFreeConnections(a)
			logger.Info("Refused %s: server is full", key)

			return
		}
		if maxPerIP := config.Core.Settings.MaxSessionsPerIP; maxPerIP > 0 && a.IP != nil {
			ipStr := a.IP.String()
			sameIP := 0
			for _, existing := range l.sessions.all() {
				if existing != nil && !existing.isClosed() && existing.IP() == ipStr {
					sameIP++
				}
			}
			if sameIP >= maxPerIP {
				l.sendNoFreeConnections(a)
				logger.Info("Refused %s: too many connections from IP %s (%d/%d)", key, ipStr, sameIP, maxPerIP)
				return
			}
		}

		conn := raknet.NewConnWithMTU(a, l.write, mtu)

		sess := NewSession(
			conn,
			atomic.AddInt64(&l.nextEID, 1),
			int32(config.Properties.GameMode),
			int32(config.Properties.ViewDistance),
		)

		l.sessions.add(sess)
		l.entities.RegisterFixed(entity.Entity{ID: int32(sess.EntityID), Kind: entity.KindPlayer, Position: entity.Vec3{X: SpawnX, Y: spawnY(), Z: SpawnZ}})

		logger.Debug("Connection opened %s (eid=%d)", key, sess.EntityID)
	}

	b := new(bytes.Buffer)

	b.WriteByte(0x08)
	b.Write(MagicBytes)

	g := make([]byte, 8)
	binary.BigEndian.PutUint64(g, l.ServerID)

	b.Write(g)

	b.WriteByte(0x04)
	b.Write(a.IP.To4())

	_ = binary.Write(b, binary.BigEndian, uint16(a.Port))
	_ = binary.Write(b, binary.BigEndian, uint16(mtu))

	b.WriteByte(0x00)

	l.write(b.Bytes(), a)
}

func (l *Engine) sendNoFreeConnections(a *net.UDPAddr) {
	b := new(bytes.Buffer)

	b.WriteByte(0x14)
	b.Write(MagicBytes)

	g := make([]byte, 8)
	binary.BigEndian.PutUint64(g, l.ServerID)

	b.Write(g)

	l.write(b.Bytes(), a)
}

func (l *Engine) sendConnectedPing(sess *Session) {
	if sess == nil || sess.Conn == nil || sess.isClosed() {
		return
	}
	p := make([]byte, 9)
	p[0] = 0x00
	binary.BigEndian.PutUint64(p[1:9], uint64(time.Now().UnixNano()/int64(time.Millisecond)))
	sess.Conn.SendUnreliable(p)
}

func (l *Engine) sendConnectedPong(sess *Session, pingTime []byte) {
	p := make([]byte, 17)

	p[0] = 0x03
	copy(p[1:9], pingTime)

	binary.BigEndian.PutUint64(p[9:17], uint64(time.Now().UnixNano()/int64(time.Millisecond)))

	sess.Conn.SendUnreliable(p)
}

func (l *Engine) sendAccept(sess *Session, request []byte) {
	if len(request) < 18 || !sess.markAcceptSent() {
		return
	}
	addr := sess.Conn.Addr()

	p := new(bytes.Buffer)

	p.WriteByte(0x10)
	p.WriteByte(0x04)
	p.Write(addr.IP.To4())

	_ = binary.Write(p, binary.BigEndian, uint16(addr.Port))
	_ = binary.Write(p, binary.BigEndian, uint16(0))

	for i := 0; i < 20; i++ {
		p.WriteByte(0x04)
		p.Write([]byte{0, 0, 0, 0})
		_ = binary.Write(p, binary.BigEndian, uint16(0))
	}

	var pingTime uint64
	if len(request) >= 17 {
		pingTime = binary.BigEndian.Uint64(request[9:17])
	}
	_ = binary.Write(p, binary.BigEndian, pingTime)
	_ = binary.Write(p, binary.BigEndian, uint64(time.Now().UnixMilli()))

	sess.Conn.Send(p.Bytes())
}

func (l *Engine) processGame(sess *Session, payload []byte) {
	z, err := zlib.NewReader(bytes.NewReader(payload))
	if err != nil {
		return
	}

	defer z.Close()

	dec, err := io.ReadAll(io.LimitReader(z, maxDecompressed))
	if err != nil && len(dec) == 0 {
		return
	}

	if len(dec) >= maxDecompressed {
		logger.Warn("Oversized batch from %s, truncated", sess.Key)
	}

	stream := protocol.NewReader(dec)

	for stream.Remaining() > 0 {
		length := stream.VarInt()
		if stream.Err() != nil || length == 0 || uint32(stream.Remaining()) < length {
			break
		}

		packetData := stream.Bytes(int(length))
		if stream.Err() != nil || len(packetData) == 0 {
			break
		}

		if atomic.LoadInt32(&l.asyncDispatch) != 0 && l.inboundQueue != nil {
			cp := append([]byte(nil), packetData...)
			select {
			case l.inboundQueue <- inboundGamePacket{sess: sess, data: cp}:
			default:
				logger.Warn("Inbound game packet queue full; dropping packet 0x%02x from %s", cp[0], sess.Key)
			}
			continue
		}

		l.handleGamePacket(sess, packetData)
	}
}

func (l *Engine) safeHandleGamePacket(sess *Session, packetData []byte) {
	if sess == nil || sess.isClosed() || atomic.LoadInt32(&l.closing) != 0 {
		return
	}
	defer func() {
		if r := recover(); r != nil {
			logger.Warn("Recovered from panic handling game packet 0x%02x from %s: %v", packetData[0], sess.Key, r)
		}
	}()
	l.handleGamePacket(sess, packetData)
}

func (l *Engine) handleGamePacket(sess *Session, packetData []byte) {
	if sess == nil || sess.isClosed() || len(packetData) == 0 {
		return
	}
	gameID := packetData[0]

	if DebugPackets {
		logger.Debug("Game packet id=0x%02x len=%d", gameID, len(packetData))
	}

	switch gameID {
	case 0x01:
		if sess.LoggedIn() || sess.State() == StateSpawned {
			logger.Debug("Ignored duplicate login packet from %s", sess.Name())
			return
		}
		l.handleLogin(sess, packetData)
		return

	case 0x08:
		if !sess.LoggedIn() && sess.State() != StateSpawned {
			return
		}
		l.handleResourcePackClientResponse(sess, packetData)
		return

	case packet.IDResourcePackChunkRequest:
		if !sess.LoggedIn() && sess.State() != StateSpawned {
			return
		}
		l.handleResourcePackChunkRequest(sess, packetData)
		return

	case 0x45:
		if !sess.LoggedIn() && sess.State() != StateSpawned {
			return
		}
		l.handleChunkRadiusRequest(sess, packetData)
		return

	case 0x13:
		if !sess.LoggedIn() && sess.State() != StateSpawned {
			return
		}
		l.handleMovePlayer(sess, packetData)
		return
	}

	if sess.State() != StateSpawned {
		logger.Debug("Dropped pre-spawn game packet 0x%02x from %s", gameID, sess.Key)
		return
	}

	switch gameID {
	case 0x15:
		l.handleRemoveBlock(sess, packetData)

	case 0x24:
		l.handlePlayerAction(sess, packetData)

	case 0x3e:
		l.handleGameTypeRequest(sess)

	case 0x2d:
		l.respawnPlayer(sess)

	case 0x1f:
		l.handleMobEquipment(sess, packetData)

	case 0x21:
		l.handleInteract(sess, packetData)

	case 0x2c:
		l.handleAnimate(sess, packetData)

	case 0x2e:
		l.handleDropItem(sess, packetData)

	case 0x1c:
		l.handleEntityEvent(sess, packetData)

	case 0x36:
		l.handleCraftingEvent(sess, packetData)

	case 0x38:
		l.handleBlockEntityData(sess, packetData)

	case 0x31:
		l.handleContainerClose(sess, packetData)

	case 0x32:
		l.handleContainerSetSlot(sess, packetData)

	case 0x23:
		l.handleUseItem(sess, packetData)

	case 0x09:
		l.handleChat(sess, packetData)

	case 0x39:
		l.handlePlayerInput(sess, packetData)

	case 0x47:
		l.handleItemFrameDropItem(sess, packetData)

	case 0x4f:
		l.handleCommandPacket(sess, packetData)
	}
}

const mcpeProtocol = int32(113)

func (l *Engine) handleLogin(sess *Session, packetData []byte) {
	if sess == nil || !sess.beginLogin() {
		return
	}
	login, err := network.ParseLoginPacket(packetData)
	if err != nil {
		logger.Warn("Invalid login packet from %s: %v", sess.Key, err)
		l.sendPackets(sess, packet.Disconnect(lang.T("kick.invalid_login")))
		l.closeSession(sess, lang.T("reason.invalid_login"))
		return
	}

	if login.Protocol != mcpeProtocol {
		status := int32(2)
		message := config.Core.Messages.OutdatedClient
		if message == "" {
			message = "§cMinecraft PE 1.1.0 - 1.1.7 (protocol 113)."
		}
		if login.Protocol < mcpeProtocol {
			status = 1
		}

		logger.Info("Refused %s: protocol %d, expected %d", sess.Key, login.Protocol, mcpeProtocol)
		l.sendPackets(sess, packet.PlayStatus(status), packet.Disconnect(message))
		l.closeSession(sess, lang.T("reason.bad_protocol"))
		return
	}

	if login.Edition != 0 {
		logger.Info("Refused %s: unsupported game edition %d", sess.Key, login.Edition)
		l.sendPackets(sess, packet.Disconnect(lang.T("kick.unsupported_edition")))
		l.closeSession(sess, lang.T("reason.bad_edition"))
		return
	}

	if config.Properties.OnlineMode && !login.XboxAuthenticated {
		reason := "Xbox Live chain validation failed"
		if login.AuthError != nil {
			reason = login.AuthError.Error()
		}
		logger.Info("Refused %s: Xbox authentication failed (%s): %s", login.Name, sess.Key, reason)
		l.sendPackets(sess, packet.Disconnect(lang.T("kick.xbox_required")))
		l.closeSession(sess, "Xbox Live authentication failed")
		return
	}

	rawName := login.Name

	if ipBan, banned := access.BannedIPs.Check(sess.IP()); banned {
		logger.Info("Refused %s: IP %s banned (%s)", rawName, sess.IP(), sess.Key)
		l.sendPackets(sess, packet.Disconnect(formatBanKickMessage(ipBan, true)))
		l.closeSession(sess, lang.T("reason.ban"))
		return
	}

	if banEntry, banned := access.Banned.Check(rawName); banned {
		logger.Info("Refused %s: banned (%s)", rawName, sess.Key)

		l.sendPackets(sess, packet.Disconnect(formatBanKickMessage(banEntry, false)))
		l.closeSession(sess, lang.T("reason.ban"))

		return
	}

	if l.apiRuntime != nil {
		preEv := &ccapi.PlayerPreLoginEvent{
			Name: rawName,
			IP:   sess.IP(),
		}
		l.apiRuntime.Events.EmitPlayerPreLogin(preEv)
		if preEv.Cancelled() {
			msg := preEv.KickMessage
			if msg == "" {
				msg = lang.T("kick.default_reason")
			}
			l.sendPackets(sess, packet.Disconnect(msg))
			l.closeSession(sess, "plugin prelogin reject")
			return
		}
	}

	if config.Properties.Whitelist && !access.Whitelist.Has(rawName) {
		logger.Info("Refused %s: not whitelisted (%s)", rawName, sess.Key)

		wlMsg := config.Core.Messages.Whitelist
		if wlMsg == "" {
			wlMsg = "§cWhitelist enabled."
		}
		l.sendPackets(sess, packet.Disconnect(wlMsg))
		l.closeSession(sess, lang.T("reason.not_whitelisted"))

		return
	}

	if l.sessions.onlineCount() >= config.Properties.MaxPlayers {
		fullMsg := config.Core.Messages.ServerFull
		if fullMsg == "" {
			fullMsg = "§cServer is full."
		}
		logger.Info("Refused %s: server is full (%s)", rawName, sess.Key)
		l.sendPackets(sess, packet.Disconnect(fullMsg))
		l.closeSession(sess, "server full")
		return
	}

	if existing := l.sessions.byName(rawName); existing != nil && existing != sess && !existing.isClosed() {
		if existing.IP() == sess.IP() || existing.idleFor(time.Now()) >= 3*time.Second || (existing.Conn != nil && existing.Conn.Dead()) {
			l.closeSession(existing, lang.T("reason.timeout"))
		}
	}
	if !l.sessions.claimName(sess, rawName) {
		logger.Info("Refused duplicate nickname %q (%s)", rawName, sess.Key)
		l.sendPackets(sess, packet.Disconnect(lang.T("kick.duplicate_nick")))
		l.closeSession(sess, lang.T("reason.nick_taken"))
		return
	}
	name := rawName

	sess.setIdentity(rawName, login.XboxAuthenticated)
	sess.setXUID(login.XUID)
	sess.setProfile(login.UUID, login.SkinID, login.SkinData)
	clientVer := strings.TrimSpace(login.GameVersion)
	if clientVer == "" {
		clientVer = "1.1.x"
	}
	sess.mu.Lock()
	sess.clientProtocol = login.Protocol
	sess.clientVersion = clientVer
	sess.mu.Unlock()

	isNewProfile := restorePlayerFromDisk(sess, rawName)
	if config.Core.Settings.ForceGameMode {
		sess.setGameMode(int32(config.Properties.GameMode))
	}

	if isNewProfile {
		logger.Info("%s", lang.T("player.profile_new", name, sess.Key, login.Protocol, clientVer))
	} else {
		logger.Info("%s", lang.T("player.connecting", name, sess.Key, login.Protocol, clientVer))
	}

	l.sendPackets(
		sess,
		packet.PlayStatus(0),
		l.resourcePacksInfoPacket(),
	)
}

func (l *Engine) handleChunkRadiusRequest(sess *Session, packetData []byte) {
	requested := int32(config.Properties.ViewDistance)

	if len(packetData) > 1 {
		stream := protocol.NewReader(packetData[1:])

		if v := stream.SignedVarInt(); stream.Err() == nil && v > 0 {
			if v < requested {
				requested = v
			}
		} else if stream.Err() != nil {
			return
		}
	}

	if requested < 2 {
		requested = 2
	}

	sess.setViewDistance(requested)

	clientRadius := requested + 2
	if clientRadius > 12 {
		clientRadius = 12
	}

	rad := new(bytes.Buffer)

	rad.WriteByte(0x46)
	protocol.WriteSignedVarInt(rad, clientRadius)

	l.sendPackets(sess, rad.Bytes())

	if !sess.beginSpawn() {
		x, _, z := sess.Position()
		l.queueChunks(sess, chunkCoord(x), chunkCoord(z), requested)
		return
	}

	go l.spawnSequence(sess, requested)
}

func (l *Engine) spawnSequence(sess *Session, radius int32) {
	defer func() {
		if r := recover(); r != nil {
			logger.Warn("Recovered from panic during spawn of %s: %v", sess.Key, r)
		}
	}()

	x, _, z := sess.Position()

	l.queueChunks(sess, chunkCoord(x), chunkCoord(z), radius)

	spawnBudget := chunkBytesPerFlush * 4
	if config.Core.Network.SpawnThreshold > 16 {
		spawnBudget = chunkBytesPerFlush * (config.Core.Network.SpawnThreshold / 4)
	}
	l.flushChunkQueue(sess, spawnBudget)

	l.sendPackets(sess, packet.AdventureSettings(sess.GameMode(), isAdmin(sess)))
	if sess.GameMode() == 3 {
		l.syncSpectatorFlight(sess)
	}

	if SendEntityData {
		l.sendPackets(sess, packet.SetEntityDataWithName(sess.EntityID, sess.Name()))
	}

	time.Sleep(120 * time.Millisecond)
	if sess.isClosed() {
		return
	}
	l.sendPackets(sess, packet.PlayStatus(3))

	sess.setState(StateSpawned)

	time.Sleep(400 * time.Millisecond)

	if sess.isClosed() {
		return
	}

	l.sendPackets(sess, l.buildAvailableCommands(sess))

	l.sendPackets(sess, packet.CraftingData(item.Recipes()))

	if sess.GameMode() == 1 {
		l.sendCreativeInventory(sess)
	}

	l.sendInventoryContent(sess)
	l.sendPackets(sess, l.heldEquipmentPacket(sess))
	l.sendOffhandContent(sess)
	l.sendExistingDrops(sess)
	l.sendExistingXPOrbs(sess)
	l.sendExistingMobs(sess)
	l.sendExistingHolograms(sess)
	l.sendExistingNPCs(sess)
	l.sendExistingVehicles(sess)
	l.sendActiveEffects(sess)
	l.syncGameRulesTo(sess)
	l.syncWeatherTo(sess)

	time.Sleep(100 * time.Millisecond)
	if sess.isClosed() {
		return
	}

	px, py, pz := sess.Position()
	logger.Info("%s", lang.T("player.logged_in", sess.Name(), sess.Key, sess.EntityID, sess.WorldName(), px, py, pz))

	if l.apiRuntime != nil {
		l.apiRuntime.Events.EmitPlayerJoin(&ccapi.PlayerJoinEvent{Player: apiPlayer{listener: l, sess: sess}})
	}

	if joinMsg := config.Core.Messages.Join; joinMsg != "" {
		formatted := lang.FormatPlayer(joinMsg, sess.Name())
		logger.Info("%s", formatted)
		l.broadcast(packet.RawText(formatted))
	}

	if EnablePlayerEntities {
		l.announceJoin(sess)
	}
}

func (l *Engine) executeRCONCommand(source, cmd string) string {
	var lines []string
	var mu sync.Mutex
	l.executeCommandWithReply(source, nil, cmd, func(text string) {
		clean := stripColors(text)
		mu.Lock()
		lines = append(lines, clean)
		mu.Unlock()
	})
	mu.Lock()
	defer mu.Unlock()
	return strings.Join(lines, "\n")
}

func (l *Engine) querySnapshot() network.QuerySnapshot {
	pluginsField := ""
	if config.Core.Settings.QueryPlugins {
		engine := "ControCarro " + config.Version
		pluginsField = engine
		if l.apiRuntime != nil && l.apiRuntime.Plugins != nil {
			list := l.apiRuntime.Plugins.List()
			enabled := make([]string, 0, len(list))
			for _, p := range list {
				if !p.Enabled {
					continue
				}
				if p.Version != "" {
					enabled = append(enabled, p.Name+" "+p.Version)
				} else {
					enabled = append(enabled, p.Name)
				}
			}
			if len(enabled) > 0 {
				pluginsField = engine + ": " + strings.Join(enabled, "; ")
			}
		}
	}
	var names []string
	for _, s := range l.sessions.all() {
		if s != nil && !s.isClosed() && s.State() == StateSpawned && s.Name() != "" {
			names = append(names, s.Name())
		}
	}
	return network.QuerySnapshot{
		HostIP:       l.IP,
		HostPort:     l.Port,
		OnlineCount:  l.sessions.onlineCount(),
		Players:      names,
		PluginsField: pluginsField,
	}
}

func (l *Engine) sendPackets(sess *Session, packets ...[]byte) {
	if sess == nil || sess.Conn == nil || len(packets) == 0 {
		return
	}
	sess.Conn.Send(packet.Batch(packets))
}

func (l *Engine) broadcast(packets ...[]byte) {
	if l.sessions == nil || len(packets) == 0 {
		return
	}
	sessions := l.sessions.all()
	if len(sessions) == 0 {
		return
	}
	batch := packet.Batch(packets)
	for _, s := range sessions {
		if s == nil || s.Conn == nil || s.isClosed() || s.State() != StateSpawned {
			continue
		}
		s.Conn.Send(batch)
	}
}

func (l *Engine) broadcastExcept(except *Session, packets ...[]byte) {
	batch := packet.Batch(packets)
	for _, s := range l.sessions.all() {
		if s == except || s == nil || s.Conn == nil || s.isClosed() || s.State() != StateSpawned {
			continue
		}
		s.Conn.Send(batch)
	}
}

func (l *Engine) broadcastNear(x, z, radius float32, packets ...[]byte) {
	l.broadcastInWorldNear(world.Default, x, z, radius, packets...)
}

func (l *Engine) closeSession(sess *Session, reason string) {
	if !sess.markClosed() {
		return
	}

	if sess.State() == StateSpawned {

		l.returnAnvilInputs(sess)
		l.returnEnchantInputs(sess)
		l.dismountSessionVehicle(sess, false)
		l.closeVirtualChest(sess, false)
		l.returnFloating(sess)
		l.savePlayer(sess)
	}

	if x, y, z, chest := sess.OpenChest(); chest {
		sess.clearOpenChest()
		if l.chestViewerCount(x, y, z, nil) == 0 {
			l.broadcastChestLid(x, y, z, false)
		}
	}
	sess.clearOpenFurnace()
	if ax, ay, az, aid, ok := sess.OpenExtra(); ok {
		if aid == world.BlockEnderChest && l.enderViewers(ax, ay, az, sess) == 0 {
			l.broadcast(enderChestLidPacket(ax, ay, az, false), enderChestSoundPacket(ax, ay, az, false))
		}
		sess.clearOpenExtra()
	}
	l.sessions.remove(sess)
	if l.entities != nil {
		_, _ = l.entities.Remove(int32(sess.EntityID))
	}

	name := sess.Name()
	if sess.State() != StateSpawned && sess.Conn != nil {
		stats := sess.Conn.StatsForDiagnostics()
		logger.Info("RakNet handshake %s ended: stage=%d received=%d missing=%d awaiting_ack=%d ordered_waiting=%d splits=%d",
			sess.Key, sess.State(), stats.LastReceivedSequence, stats.MissingDatagrams,
			stats.UnackedDatagrams, stats.OrderedWaiting, stats.RequeuedSplits)
	}

	logger.Info("%s", lang.T("player.logged_out", name, sess.Key, reason))

	if sess.State() == StateSpawned {
		if l.apiRuntime != nil {
			l.apiRuntime.Events.EmitPlayerQuit(&ccapi.PlayerQuitEvent{
				Player: apiPlayer{listener: l, sess: sess},
				Reason: reason,
			})
		}
		if quitMsg := config.Core.Messages.Quit; quitMsg != "" {
			formatted := lang.FormatPlayer(quitMsg, name)
			logger.Info("%s", formatted)
			l.broadcast(packet.RawText(formatted))
		}
	}

	if EnablePlayerEntities && sess.State() == StateSpawned {
		l.announceQuit(sess)
	}
}

func (l *Engine) tickLoop() {
	defer l.wg.Done()

	ticker := time.NewTicker(50 * time.Millisecond)
	defer ticker.Stop()

	tick := int64(0)
	lastSample := time.Now()

	drainInbound := func(max int) {
		if l.inboundQueue == nil {
			return
		}
		for i := 0; i < max; i++ {
			select {
			case pkt := <-l.inboundQueue:
				l.safeHandleGamePacket(pkt.sess, pkt.data)
			default:
				return
			}
		}
	}

	for {
		select {
		case <-l.done:
			return
		case pkt := <-l.inboundQueue:
			l.safeHandleGamePacket(pkt.sess, pkt.data)
		case now := <-ticker.C:
			drainInbound(256)
			if atomic.LoadInt32(&l.closing) != 0 {
				return
			}
			tick++
			atomic.StoreInt64(&l.tickCounter, tick)
			started := time.Now()
			l.safeTick(tick, now)
			elapsed := time.Since(started)
			atomic.StoreInt64(&l.tickMicros, elapsed.Microseconds())
			l.timings.recordTick(elapsed)
			if tick%20 == 0 {
				seconds := time.Since(lastSample).Seconds()
				if seconds > 0 {
					atomic.StoreInt64(&l.tpsHundredths, int64(math.Min(20, 20/seconds)*100))
				}
				lastSample = time.Now()
			}
		}
	}
}

func (l *Engine) chunkLoop() {
	defer l.wg.Done()

	ticker := time.NewTicker(chunkFlushInterval)
	defer ticker.Stop()

	for {
		select {
		case <-l.done:
			return
		case <-ticker.C:
			l.safeChunkFlush()
		}
	}
}

func (l *Engine) safeChunkFlush() {
	defer func() {
		if r := recover(); r != nil {
			logger.Warn("Recovered from panic while sending chunks: %v", r)
		}
	}()

	for _, s := range l.sessions.all() {
		if s.isClosed() {
			continue
		}

		l.flushChunkQueue(s, chunkBytesPerFlush)
		l.syncVisibleMobs(s)
	}
}

func (l *Engine) safeTick(tick int64, now time.Time) {
	defer func() {
		if r := recover(); r != nil {
			logger.Warn("Recovered from panic in server tick: %v", r)
		}
	}()

	if err := world.Default.StorageError(); err != nil {
		logger.Error("World storage damaged: %v. Shutting down to prevent further data loss", err)
		l.Close()
		return
	}
	sessions := l.sessions.all()
	l.tickMissedSwingSounds(sessions, now)

	if l.apiRuntime != nil {
		t0 := time.Now()
		l.apiRuntime.Scheduler.Tick()
		l.timings.recordSection("plugins", time.Since(t0))
	}

	for _, s := range sessions {
		if s.isClosed() {
			continue
		}

		s.Conn.FlushAcks()
		s.Conn.ResendLost(now)

		_ = s.refillMovementBudget()
	}

	if len(sessions) > 0 {
		l.updateDropPhysics(tick)
		l.updateXPOrbs(now)
		l.updateFallingBlocks()
		l.updateProjectiles()
		l.tickTNT()
		tMobs := time.Now()
		l.tickMobs(tick)
		l.tickSpawners(tick, sessions)
		l.timings.recordSection("mobs", time.Since(tMobs))
		l.flushMobRemovals(now)
		if tick%4 == 0 {
			l.tickNPCs(sessions)
		}
		l.tickPortals(sessions, now)
	}

	scheduled := world.Default.AdvanceTick(1024)

	l.tickWorldTime(tick)
	if config.Core.World.Weather {
		l.tickWeather(tick)
	}
	l.tickHunger(tick)
	l.tickEffects()
	l.tickBurning()
	l.tickFurnaces()
	l.tickAdvancedContainers(tick)
	l.tickBlockReleases(scheduled)
	if config.Core.World.Redstone {
		l.tickRedstone(scheduled)
		l.tickPressurePlates(sessions)
	}
	l.tickFluids(scheduled)
	l.tickFireBlocks(scheduled)
	l.tickFarming(sessions)
	l.tickCauldrons(tick)

	if tick%5 == 0 {
		for _, s := range sessions {
			if !s.isClosed() {
				l.settleFloating(s, now)
			}
		}
	}

	if tick%4 == 0 {
		for _, s := range sessions {
			if s.State() == StateSpawned && !s.isClosed() {
				l.checkPickupDrops(s)
			}
		}
	}

	if tick%10 == 5 {
		for _, s := range sessions {
			if s.State() == StateSpawned && !s.isClosed() {
				l.checkBreathing(s)
				l.checkEnvironmentalHazards(s)
			}
		}
	}

	if tick%20 == 0 {
		for _, s := range sessions {
			l.refreshNearbyChunks(s)
		}
	}

	if tick%20 == 0 {
		for _, s := range sessions {
			s.gcSplits(now)

			timeout := sessionTimeout
			if sec := config.Core.Network.SessionTimeout; sec > 0 {
				timeout = time.Duration(sec) * time.Second
			}
			if s.State() != StateSpawned {
				timeout = handshakeTimeout
			}
			if (s.Conn != nil && s.Conn.Dead()) || s.idleFor(now) > timeout {
				l.closeSession(s, lang.T("reason.timeout"))
			} else if s.State() == StateSpawned && s.idleFor(now) >= 3*time.Second {
				l.sendConnectedPing(s)
			}
		}

		l.despawnOldDrops()
		l.gcFallingBlocks(now)
		l.gcSoundCooldowns()
		l.gcSignEditors()
	}

	chunkGC := config.Core.World.ChunkGCTicks
	if chunkGC <= 0 {
		chunkGC = 600
	}
	if tick%chunkGC == 0 {
		l.evictFarChunks()
	}

	autoInterval := config.Core.AutoSave.IntervalTicks
	if autoInterval <= 0 {
		autoInterval = autosaveTicks
	}
	if config.Core.AutoSave.Enabled && tick%autoInterval == 0 && atomic.LoadInt32(&l.running) == 1 {
		if err := l.saveMobs(); err != nil {
			logger.Warn("Autosave mob state failed: %v", err)
		}
		if err := world.Default.Save(worldDirPath()); err != nil {
			logger.Warn("Autosave failed: %v", err)
		} else {
			logger.Debug("Autosave complete (%d block changes)", world.Default.DirtyCount())
		}
		_ = world.Worlds.SaveAll()

		l.saveAllPlayers()
	}
}
