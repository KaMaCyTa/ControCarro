//   _____            _             _____
//  / ____|          | |           / ____|
// | |     ___  _ __ | |_ _ __ ___| |     __ _ _ __ _ __ ___
// | |    / _ \| '_ \| __| '__/ _ \ |    / _` | '__| '__/ _ \
// | |___| (_) | | | | |_| | | (_) | |___| (_| | |  | | | (_) |
//  \_____\___/|_| |_|\__|_|  \___/ \_____\__,_|_|  |_|  \___/
// author: vk.com/kamacyta

package server

import (
	"math"
	"strings"
	"time"

	ccapi "ControCarro/api"
	"ControCarro/combat"
	"ControCarro/item"
	"ControCarro/logger"
	"ControCarro/packet"
	"ControCarro/protocol"
)

const (
	interactRightClick = 1
	interactLeftClick  = 2
	meleeReach         = 5.0
)

func (l *Engine) handleInteract(sess *Session, packetData []byte) {
	if len(packetData) < 3 || sess.IsDead() || sess.State() != StateSpawned {
		return
	}
	stream := protocol.NewReader(packetData[1:])
	action := stream.Byte()
	targetID := int64(stream.SignedVarInt())
	if stream.Err() != nil {
		return
	}
	if targetID == sess.EntityID {
		return
	}
	if action == interactRightClick {
		if l.handleNPCInteract(sess, targetID) {
			return
		}
		if l.handleVehicleInteract(sess, targetID, false) {
			return
		}
		if l.interactMob(sess, int32(targetID)) {
			return
		}
	}
	if action != interactLeftClick {
		return
	}
	if l.handleNPCInteract(sess, targetID) {
		sess.cancelMissedSwingSound()
		l.broadcastArmSwing(sess)
		return
	}
	if l.handleVehicleInteract(sess, targetID, true) {
		sess.cancelMissedSwingSound()
		l.broadcastArmSwing(sess)
		return
	}
	if l.mobHit(sess, int32(targetID)) {
		sess.cancelMissedSwingSound()
		l.broadcastArmSwing(sess)
		return
	}
	target := l.sessions.byEntityID(targetID)
	if target == nil || target.IsDead() || target.State() != StateSpawned {
		return
	}
	if sess.WorldName() != "" && target.WorldName() != "" && !strings.EqualFold(sess.WorldName(), target.WorldName()) {
		return
	}

	sx, sy, sz := sess.Position()
	tx, ty, tz := target.Position()
	dx, dy, dz := float64(tx-sx), float64(ty-sy), float64(tz-sz)
	if dx*dx+dy*dy+dz*dz > meleeReach*meleeReach {
		logger.Debug("%s tried to hit %s from out of reach", sess.Name(), target.Name())
		return
	}
	sess.cancelMissedSwingSound()
	l.broadcastArmSwing(sess)
	if sess.GameMode() == 3 {
		return
	}
	if target.GameMode() == 1 || target.GameMode() == 3 || !l.gameRuleBool("pvp") {
		l.broadcast(packet.PlaySound("game.player.attack.nodamage", tx, ty+1, tz, 1, 1))
		return
	}

	held := sess.HeldItem()
	dmg, isCrit := meleeDamageWithModifiers(sess, held, combat.AttackDamage(held.ID), nil)
	if l.apiRuntime != nil {
		ev := &ccapi.EntityDamageByEntityEvent{
			AttackerName: sess.Name(),
			AttackerEID:  sess.EntityID,
			VictimName:   target.Name(),
			VictimEID:    target.EntityID,
			Amount:       dmg,
		}
		l.apiRuntime.Events.EmitEntityDamageByEntity(ev)
		if ev.Cancelled() {
			return
		}
		dmg = ev.Amount
	}
	kb := float32(0.4)
	if kbLvl := held.EnchantmentLevel(item.EnchKnockback); kbLvl > 0 {
		kb += float32(kbLvl) * 0.35
	}
	if sess.Sprinting() {
		kb += 0.35
		sess.setSprinting(false)
	}
	src := combat.Source{Cause: combat.CauseEntityAttack, Amount: dmg, AttackerEID: sess.EntityID, Knockback: kb}
	if !l.damagePlayerSource(target, src, "был убит игроком "+sess.Name()) {
		l.broadcast(packet.PlaySound("game.player.attack.nodamage", tx, ty+1, tz, 1, 1))
		return
	}
	if isCrit {
		l.broadcast(packet.Animate(target.EntityID, 4))
	}
	if fa := held.EnchantmentLevel(item.EnchFireAspect); fa > 0 {
		l.ignitePlayer(target, int32(fa)*4)
	}

	length := math.Hypot(dx, dz)
	if length < 0.001 {
		yaw, _ := sess.Rotation()
		rad := float64(yaw) * math.Pi / 180
		dx, dz = -math.Sin(rad), math.Cos(rad)
		length = 1
	}
	kx := float32(dx/length) * src.Knockback
	kz := float32(dz/length) * src.Knockback
	target.grantMotionGrace(900 * time.Millisecond)
	l.sendPackets(target, packet.SetEntityMotion(target.EntityID, kx, 0.4, kz))
	l.broadcastExcept(target, packet.SetEntityMotion(target.EntityID, kx, 0.4, kz))

	if cost := item.CombatDurabilityCost(held.ID); cost > 0 && sess.GameMode() == 0 && item.UnbreakingConsumesDurability(held, false, nil) {
		after, changed, _ := sess.damageHeld(cost)
		if changed {
			l.sendInventorySlot(sess, sess.HeldSlot(), after)
		}
	}
	l.applyExhaustion(sess, exhaustionAttack)
}

func (l *Engine) handleAnimate(sess *Session, packetData []byte) {
	if len(packetData) < 2 || sess.IsDead() {
		return
	}
	stream := protocol.NewReader(packetData[1:])
	action := stream.SignedVarInt()
	_ = stream.SignedVarInt()
	if stream.Err() != nil {
		return
	}

	if action == 1 && l.broadcastArmSwing(sess) {

		now := time.Now()
		if !sess.swingSoundSuppressed(now) {
			sess.queueMissedSwingSound(now)
		}
	}
}

func (l *Engine) startBowIfNeeded(sess *Session) {
	if sess.HeldItem().ID == 261 {
		sess.startBowUse(time.Now())
	}
}
