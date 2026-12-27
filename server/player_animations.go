//   _____            _             _____
//  / ____|          | |           / ____|
// | |     ___  _ __ | |_ _ __ ___| |     __ _ _ __ _ __ ___
// | |    / _ \| '_ \| __| '__/ _ \ |    / _` | '__| '__/ _ \
// | |___| (_) | | | | |_| | | (_) | |___| (_| | |  | | | (_) |
//  \_____\___/|_| |_|\__|_|  \___/ \_____\__,_|_|  |_|  \___/
// author: vk.com/kamacyta

package server

import (
	"ControCarro/packet"
	"time"
)

const (
	armSwingCooldown = 110 * time.Millisecond
	missedSwingDelay = 100 * time.Millisecond
)

func (l *Engine) broadcastArmSwing(sess *Session) bool {
	if sess == nil || sess.State() != StateSpawned || sess.IsDead() || sess.isClosed() || l.sessions == nil {
		return false
	}
	now := time.Now()
	sess.mu.Lock()
	if now.Sub(sess.lastArmSwing) < armSwingCooldown {
		sess.mu.Unlock()
		return false
	}
	sess.lastArmSwing = now
	sess.mu.Unlock()
	l.broadcastExcept(sess, packet.Animate(sess.EntityID, 1))
	return true
}

func (s *Session) queueMissedSwingSound(now time.Time) {
	s.mu.Lock()
	s.pendingMissedSwingSound = now.Add(missedSwingDelay)
	s.mu.Unlock()
}

func (s *Session) cancelMissedSwingSound() {
	if s == nil {
		return
	}
	s.mu.Lock()
	s.pendingMissedSwingSound = time.Time{}
	s.mu.Unlock()
}

func (s *Session) suppressSwingSound(d time.Duration) {
	if s == nil {
		return
	}
	until := time.Now().Add(d)
	s.mu.Lock()
	s.pendingMissedSwingSound = time.Time{}
	if until.After(s.suppressSwingUntil) {
		s.suppressSwingUntil = until
	}
	s.mu.Unlock()
}

func (s *Session) swingSoundSuppressed(now time.Time) bool {
	if s == nil {
		return false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return now.Before(s.suppressSwingUntil) || s.foodUseArmed || s.bowUseArmed
}

func (s *Session) popMissedSwingSound(now time.Time) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.pendingMissedSwingSound.IsZero() || now.Before(s.pendingMissedSwingSound) {
		return false
	}
	s.pendingMissedSwingSound = time.Time{}
	return true
}

func (l *Engine) broadcastBlockSwing(sess *Session) {
	if sess != nil {
		sess.cancelMissedSwingSound()
	}
	l.broadcastArmSwing(sess)
}

func (l *Engine) tickMissedSwingSounds(sessions []*Session, now time.Time) {
	for _, sess := range sessions {
		if sess == nil || !sess.popMissedSwingSound(now) || sess.isClosed() || sess.IsDead() || sess.State() != StateSpawned || sess.GameMode() == 3 {
			continue
		}
		x, y, z := sess.Position()
		l.broadcast(packet.PlaySound("game.player.attack.nodamage", x, y+1, z, 1, 1))
	}
}
