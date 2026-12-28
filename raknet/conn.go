//   _____            _             _____
//  / ____|          | |           / ____|
// | |     ___  _ __ | |_ _ __ ___| |     __ _ _ __ _ __ ___
// | |    / _ \| '_ \| __| '__/ _ \ |    / _` | '__| '__/ _ \
// | |___| (_) | | | | |_| | | (_) | |___| (_| | |  | | | (_) |
//  \_____\___/|_| |_|\__|_|  \___/ \_____\__,_|_|  |_|  \___/
// author: vk.com/kamacyta

package raknet

import (
	"bytes"
	"encoding/binary"
	"net"
	"sort"
	"sync"
	"time"

	"ControCarro/protocol"
)

const (
	datagramHeader = 0x84
	idACK          = 0xc0
	idNACK         = 0xa0

	maxPayloadSize = 1400
	minDatagramMTU = 576
	maxDatagramMTU = 1492

	resendTimeout  = 350 * time.Millisecond
	maxResendTries = 20

	maxSplitParts       = 512
	maxConcurrentSplits = 8
	maxTrackedGap       = 2048
	maxOrderBacklog     = 512

	triadModulo = uint32(1 << 24)
	triadMask   = triadModulo - 1
	triadHalf   = triadModulo / 2

	splitTimeout = 30 * time.Second
)

type pendingDatagram struct {
	data  []byte
	sent  time.Time
	tries int
}

type splitBuffer struct {
	count    uint32
	received uint32
	parts    [][]byte
	started  time.Time
}

type WriteFunc func(data []byte, addr *net.UDPAddr)

type Conn struct {
	mu sync.Mutex

	addr       *net.UDPAddr
	write      WriteFunc
	maxPayload int

	sendSeq    uint32
	msgIndex   uint32
	orderIndex uint32
	splitID    uint16
	pending    map[uint32]*pendingDatagram

	recvInitialised bool
	recvHighest     uint32
	recvMissing     map[uint32]bool
	recvSeen        map[uint32]bool
	ackQueue        []uint32
	nackQueue       []uint32
	splits          map[uint16]*splitBuffer

	recvOrderNext    [32]uint32
	recvOrderPending [32]map[uint32][]byte
	recvSeqSeen      [32]bool
	recvSeqIndex     [32]uint32

	lastActivity time.Time
	closed       bool
	dead         bool
}

func NewConn(addr *net.UDPAddr, write WriteFunc) *Conn {
	return NewConnWithMTU(addr, write, maxDatagramMTU)
}

func NewConnWithMTU(addr *net.UDPAddr, write WriteFunc, mtu int) *Conn {
	if mtu < minDatagramMTU {
		mtu = minDatagramMTU
	}
	if mtu > maxDatagramMTU {
		mtu = maxDatagramMTU
	}
	payload := mtu - 64
	if payload > maxPayloadSize {
		payload = maxPayloadSize
	}
	return &Conn{
		addr:       addr,
		write:      write,
		maxPayload: payload,

		pending: make(map[uint32]*pendingDatagram),

		recvMissing: make(map[uint32]bool),
		recvSeen:    make(map[uint32]bool),
		splits:      make(map[uint16]*splitBuffer),

		lastActivity: time.Now(),
	}
}

func (c *Conn) Addr() *net.UDPAddr { return c.addr }

func (c *Conn) Touch() {
	c.mu.Lock()
	c.lastActivity = time.Now()
	c.mu.Unlock()
}

func (c *Conn) IdleFor(now time.Time) time.Duration {
	c.mu.Lock()
	defer c.mu.Unlock()

	return now.Sub(c.lastActivity)
}

func (c *Conn) MarkClosed() bool {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.closed {
		return false
	}

	c.closed = true

	return true
}

func (c *Conn) IsClosed() bool {
	c.mu.Lock()
	defer c.mu.Unlock()

	return c.closed
}

func (c *Conn) Dead() bool {
	c.mu.Lock()
	defer c.mu.Unlock()

	return c.dead
}

func (c *Conn) PendingBytes() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	n := 0
	for _, p := range c.pending {
		n += len(p.data)
	}
	return n
}

