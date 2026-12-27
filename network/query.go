//   _____            _             _____
//  / ____|          | |           / ____|
// | |     ___  _ __ | |_ _ __ ___| |     __ _ _ __ _ __ ___
// | |    / _ \| '_ \| __| '__/ _ \ |    / _` | '__| '__/ _ \
// | |___| (_) | | | | |_| | | (_) | |___| (_| | |  | | | (_) |
//  \_____\___/|_| |_|\__|_|  \___/ \_____\__,_|_|  |_|  \___/
// author: vk.com/kamacyta

package network

import (
	"bytes"
	cryptorand "crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"net"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"ControCarro/config"
)

const (
	gs4Magic0         = byte(0xFE)
	gs4Magic1         = byte(0xFD)
	gs4TypeStat       = byte(0x00)
	gs4TypeHandshake  = byte(0x09)
	gs4TokenRotateTTL = 30 * time.Second
)

type QuerySnapshot struct {
	HostIP       string
	HostPort     int
	OnlineCount  int
	Players      []string
	PluginsField string
}

type QueryHandler struct {
	mu      sync.Mutex
	curr    [16]byte
	prev    [16]byte
	rotated time.Time
	hasPrev bool
	inited  bool
}

func (q *QueryHandler) rotateLocked(now time.Time) {
	if !q.inited {
		_, _ = cryptorand.Read(q.curr[:])
		q.rotated = now
		q.inited = true
		return
	}
	if now.Sub(q.rotated) >= gs4TokenRotateTTL {
		q.prev = q.curr
		q.hasPrev = true
		_, _ = cryptorand.Read(q.curr[:])
		q.rotated = now
	}
}

func computeQueryToken(secret [16]byte, ip net.IP) int32 {
	h := sha256.New()
	_, _ = h.Write(secret[:])
	if v4 := ip.To4(); v4 != nil {
		_, _ = h.Write(v4)
	} else {
		_, _ = h.Write(ip)
	}
	sum := h.Sum(nil)
	return int32(binary.BigEndian.Uint32(sum[:4]) & 0x7FFFFFFF)
}

func (q *QueryHandler) issue(ip net.IP, now time.Time) int32 {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.rotateLocked(now)
	return computeQueryToken(q.curr, ip)
}

func (q *QueryHandler) verify(ip net.IP, token int32, now time.Time) bool {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.rotateLocked(now)
	if token == computeQueryToken(q.curr, ip) {
		return true
	}
	if q.hasPrev && token == computeQueryToken(q.prev, ip) {
		return true
	}
	return false
}

func (q *QueryHandler) HandlePacket(pk []byte, addr *net.UDPAddr, snapshotFn func() QuerySnapshot) []byte {
	if !config.Core.Settings.EnableQuery || addr == nil || len(pk) < 7 {
		return nil
	}
	if pk[0] != gs4Magic0 || pk[1] != gs4Magic1 {
		return nil
	}

	pktType := pk[2]
	sessionID := pk[3:7]
	now := time.Now()

	switch pktType {
	case gs4TypeHandshake:
		token := q.issue(addr.IP, now)
		return buildQueryHandshakeResponse(sessionID, token)

	case gs4TypeStat:
		if len(pk) < 11 {
			return nil
		}
		token := int32(binary.BigEndian.Uint32(pk[7:11]))
		if !q.verify(addr.IP, token, now) {
			return nil
		}
		snap := QuerySnapshot{}
		if snapshotFn != nil {
			snap = snapshotFn()
		}
		if len(pk) >= 15 {
			return buildQueryFullStat(sessionID, snap)
		}
		return buildQueryBasicStat(sessionID, snap)
	}
	return nil
}

func buildQueryHandshakeResponse(sessionID []byte, token int32) []byte {
	var buf bytes.Buffer
	buf.WriteByte(gs4TypeHandshake)
	buf.Write(sessionID[:4])
	buf.WriteString(strconv.Itoa(int(token)))
	buf.WriteByte(0x00)
	return buf.Bytes()
}

func buildQueryBasicStat(sessionID []byte, snap QuerySnapshot) []byte {
	var buf bytes.Buffer
	buf.WriteByte(gs4TypeStat)
	buf.Write(sessionID[:4])
	writeCString(&buf, config.Properties.Motd)
	writeCString(&buf, "SMP")
	writeCString(&buf, config.Properties.LevelName)
	writeCString(&buf, strconv.Itoa(snap.OnlineCount))
	writeCString(&buf, strconv.Itoa(config.Properties.MaxPlayers))
	_ = binary.Write(&buf, binary.LittleEndian, uint16(snap.HostPort))
	writeCString(&buf, snap.HostIP)
	return buf.Bytes()
}

func buildQueryFullStat(sessionID []byte, snap QuerySnapshot) []byte {
	var buf bytes.Buffer
	buf.WriteByte(gs4TypeStat)
	buf.Write(sessionID[:4])
	buf.Write([]byte("splitnum\x00\x80\x00"))

	wl := "off"
	if config.Properties.Whitelist {
		wl = "on"
	}

	kv := [][2]string{
		{"hostname", config.Properties.Motd},
		{"gametype", "SMP"},
		{"game_id", "MINECRAFTPE"},
		{"version", "1.1.5"},
		{"server_engine", "ControCarro " + config.Version},
		{"plugins", snap.PluginsField},
		{"map", config.Properties.LevelName},
		{"numplayers", strconv.Itoa(snap.OnlineCount)},
		{"maxplayers", strconv.Itoa(config.Properties.MaxPlayers)},
		{"whitelist", wl},
		{"hostip", snap.HostIP},
		{"hostport", strconv.Itoa(snap.HostPort)},
	}
	for _, pair := range kv {
		writeCString(&buf, pair[0])
		writeCString(&buf, pair[1])
	}

	buf.Write([]byte{0x00, 0x01, 'p', 'l', 'a', 'y', 'e', 'r', '_', 0x00, 0x00})

	names := append([]string(nil), snap.Players...)
	sort.Strings(names)
	for _, name := range names {
		writeCString(&buf, name)
	}
	buf.WriteByte(0x00)
	return buf.Bytes()
}

func writeCString(buf *bytes.Buffer, s string) {
	buf.WriteString(strings.ReplaceAll(s, "\x00", ""))
	buf.WriteByte(0x00)
}
