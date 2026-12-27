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

	ccapi "ControCarro/api"
	"ControCarro/config"
	"ControCarro/lang"
	"ControCarro/logger"
	"ControCarro/packet"
	"ControCarro/protocol"
)

const DebugChat = false

const maxChatLength = 256

func (l *Engine) sendMessage(sess *Session, text string) {
	l.sendPackets(sess, packet.RawText(text))
}

func (l *Engine) broadcastMessage(text string) {
	l.broadcast(packet.RawText(text))
}

func sanitizeChat(v string) string {
	var b strings.Builder
	maxLen := config.Core.Chat.MaxLength
	if maxLen <= 0 {
		maxLen = maxChatLength
	}

	for _, r := range v {
		if r < 0x20 || r == 0x7f {
			continue
		}

		b.WriteRune(r)

		if b.Len() >= maxLen {
			break
		}
	}

	return strings.TrimSpace(b.String())
}

func chatMessageIsCommand(message string) bool {
	return strings.HasPrefix(message, "/")
}

func (l *Engine) handleChat(sess *Session, packetData []byte) {
	if DebugChat {
		logger.Debug("Raw chat packet: %x", packetData)
	}

	if len(packetData) < 2 {
		return
	}

	if !sess.allowAction() {
		if sess.floodWarnOnce() {
			l.sendMessage(sess, lang.T("chat.antiflood"))
			logger.Info("[ANTIFLOOD] %s exceeded chat/command rate limit", sess.Name())
		}

		return
	}

	stream := protocol.NewReader(packetData[1:])

	msgType := stream.Byte()

	var message string

	if msgType == 1 || msgType == 3 || msgType == 6 || msgType == 7 {
		_ = stream.StringLimit(256)
		message = stream.StringLimit(1024)
	} else {
		message = stream.StringLimit(1024)
	}
	if stream.Err() != nil {
		return
	}

	message = sanitizeChat(message)
	if message == "" {
		return
	}

	source := sess.Name()

	if chatMessageIsCommand(message) {
		l.executeCommand(source, sess, message)

		return
	}

	if l.apiRuntime != nil {
		ev := &ccapi.PlayerChatEvent{
			Player:  apiPlayer{listener: l, sess: sess},
			Message: message,
		}
		l.apiRuntime.Events.EmitPlayerChat(ev)
		if ev.Cancelled() {
			return
		}
		message = sanitizeChat(ev.Message)
		if message == "" {
			return
		}
	}

	displayName := sess.DisplayName()
	logger.Info("<%s> %s", source, message)

	chatFmt := config.Core.Chat.Format
	if chatFmt == "" || chatFmt == "<{player}> {message}" {
		l.broadcast(packet.ChatText(displayName, message))
	} else {
		formatted := strings.ReplaceAll(chatFmt, "{player}", displayName)
		formatted = strings.ReplaceAll(formatted, "{message}", message)
		l.broadcast(packet.RawText(formatted))
	}
}
