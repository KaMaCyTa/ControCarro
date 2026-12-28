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
	"ControCarro/logger"
	"ControCarro/packet"
	"ControCarro/playerdata"
	"ControCarro/world"
)

func (s *Session) snapshotData() playerdata.Data {
	inv := s.inventoryStore().Snapshot()
	armor := s.inventoryStore().ArmorSnapshot()
	_, skinID, skinData := s.Profile()
	s.mu.Lock()
	defer s.mu.Unlock()

	effects := make([]playerdata.Effect, 0, len(s.effects))
	for _, effect := range s.effects {
		effects = append(effects, effect)
	}
	achievements := make(map[string]bool, len(s.achievements))
	for name, value := range s.achievements {
		achievements[name] = value
	}
	levelName := s.worldName
	if levelName == "" {
		levelName = s.levelName
	}
	if levelName == "" {
		levelName = config.Properties.LevelName
	}
	spawnLevel := levelName

	return playerdata.Data{
		FirstPlayed:    s.firstPlayed,
		LastPlayed:     s.lastPlayed,
		NameTag:        s.name,
		Level:          levelName,
		X:              s.x,
		Y:              s.y,
		Z:              s.z,
		MotionX:        s.motionX,
		MotionY:        s.motionY,
		MotionZ:        s.motionZ,
		Yaw:            s.yaw,
		Pitch:          s.pitch,
		GameMode:       s.gameMode,
		Health:         s.health,
		MaxHealth:      packet.MaxHealth,
		Absorption:     s.absorption,
		Food:           s.food,
		Saturation:     s.saturation,
		Exhaustion:     s.exhaustion,
		FoodTickTimer:  s.foodTickTimer,
		FallDistance:   s.fallDistance,
		Fire:           s.fireTicks,
		Air:            s.air,
		OnGround:       s.onGround,
		Invulnerable:   s.invulnerable,
		SpawnLevel:     spawnLevel,
		SpawnX:         s.spawnX,
		SpawnY:         s.spawnY,
		SpawnZ:         s.spawnZ,
		HasSpawn:       s.hasSpawn,
		Inventory:      inv,
		Armor:          armor,
		Hotbar:         s.hotbar,
		SelectedHotbar: s.selectedHotbar,
		Offhand:        s.offhand,
		EnderChest:     s.enderChest,
		XpLevel:        s.xpLevel,
		XpTotal:        s.xpTotal,
		XpProgress:     s.xpProgress,
		XpSeed:         s.xpSeed,
		Effects:        effects,
		Achievements:   achievements,
		SkinID:         skinID,
		SkinData:       skinData,
	}
}

