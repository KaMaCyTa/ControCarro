//   _____            _             _____
//  / ____|          | |           / ____|
// | |     ___  _ __ | |_ _ __ ___| |     __ _ _ __ _ __ ___
// | |    / _ \| '_ \| __| '__/ _ \ |    / _` | '__| '__/ _ \
// | |___| (_) | | | | |_| | | (_) | |___| (_| | |  | | | (_) |
//  \_____\___/|_| |_|\__|_|  \___/ \_____\__,_|_|  |_|  \___/
// author: vk.com/kamacyta

package network

import (
	"crypto/subtle"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"strings"
	"sync"
	"time"

	"ControCarro/config"
	"ControCarro/lang"
	"ControCarro/logger"
)

const (
	rconTypeResponseValue = int32(0)
	rconTypeExecCommand   = int32(2)
	rconTypeAuthResponse  = int32(2)
	rconTypeAuth          = int32(3)

	rconMinPacketSize   = 10
	rconMaxPacketSize   = 4096
	rconMaxPayloadChunk = 3800
	rconMaxClients      = 16
	rconClientTimeout   = 60 * time.Second
)

type rconPacket struct {
	ID   int32
	Type int32
	Body string
}

type RCONServer struct {
	exec     func(source, cmd string) string
	password string
	ln       net.Listener

	mu      sync.Mutex
	clients map[net.Conn]struct{}
	closed  bool

	wg sync.WaitGroup
}

func NewRCONServer(bindAddr string, password string, exec func(source, cmd string) string) (*RCONServer, error) {
	if strings.TrimSpace(password) == "" {
		return nil, errors.New("rcon password must not be empty")
	}
	ln, err := net.Listen("tcp", bindAddr)
	if err != nil {
		return nil, err
	}
	s := &RCONServer{
		exec:     exec,
		password: password,
		ln:       ln,
		clients:  make(map[net.Conn]struct{}),
	}
	s.wg.Add(1)
	go s.acceptLoop()
	logger.Info("%s", lang.T("server.rcon_listening", ln.Addr().String()))
	return s, nil
}

func (s *RCONServer) Addr() net.Addr {
	if s == nil || s.ln == nil {
		return nil
	}
	return s.ln.Addr()
}

func (s *RCONServer) Close() {
	if s == nil {
		return
	}
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return
	}
	s.closed = true
	conns := make([]net.Conn, 0, len(s.clients))
	for c := range s.clients {
		conns = append(conns, c)
	}
	s.mu.Unlock()

	if s.ln != nil {
		_ = s.ln.Close()
	}
	for _, c := range conns {
		_ = c.Close()
	}
	s.wg.Wait()
}

func (s *RCONServer) acceptLoop() {
	defer s.wg.Done()
	for {
		conn, err := s.ln.Accept()
		if err != nil {
			s.mu.Lock()
			closed := s.closed
			s.mu.Unlock()
			if closed {
				return
			}
			logger.Warn("RCON accept error: %v", err)
			continue
		}

		maxClients := config.Core.Network.RCONMaxClients
		if maxClients <= 0 {
			maxClients = rconMaxClients
		}
		s.mu.Lock()
		if s.closed || len(s.clients) >= maxClients {
			s.mu.Unlock()
			_ = conn.Close()
			continue
		}
		s.clients[conn] = struct{}{}
		s.mu.Unlock()

		s.wg.Add(1)
		go s.handleConn(conn)
	}
}