func (c *Conn) Send(payload []byte) {
	if len(payload) == 0 {
		return
	}

	var datagrams [][]byte
	var seqs []uint32

	c.mu.Lock()

	if c.closed {
		c.mu.Unlock()
		return
	}

	if len(payload) <= c.maxPayload {
		seq := nextTriad(&c.sendSeq)

		b := new(bytes.Buffer)

		b.WriteByte(datagramHeader)
		protocol.WriteTriad(b, seq)

		b.WriteByte(0x60)
		_ = binary.Write(b, binary.BigEndian, uint16(len(payload)*8))

		protocol.WriteTriad(b, nextTriad(&c.msgIndex))

		protocol.WriteTriad(b, nextTriad(&c.orderIndex))

		b.WriteByte(0)
		b.Write(payload)

		datagrams = append(datagrams, b.Bytes())
		seqs = append(seqs, seq)
	} else {
		count := uint32((len(payload) + c.maxPayload - 1) / c.maxPayload)

		splitID := c.splitID
		c.splitID++

		ordIdx := nextTriad(&c.orderIndex)

		for i := uint32(0); i < count; i++ {
			start := int(i) * c.maxPayload
			end := start + c.maxPayload

			if end > len(payload) {
				end = len(payload)
			}

			chunk := payload[start:end]

			seq := nextTriad(&c.sendSeq)

			b := new(bytes.Buffer)

			b.WriteByte(datagramHeader)
			protocol.WriteTriad(b, seq)

			b.WriteByte(0x70)
			_ = binary.Write(b, binary.BigEndian, uint16(len(chunk)*8))

			protocol.WriteTriad(b, nextTriad(&c.msgIndex))

			protocol.WriteTriad(b, ordIdx)

			b.WriteByte(0)

			_ = binary.Write(b, binary.BigEndian, count)
			_ = binary.Write(b, binary.BigEndian, splitID)
			_ = binary.Write(b, binary.BigEndian, i)

			b.Write(chunk)

			datagrams = append(datagrams, b.Bytes())
			seqs = append(seqs, seq)
		}
	}

	now := time.Now()

	for i, d := range datagrams {
		c.pending[seqs[i]] = &pendingDatagram{data: d, sent: now}
	}

	c.mu.Unlock()

	for _, d := range datagrams {
		c.write(d, c.addr)
	}
}

func (c *Conn) SendUnreliable(payload []byte) {
	if len(payload) == 0 {
		return
	}

	c.mu.Lock()

	if c.closed {
		c.mu.Unlock()
		return
	}

	seq := nextTriad(&c.sendSeq)

	c.mu.Unlock()

	b := new(bytes.Buffer)

	b.WriteByte(datagramHeader)
	protocol.WriteTriad(b, seq)

	b.WriteByte(0x00)
	_ = binary.Write(b, binary.BigEndian, uint16(len(payload)*8))

	b.Write(payload)

	c.write(b.Bytes(), c.addr)
}

func (c *Conn) HandleAck(data []byte) {
	seqs := parseAckPacket(data)

	c.mu.Lock()

	for _, s := range seqs {
		delete(c.pending, s)
	}

	c.mu.Unlock()
}

func (c *Conn) HandleNack(data []byte) {
	seqs := parseAckPacket(data)
	now := time.Now()

	var out [][]byte

	c.mu.Lock()

	for _, s := range seqs {
		p, ok := c.pending[s]
		if !ok {
			continue
		}

		p.sent = now
		p.tries++

		out = append(out, p.data)
	}

	c.mu.Unlock()

	for _, d := range out {
		c.write(d, c.addr)
	}
}

func (c *Conn) FlushAcks() {
	c.mu.Lock()

	acks := c.ackQueue
	nacks := c.nackQueue

	c.ackQueue = nil
	c.nackQueue = nil

	c.mu.Unlock()

	if pk := buildAckPacket(idACK, acks); pk != nil {
		c.write(pk, c.addr)
	}

	if pk := buildAckPacket(idNACK, nacks); pk != nil {
		c.write(pk, c.addr)
	}
}

func (c *Conn) ResendLost(now time.Time) {
	var out [][]byte

	c.mu.Lock()

	for seq, p := range c.pending {
		if now.Sub(p.sent) < resendTimeout {
			continue
		}

		if p.tries >= maxResendTries {
			delete(c.pending, seq)
			c.dead = true
			continue
		}

		p.tries++
		p.sent = now

		out = append(out, p.data)
	}

	c.mu.Unlock()

	for _, d := range out {
		c.write(d, c.addr)
	}
}

func (c *Conn) GCSplits(now time.Time) {
	c.mu.Lock()
	defer c.mu.Unlock()

	for id, sp := range c.splits {
		if now.Sub(sp.started) > splitTimeout {
			delete(c.splits, id)
		}
	}
}

func (c *Conn) acceptSequenced(channel byte, index uint32) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.recvSeqSeen[channel] && ((index-c.recvSeqIndex[channel])&triadMask) >= triadHalf {
		return false
	}
	if c.recvSeqSeen[channel] && index == c.recvSeqIndex[channel] {
		return false
	}
	c.recvSeqSeen[channel] = true
	c.recvSeqIndex[channel] = index
	return true
}