func (s *Session) restoreData(d playerdata.Data) {
	s.inventoryStore().Load(d.Inventory)
	s.inventoryStore().LoadArmor(d.Armor)
	s.mu.Lock()
	s.x, s.y, s.z = d.X, d.Y, d.Z
	s.motionX, s.motionY, s.motionZ = d.MotionX, d.MotionY, d.MotionZ
	s.yaw, s.pitch = d.Yaw, d.Pitch
	s.gameMode = d.GameMode
	s.firstPlayed = d.FirstPlayed
	s.lastPlayed = d.LastPlayed
	s.levelName = d.Level
	if mw, ok := world.Worlds.Get(d.Level); ok && mw != nil {
		s.worldName = mw.Name
		s.dimension = int32(mw.Dimension)
	} else {
		if primary := world.Worlds.Primary(); primary != nil {
			s.worldName = primary.Name
			s.dimension = int32(primary.Dimension)
		} else {
			s.worldName = config.Properties.LevelName
			s.dimension = 0
		}
		if d.Level != "" && d.Level != s.worldName {
			s.x, s.y, s.z = SpawnX, spawnY(), SpawnZ
		}
	}

	if d.Health <= 0 {
		s.health = packet.MaxHealth
	} else {
		s.health = d.Health
	}

	s.food = clampFood(d.Food)
	s.saturation = clampFood(d.Saturation)
	if s.saturation > s.food {
		s.saturation = s.food
	}
	s.exhaustion = d.Exhaustion
	if s.exhaustion < 0 || s.exhaustion >= exhaustionThreshold {
		s.exhaustion = 0
	}
	s.foodTickTimer = d.FoodTickTimer
	if s.foodTickTimer < 0 {
		s.foodTickTimer = 0
	}

	s.spawnX, s.spawnY, s.spawnZ = d.SpawnX, d.SpawnY, d.SpawnZ
	s.hasSpawn = d.HasSpawn

	for i := int32(0); i < 9; i++ {
		mapped := d.Hotbar[i]
		if mapped < -1 || mapped >= 36 {
			mapped = i
		}
		s.hotbar[i] = mapped
	}
	s.selectedHotbar = d.SelectedHotbar
	if s.selectedHotbar < 0 || s.selectedHotbar >= 9 {
		s.selectedHotbar = 0
	}
	s.heldSlot = s.hotbar[s.selectedHotbar]

	s.air = d.Air
	if s.air < 0 {
		s.air = 0
	}
	if s.air > MaxAir {
		s.air = MaxAir
	}
	s.fireTicks = d.Fire
	if s.fireTicks < 0 {
		s.fireTicks = 0
	}
	s.fallDistance = d.FallDistance
	if s.fallDistance < 0 {
		s.fallDistance = 0
	}
	s.fallFrom = d.Y + s.fallDistance
	s.onGround = d.OnGround
	s.invulnerable = d.Invulnerable
	s.dead = false

	s.xpLevel = d.XpLevel
	if s.xpLevel < 0 {
		s.xpLevel = 0
	}
	s.xpTotal = d.XpTotal
	if s.xpTotal < 0 {
		s.xpTotal = 0
	}
	s.xpProgress = d.XpProgress
	if s.xpProgress < 0 {
		s.xpProgress = 0
	}
	if s.xpProgress > 1 {
		s.xpProgress = 1
	}
	if d.XpSeed != 0 {
		s.xpSeed = d.XpSeed
	}

	s.absorption = d.Absorption
	if s.absorption < 0 {
		s.absorption = 0
	}
	if s.absorption > 8 {
		s.absorption = 8
	}
	s.offhand = d.Offhand
	s.enderChest = d.EnderChest
	s.effects = make(map[int32]playerdata.Effect, len(d.Effects))
	for _, effect := range d.Effects {
		if effect.ID > 0 && effect.Duration > 0 {
			s.effects[effect.ID] = effect
		}
	}
	if _, ok := s.effects[effectAbsorption]; !ok {
		s.absorption = 0
	}
	s.achievements = make(map[string]bool, len(d.Achievements))
	for name, value := range d.Achievements {
		s.achievements[name] = value
	}
	s.mu.Unlock()
}

func clampFood(v float32) float32 {
	if v < 0 {
		return 0
	}
	if v > MaxFood {
		return MaxFood
	}
	return v
}

func (l *Engine) savePlayer(sess *Session) {
	_ = playerdata.Save(sess.Identity(), sess.snapshotData())
}

func (l *Engine) saveAllPlayers() {
	for _, s := range l.sessions.all() {
		if s.State() == StateSpawned {
			l.savePlayer(s)
		}
	}
}

func restorePlayerFromDisk(sess *Session, identity string) bool {
	data, ok := playerdata.Load(identity)
	if !ok {
		return true
	}
	sess.restoreData(data)
	if ensureNotStuck(sess) {
		logger.Info("%s was stuck in terrain, moved to the surface", identity)
	}
	logger.Debug("Player data loaded for %s (x=%.1f y=%.1f z=%.1f, gamemode=%d, items=%d)", identity, data.X, data.Y, data.Z, data.GameMode, playerdata.CountItems(data.Inventory))
	return false
}
