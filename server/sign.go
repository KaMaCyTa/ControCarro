//   _____            _             _____
//  / ____|          | |           / ____|
// | |     ___  _ __ | |_ _ __ ___| |     __ _ _ __ _ __ ___
// | |    / _ \| '_ \| __| '__/ _ \ |    / _` | '__| '__/ _ \
// | |___| (_) | | | | |_| | | (_) | |___| (_| | |  | | | (_) |
//  \_____\___/|_| |_|\__|_|  \___/ \_____\__,_|_|  |_|  \___/
// author: vk.com/kamacyta

package server

import (
	"strings"
	"time"
	"unicode/utf8"

	ccapi "ControCarro/api"
	"ControCarro/block"
	"ControCarro/packet"
	"ControCarro/protocol"
	"ControCarro/world"
)

type signEditPermit struct {
	entityID int64
	expires  time.Time
}

func (l *Engine) authorizeSignEdit(sess *Session, x, y, z int32) {
	if sess == nil {
		return
	}
	rt := l.rtState()
	rt.signEditorsMu.Lock()
	rt.signEditors[[3]int32{x, y, z}] = signEditPermit{entityID: sess.EntityID, expires: time.Now().Add(30 * time.Second)}
	rt.signEditorsMu.Unlock()
}

func (l *Engine) consumeSignEditPermit(sess *Session, x, y, z int32) bool {
	if sess == nil {
		return false
	}
	key := [3]int32{x, y, z}
	now := time.Now()
	rt := l.rtState()
	rt.signEditorsMu.Lock()
	p, ok := rt.signEditors[key]
	if ok {
		delete(rt.signEditors, key)
	}
	rt.signEditorsMu.Unlock()
	return ok && p.entityID == sess.EntityID && now.Before(p.expires)
}

func (l *Engine) gcSignEditors() {
	now := time.Now()
	rt := l.rtState()
	rt.signEditorsMu.Lock()
	for k, p := range rt.signEditors {
		if !now.Before(p.expires) {
			delete(rt.signEditors, k)
		}
	}
	rt.signEditorsMu.Unlock()
}

func readNBTName(buf *protocol.Reader) (string, bool) {
	v := buf.StringLimit(4096)
	return v, buf.Err() == nil
}

func readNBTStringValue(buf *protocol.Reader) (string, bool) {
	return readNBTName(buf)
}

func parseSignText(data []byte) (world.SignText, bool) {
	var out world.SignText
	buf := protocol.NewReader(data)
	root := buf.Byte()
	if buf.Err() != nil || root != 10 {
		return out, false
	}
	if _, ok := readNBTName(buf); !ok {
		return out, false
	}

	for buf.Remaining() > 0 {
		typ := buf.Byte()
		if buf.Err() != nil {
			return out, false
		}
		if typ == 0 {
			return out, true
		}
		name, ok := readNBTName(buf)
		if !ok {
			return out, false
		}
		switch typ {
		case 1:
			buf.Skip(1)
		case 2:
			buf.Skip(2)
		case 3:
			_ = buf.SignedVarInt()
		case 4:
			_ = buf.VarLong()
		case 8:
			value, ok := readNBTStringValue(buf)
			if !ok {
				return out, false
			}
			switch name {
			case "Text1":
				out[0] = cleanSignLine(value)
			case "Text2":
				out[1] = cleanSignLine(value)
			case "Text3":
				out[2] = cleanSignLine(value)
			case "Text4":
				out[3] = cleanSignLine(value)
			}
		default:
			return out, false
		}
		if buf.Err() != nil {
			return out, false
		}
	}
	return out, false
}

func cleanSignLine(s string) string {
	s = strings.ReplaceAll(s, "\r", "")
	s = strings.ReplaceAll(s, "\n", " ")
	var b strings.Builder
	count := 0
	for len(s) > 0 && count < 80 {
		r, size := utf8.DecodeRuneInString(s)
		s = s[size:]
		if r == utf8.RuneError && size == 1 {
			continue
		}
		if r < 0x20 || r == 0x7f {
			continue
		}
		b.WriteRune(r)
		count++
	}
	return b.String()
}

func (l *Engine) handleBlockEntityData(sess *Session, packetData []byte) {
	if len(packetData) < 2 || sess == nil || sess.IsDead() {
		return
	}
	buf := protocol.NewReader(packetData[1:])
	x := buf.SignedVarInt()
	y := int32(buf.VarInt())
	z := buf.SignedVarInt()
	if buf.Err() != nil {
		return
	}
	if y <= 0 || y >= world.Height || !withinReach(sess, x, y, z) {
		return
	}
	w := l.worldOf(sess)
	id := w.GetBlock(x, y, z)
	if id != block.SignPost && id != block.WallSign {
		return
	}
	if !l.consumeSignEditPermit(sess, x, y, z) {

		l.sendPackets(sess, packet.BlockEntityData(x, y, z, world.SignTileNBT(x, y, z)))
		return
	}
	lines, ok := parseSignText(buf.RemainingBytes())
	if !ok {
		l.sendPackets(sess, packet.BlockEntityData(x, y, z, world.SignTileNBT(x, y, z)))
		return
	}
	if l.apiRuntime != nil {
		ev := &ccapi.SignChangeEvent{
			Player: apiPlayer{listener: l, sess: sess},
			X:      x,
			Y:      y,
			Z:      z,
			Lines:  lines,
		}
		l.apiRuntime.Events.EmitSignChange(ev)
		if ev.Cancelled() {
			l.sendPackets(sess, packet.BlockEntityData(x, y, z, world.SignTileNBT(x, y, z)))
			return
		}
		lines = ev.Lines
	}
	world.SetSignText(x, y, z, lines)
	l.broadcastInWorld(w, packet.BlockEntityData(x, y, z, world.SignTileNBT(x, y, z)))
}