func (s *RCONServer) handleConn(conn net.Conn) {
	defer s.wg.Done()
	defer func() {
		s.mu.Lock()
		delete(s.clients, conn)
		s.mu.Unlock()
		_ = conn.Close()
	}()

	remote := conn.RemoteAddr().String()
	authed := false

	for {
		_ = conn.SetReadDeadline(time.Now().Add(rconClientTimeout))
		pkt, err := readRCONPacket(conn)
		if err != nil {
			return
		}

		switch pkt.Type {
		case rconTypeAuth:
			ok := subtle.ConstantTimeCompare([]byte(pkt.Body), []byte(s.password)) == 1

			if err := writeRCONPacket(conn, rconPacket{ID: pkt.ID, Type: rconTypeResponseValue}); err != nil {
				return
			}
			if !ok {
				logger.Warn("RCON authentication failed from %s", remote)
				_ = writeRCONPacket(conn, rconPacket{ID: -1, Type: rconTypeAuthResponse})
				return
			}
			authed = true
			logger.Info("RCON client authenticated: %s", remote)
			if err := writeRCONPacket(conn, rconPacket{ID: pkt.ID, Type: rconTypeAuthResponse}); err != nil {
				return
			}

		case rconTypeExecCommand:
			if !authed {
				_ = writeRCONPacket(conn, rconPacket{ID: -1, Type: rconTypeAuthResponse})
				return
			}
			output := s.runCommand(remote, pkt.Body)
			if err := writeRCONResponseChunked(conn, pkt.ID, output); err != nil {
				return
			}

		case rconTypeResponseValue:
			if !authed {
				return
			}
			if err := writeRCONPacket(conn, rconPacket{ID: pkt.ID, Type: rconTypeResponseValue}); err != nil {
				return
			}

		default:
			if !authed {
				return
			}
			if err := writeRCONPacket(conn, rconPacket{ID: pkt.ID, Type: rconTypeResponseValue}); err != nil {
				return
			}
		}
	}
}

func (s *RCONServer) runCommand(remote string, cmd string) string {
	defer func() {
		if r := recover(); r != nil {
			logger.Warn("Recovered from panic in RCON command %q from %s: %v", cmd, remote, r)
		}
	}()
	if s.exec == nil {
		return ""
	}
	return s.exec("RCON("+remote+")", cmd)
}

func readRCONPacket(r io.Reader) (rconPacket, error) {
	var sizeBuf [4]byte
	if _, err := io.ReadFull(r, sizeBuf[:]); err != nil {
		return rconPacket{}, err
	}
	size := int(int32(binary.LittleEndian.Uint32(sizeBuf[:])))
	if size < rconMinPacketSize || size > rconMaxPacketSize {
		return rconPacket{}, fmt.Errorf("invalid rcon packet size %d", size)
	}

	payload := make([]byte, size)
	if _, err := io.ReadFull(r, payload); err != nil {
		return rconPacket{}, err
	}

	id := int32(binary.LittleEndian.Uint32(payload[0:4]))
	pktType := int32(binary.LittleEndian.Uint32(payload[4:8]))
	bodyRaw := payload[8 : size-2]
	if nul := strings.IndexByte(string(bodyRaw), 0); nul >= 0 {
		bodyRaw = bodyRaw[:nul]
	}

	return rconPacket{
		ID:   id,
		Type: pktType,
		Body: string(bodyRaw),
	}, nil
}

func writeRCONPacket(w io.Writer, pkt rconPacket) error {
	body := []byte(pkt.Body)
	if len(body) > rconMaxPayloadChunk {
		body = body[:rconMaxPayloadChunk]
	}
	size := 4 + 4 + len(body) + 2
	buf := make([]byte, 4+size)
	binary.LittleEndian.PutUint32(buf[0:4], uint32(size))
	binary.LittleEndian.PutUint32(buf[4:8], uint32(pkt.ID))
	binary.LittleEndian.PutUint32(buf[8:12], uint32(pkt.Type))
	copy(buf[12:12+len(body)], body)
	buf[12+len(body)] = 0
	buf[13+len(body)] = 0
	_, err := w.Write(buf)
	return err
}

func writeRCONResponseChunked(w io.Writer, id int32, text string) error {
	if len(text) == 0 {
		return writeRCONPacket(w, rconPacket{ID: id, Type: rconTypeResponseValue})
	}
	for len(text) > 0 {
		chunk := text
		if len(chunk) > rconMaxPayloadChunk {
			chunk = text[:rconMaxPayloadChunk]
		}
		if err := writeRCONPacket(w, rconPacket{ID: id, Type: rconTypeResponseValue, Body: chunk}); err != nil {
			return err
		}
		text = text[len(chunk):]
	}
	return nil
}
