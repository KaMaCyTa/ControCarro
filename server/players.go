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

	"ControCarro/logger"
	"ControCarro/packet"
)

const EnablePlayerEntities = true

func (l *Engine) announceJoin(sess *Session) {
	others := l.sessions.all()

	x, y, z := sess.Position()
	yaw, pitch := sess.Rotation()
	uuid, skinID, skin := sess.Profile()

	selfEntry := packet.PlayerListAdd(sess.EntityID, uuid, sess.Name(), skinID, skin)

	l.broadcastExcept(sess, selfEntry)
	l.broadcastWorldExcept(sess.WorldName(), sess,
		packet.AddPlayer(sess.EntityID, uuid, sess.Name(), x, y, z, yaw, pitch),
		packet.SetEntityFlags(sess.EntityID, sess.playerFlags()),
		packet.MobArmorEquipment(sess.EntityID, sess.ArmorSnapshot()),
		l.heldEquipmentPacket(sess),
		l.offhandEquipmentPacket(sess),
	)

	listEntries := make([]packet.PlayerListEntry, 0, len(others))
	listEntries = append(listEntries, packet.PlayerListEntry{
		EntityID: sess.EntityID,
		UUID:     uuid,
		Name:     sess.Name(),
		SkinID:   skinID,
		Skin:     skin,
	})
	for _, other := range others {
		if other == sess || other.State() != StateSpawned {
			continue
		}
		ouuid, oskinID, oskin := other.Profile()
		listEntries = append(listEntries, packet.PlayerListEntry{
			EntityID: other.EntityID,
			UUID:     ouuid,
			Name:     other.Name(),
			SkinID:   oskinID,
			Skin:     oskin,
		})
	}
	l.sendPackets(sess, packet.PlayerListAddBatch(listEntries))

	for _, other := range others {
		if other == sess || other.State() != StateSpawned {
			continue
		}
		if other.WorldName() == sess.WorldName() {
			ox, oy, oz := other.Position()
			oyaw, opitch := other.Rotation()
			ouuid, _, _ := other.Profile()
			l.sendPackets(sess,
				packet.AddPlayer(other.EntityID, ouuid, other.Name(), ox, oy, oz, oyaw, opitch),
				packet.SetEntityFlags(other.EntityID, other.playerFlags()),
				packet.MobArmorEquipment(other.EntityID, other.ArmorSnapshot()),
				l.heldEquipmentPacket(other),
				l.offhandEquipmentPacket(other),
			)
		}
	}

	logger.Debug("Spawned %s to %d players", sess.Name(), len(others)-1)
}

func (l *Engine) announceQuit(sess *Session) {
	uuid, _, _ := sess.Profile()
	l.broadcast(packet.RemoveEntity(int32(sess.EntityID)), packet.PlayerListRemove(sess.EntityID, uuid))
}

func (l *Engine) broadcastMove(sess *Session) {
	if sess.State() != StateSpawned {
		return
	}

	if l.sessions.count() < 2 {
		return
	}

	x, y, z := sess.Position()
	yaw, pitch := sess.Rotation()

	l.broadcastWorldExcept(sess.WorldName(), sess, packet.MovePlayer(sess.EntityID, x, y, z, yaw, pitch))
}

func (m *sessionManager) claimName(sess *Session, name string) bool {
	if m == nil || sess == nil || name == "" {
		return false
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.list[sess.Key] != sess || sess.isClosed() {
		return false
	}
	for _, other := range m.list {
		if other == sess || other.isClosed() {
			continue
		}
		if strings.EqualFold(other.Name(), name) {
			return false
		}
	}
	sess.setName(name)
	return true
}

func (l *Engine) respawnPlayerForViewers(sess *Session) {
	if l.sessions == nil || sess == nil {
		return
	}
	x, y, z := sess.Position()
	yaw, pitch := sess.Rotation()
	uuid, _, _ := sess.Profile()
	worldName := sess.WorldName()
	for _, viewer := range l.sessions.all() {
		if viewer == nil || viewer == sess || viewer.State() != StateSpawned || viewer.isClosed() {
			continue
		}
		if worldName != "" && viewer.WorldName() != "" && !strings.EqualFold(viewer.WorldName(), worldName) {
			l.sendPackets(viewer, packet.RemoveEntity(int32(sess.EntityID)))
			continue
		}
		l.sendPackets(viewer,
			packet.RemoveEntity(int32(sess.EntityID)),
			packet.AddPlayer(sess.EntityID, uuid, sess.Name(), x, y, z, yaw, pitch),
			packet.SetEntityFlags(sess.EntityID, sess.playerFlags()),
			packet.MobArmorEquipment(sess.EntityID, sess.ArmorSnapshot()),
			l.heldEquipmentPacket(sess),
			l.offhandEquipmentPacket(sess),
		)
	}
}