func (c *Conn) acceptOrdered(channel byte, index uint32, payload []byte) [][]byte {
	c.mu.Lock()
	defer c.mu.Unlock()
	expected := c.recvOrderNext[channel]
	if index != expected {
		forward := (index - expected) & triadMask
		if forward >= triadHalf || forward > maxOrderBacklog {
			return nil
		}
		if c.recvOrderPending[channel] == nil {
			c.recvOrderPending[channel] = make(map[uint32][]byte)
		}
		if len(c.recvOrderPending[channel]) >= maxOrderBacklog {
			return nil
		}
		if _, exists := c.recvOrderPending[channel][index]; !exists {
			c.recvOrderPending[channel][index] = append([]byte(nil), payload...)
		}
		return nil
	}
	result := [][]byte{payload}
	for {
		expected = (expected + 1) & triadMask
		next, ok := c.recvOrderPending[channel][expected]
		if !ok {
			break
		}
		delete(c.recvOrderPending[channel], expected)
		result = append(result, next)
	}
	c.recvOrderNext[channel] = expected
	return result
}

func (c *Conn) HandleDatagram(data []byte) [][]byte {
	if len(data) < 4 {
		return nil
	}
	seq := protocol.ReadTriad(data[1:4])
	if !c.trackIncoming(seq) {
		return nil
	}
	var out [][]byte
	offset := 4
	for offset < len(data) {
		if offset+3 > len(data) {
			break
		}
		flags := data[offset]
		offset++
		bitLen := binary.BigEndian.Uint16(data[offset : offset+2])
		offset += 2
		byteLen := (int(bitLen) + 7) / 8
		if byteLen == 0 {
			break
		}
		reliability := (flags & 0xe0) >> 5
		hasSplit := flags&0x10 != 0
		var sequenceIndex, orderIndex uint32
		var channel byte
		if reliability == 2 || reliability == 3 || reliability == 4 || reliability == 6 || reliability == 7 {
			if offset+3 > len(data) {
				break
			}
			offset += 3
		}
		if reliability == 1 || reliability == 4 {
			if offset+3 > len(data) {
				break
			}
			sequenceIndex = protocol.ReadTriad(data[offset : offset+3])
			offset += 3
		}
		if reliability == 1 || reliability == 3 || reliability == 4 || reliability == 7 {
			if offset+4 > len(data) {
				break
			}
			orderIndex = protocol.ReadTriad(data[offset : offset+3])
			channel = data[offset+3]
			offset += 4
			if channel >= 32 {
				break
			}
		}
		var splitCount, splitIndex uint32
		var splitID uint16
		if hasSplit {
			if offset+10 > len(data) {
				break
			}
			splitCount = binary.BigEndian.Uint32(data[offset : offset+4])
			splitID = binary.BigEndian.Uint16(data[offset+4 : offset+6])
			splitIndex = binary.BigEndian.Uint32(data[offset+6 : offset+10])
			offset += 10
		}
		if offset+byteLen > len(data) {
			break
		}
		payload := data[offset : offset+byteLen]
		offset += byteLen
		if hasSplit {
			payload = c.reassemble(splitID, splitCount, splitIndex, payload)
			if payload == nil {
				continue
			}
		}
		if len(payload) == 0 {
			continue
		}
		switch reliability {
		case 3, 7:
			out = append(out, c.acceptOrdered(channel, orderIndex, payload)...)
		case 1, 4:
			if c.acceptSequenced(channel, sequenceIndex) {
				out = append(out, payload)
			}
		default:
			out = append(out, payload)
		}
	}
	return out
}

func nextTriad(v *uint32) uint32 {
	current := *v & triadMask
	*v = (current + 1) & triadMask
	return current
}

func (c *Conn) trackIncoming(seq uint32) bool {
	c.mu.Lock()
	defer c.mu.Unlock()

	seq &= triadMask
	c.ackQueue = append(c.ackQueue, seq)

	if !c.recvInitialised {
		c.recvInitialised = true
		c.recvHighest = seq
		c.recvSeen[seq] = true
		return true
	}

	if c.recvSeen[seq] {
		return false
	}

	forward := (seq - c.recvHighest) & triadMask
	if forward > 0 && forward < triadHalf {
		if forward <= uint32(maxTrackedGap) {
			for i := uint32(1); i < forward; i++ {
				missing := (c.recvHighest + i) & triadMask
				if !c.recvMissing[missing] {
					c.recvMissing[missing] = true
					c.nackQueue = append(c.nackQueue, missing)
				}
			}
		} else {

			c.recvMissing = make(map[uint32]bool)
		}

		c.recvHighest = seq
		c.recvSeen[seq] = true
		if len(c.recvSeen) > maxTrackedGap*2 {
			for old := range c.recvSeen {
				if ((seq - old) & triadMask) > maxTrackedGap {
					delete(c.recvSeen, old)
				}
			}
		}
		return true
	}

	backward := (c.recvHighest - seq) & triadMask
	if backward > 0 && backward <= maxTrackedGap {
		delete(c.recvMissing, seq)
		c.recvSeen[seq] = true
		return true
	}
	return false
}

