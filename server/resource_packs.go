//   _____            _             _____
//  / ____|          | |           / ____|
// | |     ___  _ __ | |_ _ __ ___| |     __ _ _ __ _ __ ___
// | |    / _ \| '_ \| __| '__/ _ \ |    / _` | '__| '__/ _ \
// | |___| (_) | | | | |_| | | (_) | |___| (_| | |  | | | (_) |
//  \_____\___/|_| |_|\__|_|  \___/ \_____\__,_|_|  |_|  \___/
// author: vk.com/kamacyta

package server

import (
	"ControCarro/config"
	"ControCarro/lang"
	"ControCarro/logger"
	"ControCarro/packet"
	"ControCarro/protocol"
	"ControCarro/resources"
	"ControCarro/world"
)

func (l *Engine) loadResourcePacks() {
	if l.resourcePacks == nil {
		l.resourcePacks = resources.NewManager()
	}
	if !config.Core.ResourcePacks.Enabled {
		return
	}
	if err := l.resourcePacks.LoadDir(config.Core.ResourcePacks.Folder); err != nil {
		logger.Warn("Failed to load resource packs from %s: %v", config.Core.ResourcePacks.Folder, err)
		return
	}
	logger.Info("%s", lang.T("server.resource_packs", len(l.resourcePacks.All())))
}

func (l *Engine) resourcePackMetaList() []packet.ResourcePackMeta {
	if l.resourcePacks == nil || !config.Core.ResourcePacks.Enabled {
		return nil
	}
	packs := l.resourcePacks.All()
	if len(packs) == 0 {
		return nil
	}
	out := make([]packet.ResourcePackMeta, 0, len(packs))
	for _, p := range packs {
		out = append(out, packet.ResourcePackMeta{
			UUID:    p.UUID,
			Version: p.Version,
			Size:    p.Size,
		})
	}
	return out
}

func (l *Engine) resourcePacksInfoPacket() []byte {
	metas := l.resourcePackMetaList()
	force := config.Core.ResourcePacks.ForceResources && len(metas) > 0
	return packet.ResourcePacksInfo(force, metas)
}

func (l *Engine) handleResourcePackClientResponse(sess *Session, packetData []byte) {
	if len(packetData) < 2 {
		return
	}
	stream := protocol.NewReader(packetData[1:])
	status := stream.Byte()

	switch status {
	case packet.RPResponseRefused:
		if config.Core.ResourcePacks.ForceResources && len(l.resourcePackMetaList()) > 0 {
			l.sendPackets(sess, packet.Disconnect(lang.T("kick.default_reason")))
			l.closeSession(sess, "resource pack refused")
			return
		}
		l.sendPackets(sess, packet.ResourcePackStack(false, nil))

	case packet.RPResponseSendPacks:
		count := int(stream.LShort())
		if stream.Err() != nil || count < 0 || count > 64 {
			return
		}
		var pkts [][]byte
		for i := 0; i < count; i++ {
			packID := stream.StringLimit(128)
			if stream.Err() != nil {
				break
			}
			p, ok := l.resourcePacks.Lookup(packID)
			if !ok {
				continue
			}
			pkts = append(pkts, packet.ResourcePackDataInfo(
				packID,
				p.ChunkSize,
				p.ChunkCount(),
				p.Size,
				p.SHA256[:],
			))
		}
		if len(pkts) > 0 {
			l.sendPackets(sess, pkts...)
		}

	case packet.RPResponseHaveAllPacks:
		metas := l.resourcePackMetaList()
		force := config.Core.ResourcePacks.ForceResources && len(metas) > 0
		l.sendPackets(sess, packet.ResourcePackStack(force, metas))

	case packet.RPResponseCompleted:
		food, saturation, exhaustion := sess.HungerState()
		level, _, progress := sess.XPState()
		l.sendPackets(
			sess,
			packet.StartGame(startGameInfo(sess)),
			packet.SetTime(world.Time()),
			packet.PlayerAttributes(sess.EntityID, sess.Health(), food, saturation, exhaustion, level, progress),
		)
	}
}

func (l *Engine) handleResourcePackChunkRequest(sess *Session, packetData []byte) {
	if len(packetData) < 6 || l.resourcePacks == nil {
		return
	}
	stream := protocol.NewReader(packetData[1:])
	packID := stream.StringLimit(128)
	chunkIdx := uint32(stream.LInt())
	if stream.Err() != nil {
		return
	}
	p, ok := l.resourcePacks.Lookup(packID)
	if !ok {
		return
	}
	data, offset, ok := p.Chunk(chunkIdx)
	if !ok {
		return
	}
	l.sendPackets(sess, packet.ResourcePackChunkData(packID, chunkIdx, offset, data))
}
