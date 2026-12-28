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

	"ControCarro/config"
	"ControCarro/logger"
	"ControCarro/network"
	"ControCarro/packet"
	"ControCarro/world"
)

const SendEntityData = true

func clientFriendlyGameMode(gm int32) int32 {
	gm &= 3
	if gm == 3 {
		return 1
	}
	return gm
}

func (l *Engine) syncSpectatorFlight(sess *Session) {
	if sess.GameMode() != 3 || sess.isClosed() {
		return
	}
	x, y, z := sess.Position()
	yaw, pitch := sess.Rotation()
	sess.setOnGround(false)
	sess.lockMovementTo(x, y, z)
	l.sendPackets(sess, packet.MovePlayerWithState(sess.EntityID, x, y, z, yaw, pitch, packet.MovePlayerModeTeleport, false))
	y += 0.1
	sess.setPosition(x, y, z, yaw, pitch)
	sess.setOnGround(false)
	sess.lockMovementTo(x, y, z)
	l.sendPackets(sess, packet.MovePlayerWithState(sess.EntityID, x, y, z, yaw, pitch, packet.MovePlayerModeTeleport, false))
}

func (l *Engine) sendGameMode(sess *Session, gm int32) {
	sess.setGameMode(gm)

	l.sendPackets(sess, packet.SetPlayerGameType(clientFriendlyGameMode(gm)))
	l.sendPackets(sess, packet.AdventureSettings(gm, isAdmin(sess)))
	if gm == 3 {
		l.syncSpectatorFlight(sess)
	}

	if gm == 1 {
		l.sendCreativeInventory(sess)
	} else {
		l.sendInventoryContent(sess)
	}

	go func() {
		defer func() {
			if r := recover(); r != nil {
				logger.Warn("Recovered from panic in sendGameMode: %v", r)
			}
		}()

		time.Sleep(200 * time.Millisecond)

		if sess.isClosed() {
			return
		}

		l.sendPackets(sess, packet.AdventureSettings(gm, isAdmin(sess)))

		if gm == 1 {
			l.sendCreativeInventory(sess)
		}
	}()
}

func startGameInfo(sess *Session) packet.StartGameInfo {
	x, y, z := sess.Position()
	yaw, pitch := sess.Rotation()

	generatorName, _, worldSeed := world.Default.GeneratorInfo()
	generator := int32(1)
	if strings.EqualFold(generatorName, "flat") {
		generator = 2
	}

	return packet.StartGameInfo{
		EntityID:      sess.EntityID,
		GameMode:      clientFriendlyGameMode(sess.GameMode()),
		X:             x,
		Y:             y,
		Z:             z,
		Yaw:           yaw,
		Pitch:         pitch,
		WorldGameMode: clientFriendlyGameMode(int32(config.Properties.GameMode)),
		Difficulty:    int32(config.Properties.Difficulty),
		Seed:          int32(worldSeed),
		Dimension:     sess.Dimension(),
		Generator:     generator,
		LevelName:     config.Properties.LevelName,
	}
}

func (l *Engine) sendCreativeInventory(sess *Session) {
	pk := network.CreativeInventoryPacket(sess.EntityID)
	if pk == nil {
		return
	}
	l.sendPackets(sess, pk)
}

func (l *Engine) handleGameTypeRequest(sess *Session) {
	gm := sess.GameMode()

	logger.Debug("%s tried to change gamemode from the game menu", sess.Name())

	l.sendPackets(
		sess,
		packet.SetPlayerGameType(clientFriendlyGameMode(gm)),
		packet.AdventureSettings(gm, isAdmin(sess)),
	)
}