func (c *Conn) reassemble(splitID uint16, count, index uint32, payload []byte) []byte {
	if count == 0 || count > maxSplitParts || index >= count {
		return nil
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	sp, ok := c.splits[splitID]
	if !ok {
		if len(c.splits) >= maxConcurrentSplits {
			return nil
		}

		sp = &splitBuffer{
			count:   count,
			parts:   make([][]byte, count),
			started: time.Now(),
		}

		c.splits[splitID] = sp
	}

	if sp.count != count {
		return nil
	}

	if sp.parts[index] != nil {
		return nil
	}

	sp.parts[index] = append([]byte(nil), payload...)
	sp.received++

	if sp.received < sp.count {
		return nil
	}

	var full []byte

	for _, p := range sp.parts {
		full = append(full, p...)
	}

	delete(c.splits, splitID)

	return full
}

type seqRange struct {
	start uint32
	end   uint32
}

func buildAckPacket(id byte, seqs []uint32) []byte {
	if len(seqs) == 0 {
		return nil
	}

	sort.Slice(seqs, func(i, j int) bool { return seqs[i] < seqs[j] })

	ranges := make([]seqRange, 0, len(seqs))

	start := seqs[0]
	end := seqs[0]

	for _, s := range seqs[1:] {
		if s == end || s == end+1 {
			end = s
			continue
		}

		ranges = append(ranges, seqRange{start, end})
		start, end = s, s
	}

	ranges = append(ranges, seqRange{start, end})

	b := new(bytes.Buffer)

	b.WriteByte(id)
	_ = binary.Write(b, binary.BigEndian, uint16(len(ranges)))

	for _, r := range ranges {
		if r.start == r.end {
			b.WriteByte(1)
			protocol.WriteTriad(b, r.start)
			continue
		}

		b.WriteByte(0)
		protocol.WriteTriad(b, r.start)
		protocol.WriteTriad(b, r.end)
	}

	return b.Bytes()
}

func parseAckPacket(data []byte) []uint32 {
	if len(data) < 3 {
		return nil
	}

	count := int(binary.BigEndian.Uint16(data[1:3]))
	offset := 3

	capHint := count
	if capHint > 512 {
		capHint = 512
	}

	out := make([]uint32, 0, capHint)

	for i := 0; i < count; i++ {
		if offset >= len(data) {
			break
		}

		single := data[offset] == 1
		offset++

		if single {
			if offset+3 > len(data) {
				break
			}

			out = append(out, protocol.ReadTriad(data[offset:]))
			offset += 3

			continue
		}

		if offset+6 > len(data) {
			break
		}

		start := protocol.ReadTriad(data[offset:])
		end := protocol.ReadTriad(data[offset+3:])
		offset += 6

		if end < start || end-start > 4096 {
			continue
		}

		for s := start; s <= end; s++ {
			out = append(out, s)
		}
	}

	return out
}

type DiagnosticStats struct {
	SendSequence           uint32 `json:"send_sequence"`
	LastReceivedSequence   uint32 `json:"last_received_sequence"`
	UnackedDatagrams       int    `json:"unacked_datagrams"`
	MissingDatagrams       int    `json:"missing_datagrams"`
	OrderedWaiting         int    `json:"ordered_waiting"`
	RequeuedSplits         int    `json:"requeued_splits"`
	RetransmissionAttempts int    `json:"retransmission_attempts"`
}

func (c *Conn) StatsForDiagnostics() DiagnosticStats {
	c.mu.Lock()
	defer c.mu.Unlock()
	s := DiagnosticStats{
		SendSequence:         c.sendSeq,
		LastReceivedSequence: c.recvHighest,
		UnackedDatagrams:     len(c.pending),
		MissingDatagrams:     len(c.recvMissing),
		RequeuedSplits:       len(c.splits),
	}
	for _, p := range c.pending {
		s.RetransmissionAttempts += p.tries
	}
	for _, queue := range c.recvOrderPending {
		s.OrderedWaiting += len(queue)
	}
	return s
}
