//   _____            _             _____
//  / ____|          | |           / ____|
// | |     ___  _ __ | |_ _ __ ___| |     __ _ _ __ _ __ ___
// | |    / _ \| '_ \| __| '__/ _ \ |    / _` | '__| '__/ _ \
// | |___| (_) | | | | |_| | | (_) | |___| (_| | |  | | | (_) |
//  \_____\___/|_| |_|\__|_|  \___/ \_____\__,_|_|  |_|  \___/
// author: vk.com/kamacyta

package server

import (
	"ControCarro/entity"
	"ControCarro/mobs"
	"ControCarro/packet"
	"ControCarro/world"
	"math"
	"math/rand"
)

func (l *Engine) mobArrowHit(a *entity.Arrow) bool {
	if l.mobs == nil || a == nil {
		return false
	}
	for _, m := range l.mobs.Snapshot() {
		if int64(m.ID) == a.OwnerEID || !m.Living() {
			continue
		}
		def, _ := mobs.Info(m.Type)
		dx, dz := a.X-m.X, a.Z-m.Z
		if math.Abs(float64(dx)) > float64(def.Width*.5+.3) || math.Abs(float64(dz)) > float64(def.Width*.5+.3) || a.Y < m.Y-.25 || a.Y > m.Y+def.Height+.25 {
			continue
		}
		amount := float32(math.Sqrt(float64(a.VX*a.VX+a.VY*a.VY+a.VZ*a.VZ))) * a.Damage
		if amount < 1 {
			amount = 1
		}
		l.damageMobByProjectile(m.ID, amount, a.OwnerEID, a.VX, a.VZ)
		if a.Flame {
			if updated, ok := l.mobs.Update(m.ID, func(curr *mobs.Mob) {
				if curr.FireTicks < 100 {
					curr.FireTicks = 100
				}
			}); ok && updated.Living() {
				l.broadcastVisibleMob(m.ID, packet.MobMetadataState(updated.ID, updated.Baby, updated.Sheared, true, updated.WoolColor, updated.Type == mobs.Sheep, updated.LoveTicks > 0, updated.FuseTicks > 0, updated.Moving))
			}
		}
		if a.Punch > 0 {
			for p := int16(0); p < a.Punch; p++ {
				if curr, ok := l.mobs.Get(m.ID); ok && curr.Living() {
					if pushed, ok := mobKnockback(curr, a.X-a.VX, a.Z-a.VZ); ok {
						l.mobs.Update(m.ID, func(x *mobs.Mob) { x.X, x.Z = pushed.X, pushed.Z; x.KnockbackTicks = 6 })
						l.broadcastVisibleMob(m.ID, packet.MoveEntityRotation(m.ID, pushed.X, pushed.Y, pushed.Z, pushed.Yaw, 0, true))
					}
				}
			}
		}
		l.broadcastInWorldNear(world.Default, a.X, a.Z, 64, packet.LevelSoundEvent(packet.SoundBowHit, a.X, a.Y, a.Z, int32(m.Type), 1))
		return true
	}
	return false
}

func (l *Engine) damageMobByProjectile(id int32, damage float32, from int64, vx, vz float32) {
	if l.mobs == nil {
		return
	}
	var playerAttacker *Session
	if l.sessions != nil {
		for _, s := range l.sessions.all() {
			if s != nil && s.EntityID == from && !s.isClosed() {
				playerAttacker = s
				break
			}
		}
	}
	m, ok := l.mobs.Update(id, func(m *mobs.Mob) {
		m.Health -= damage
		if playerAttacker != nil {
			if m.Type == mobs.Spider {
				m.AngryTicks = 2400
			}
			if mobs.IsPassive(m.Type) {
				px, _, pz := playerAttacker.Position()
				startMobPanic(m, px, pz, 60+int32(rand.Intn(41)))
			} else {
				m.TargetID = from
			}
		} else if mobs.IsPassive(m.Type) {

			startMobPanic(m, m.X-vx, m.Z-vz, 60+int32(rand.Intn(41)))
		}
		m.NavTicks = 0
	})
	if !ok {
		return
	}
	l.broadcastVisibleMob(m.ID, packet.EntityEvent(int64(m.ID), packet.EntityEventHurt, 0), packet.MobHealth(m.ID, maxFloat(m.Health, 0), m.MaxHealth()))
	if m.Health <= 0 {
		l.removeMob(m, true)
		return
	}

	length := float32(math.Hypot(float64(vx), float64(vz)))
	if length > .0001 {
		dx, dz := vx/length*.26, vz/length*.26
		if mobWorldClear(m, m.X+dx, m.Y, m.Z+dz) {
			l.mobs.Update(m.ID, func(curr *mobs.Mob) {
				curr.X += dx
				curr.Z += dz
				curr.KnockbackTicks = 4
			})
			l.broadcastVisibleMob(m.ID, packet.SetEntityMotion(int64(m.ID), dx, .13, dz),
				packet.MoveEntityRotation(m.ID, m.X+dx, m.Y, m.Z+dz, m.Yaw, 0, true))
		}
	}
}

func (l *Engine) projectileKnockbackPlayer(target *Session, a *entity.Arrow) {
	if a == nil || target == nil {
		return
	}
	dx, dz := a.VX, a.VZ
	length := float32(math.Hypot(float64(dx), float64(dz)))
	if length < .001 {
		return
	}
	scale := float32(.34) + float32(a.Punch)*.28
	vx, vz := dx/length*scale, dz/length*scale
	target.setMotion(vx, .12+float32(a.Punch)*.06, vz)
	l.broadcast(packet.SetEntityMotion(target.EntityID, vx, .12+float32(a.Punch)*.06, vz))
}
