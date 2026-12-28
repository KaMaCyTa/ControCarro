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
	"sync"
	"time"

	"ControCarro/config"
	"ControCarro/inventory"
	"ControCarro/item"
	"ControCarro/packet"
	"ControCarro/playerdata"
	"ControCarro/raknet"
)

type SessionState int

const (
	StateConnecting SessionState = iota
	StateConnected
	StateSpawned
)

type Session struct {
	mu sync.Mutex

	Conn *raknet.Conn

	Key      string
	EntityID int64

	state SessionState

	name           string
	displayName    string
	nameTag        string
	worldName      string
	dimension      int32
	identity       string
	xuid           string
	authenticated  bool
	clientProtocol int32
	clientVersion  string
	gameMode       int32
	uuid           [16]byte
	hasUUID        bool
	skinID         string
	skinData       []byte

	firstPlayed int64
	lastPlayed  int64
	levelName   string

	inv            *inventory.Inventory
	ledger         *inventory.Ledger
	txMu           sync.Mutex
	pendingTx      []*inventoryTransaction
	ledgerLastPut  time.Time
	heldSlot       int32
	selectedHotbar int32
	hotbar         [9]int32
	sneaking       bool
	gliding        bool
	underwater     bool

	air       int32
	fireTicks int32

	furnaceX, furnaceY, furnaceZ    int32
	furnaceOpen                     bool
	extraOpen                       bool
	extraID, extraX, extraY, extraZ int32
	virtualChest                    *virtualChestSession
	virtualChestClosingUntil        time.Time
	virtualChestLastClick           time.Time
	bossBars                        map[string]int64
	portalTicks                     int32
	portalCooldownUntil             time.Time
	dimChangingUntil                time.Time
	ridingEntityID                  int64
	anvilItems                      [3]item.Stack
	enchantItems                    [2]item.Stack
	containerWindowID               byte
	containerWindowSeq              byte
	containerEpoch                  uint64

	sleeping  bool
	sprinting bool
	scale     float32
	invisible bool
	immobile  bool
	allowFly  bool
	flying    bool
	maxHealth float32

	spawnX, spawnY, spawnZ int32
	hasSpawn               bool

	food          float32
	saturation    float32
	exhaustion    float32
	foodTickTimer int32

	foodUseArmed    bool
	eatingItemID    int32
	eatingDamage    int32
	eatingSlot      int32
	eatingStarted   time.Time
	lastFoodConsume time.Time

	chestOpen     bool
	chestOpenedAt time.Time
	chestX        int32
	chestY        int32
	chestZ        int32

	x, y, z                   float32
	motionX, motionY, motionZ float32
	yaw                       float32
	pitch                     float32
	movementYSize             float64
	moveRateLimit             int
	moveRateInitialised       bool
	moveRateExceeded          bool
	forceMoveSync             bool
	forceMoveSyncUntil        time.Time
	lastMoveRejectAt          time.Time
	forceMoveX                float32
	forceMoveY                float32
	forceMoveZ                float32

	lastChunkX   int32
	lastChunkZ   int32
	viewDistance int32
	visibleMobs  map[int32]bool
	mobSyncReady bool
	sentChunks   map[[2]int32]bool
	queuedChunks map[[2]int32]bool
	chunkQueue   [][2]int32

	spawnStarted bool
	acceptSent   bool
	loggedIn     bool

	health                  float32
	absorption              float32
	regenTick               int32
	poisonTick              int32
	witherTick              int32
	satTick                 int32
	motionGraceUntil        time.Time
	airHoverTicks           int32
	acViolations            int32
	invulnerable            bool
	lastDamage              time.Time
	invulnerableUntil       time.Time
	bowUseStarted           time.Time
	bowUseArmed             bool
	lastArmSwing            time.Time
	pendingMissedSwingSound time.Time
	suppressSwingUntil      time.Time
	enchantExtraLapisMax    int32
	lastEnchantClose        time.Time
	lastEnchantX            int32
	lastEnchantY            int32
	lastEnchantZ            int32
	lastAnvilClose          time.Time
	lastAnvilX              int32
	lastAnvilY              int32
	lastAnvilZ              int32
	fallFrom                float32
	fallDistance            float32
	onGround                bool
	dead                    bool

	xpLevel    int32
	xpTotal    int32
	xpProgress float32
	xpSeed     int32
	xpPickupAt time.Time

	offhand      item.Stack
	enderChest   [playerdata.EnderChestSlots]item.Stack
	effects      map[int32]playerdata.Effect
	achievements map[string]bool

	breakActive            bool
	breakX, breakY, breakZ int32
	breakBlockID           int32
	breakHeldID            int32
	breakStarted           time.Time
	breakTicks             int32

	floodWindowStart time.Time
	floodCount       int
	floodWarned      bool
}

func NewSession(conn *raknet.Conn, entityID int64, gameMode int32, viewDistance int32) *Session {
	s := &Session{
		Conn:     conn,
		Key:      conn.Addr().String(),
		EntityID: entityID,

		state:    StateConnecting,
		gameMode: gameMode,
		inv:      inventory.New(),
		ledger:   inventory.NewLedger(),

		x: SpawnX,
		y: spawnY(),
		z: SpawnZ,

		lastChunkX:   999999,
		lastChunkZ:   999999,
		viewDistance: viewDistance,

		containerWindowSeq: 2,
		sentChunks:         make(map[[2]int32]bool),
		visibleMobs:        make(map[int32]bool),
		queuedChunks:       make(map[[2]int32]bool),

		air:                 MaxAir,
		food:                MaxFood,
		saturation:          MaxFood,
		health:              packet.MaxHealth,
		fallFrom:            spawnY(),
		onGround:            true,
		moveRateLimit:       movementInitialBudget,
		moveRateInitialised: true,
		firstPlayed:         time.Now().UnixMilli(),
		xpSeed:              int32(time.Now().UnixNano() ^ entityID),
		effects:             make(map[int32]playerdata.Effect),
		achievements:        make(map[string]bool),
	}
	for i := int32(0); i < 9; i++ {
		s.hotbar[i] = i
	}
	s.heldSlot = 0
	return s
}

func (s *Session) touch() {
	s.Conn.Touch()
}

func (s *Session) idleFor(now time.Time) time.Duration {
	return s.Conn.IdleFor(now)
}

func (s *Session) markClosed() bool {
	return s.Conn.MarkClosed()
}

func (s *Session) isClosed() bool {
	return s.Conn == nil || s.Conn.IsClosed()
}

func (s *Session) markAcceptSent() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.acceptSent {
		return false
	}
	s.acceptSent = true
	return true
}

func (s *Session) beginSpawn() bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.spawnStarted {
		return false
	}

	s.spawnStarted = true

	return true
}

func (s *Session) LoggedIn() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.loggedIn
}

func (s *Session) beginLogin() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.loggedIn || s.state == StateSpawned {
		return false
	}
	s.loggedIn = true
	return true
}

const (
	MaxAir = 400

	airPerCheck = 10

	airDrowningFloor = -80
)

const (
	floodWindow = 10 * time.Second
	floodLimit  = 12
)

func (s *Session) allowAction() bool {
	cooldownMs := config.Core.Chat.CooldownMs
	if cooldownMs <= 0 {
		return true
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now()
	window := time.Duration(cooldownMs) * time.Millisecond * floodLimit
	if window < time.Second {
		window = time.Second
	}

	if now.Sub(s.floodWindowStart) > window {
		s.floodWindowStart = now
		s.floodCount = 0
		s.floodWarned = false
	}

	s.floodCount++

	return s.floodCount <= floodLimit
}

func (s *Session) floodWarnOnce() bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.floodWarned {
		return false
	}

	s.floodWarned = true

	return true
}

func (s *Session) State() SessionState {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.state
}

func (s *Session) setState(v SessionState) {
	s.mu.Lock()
	s.state = v
	s.mu.Unlock()
}

func (s *Session) Name() string {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.name == "" {
		return s.Key
	}

	return s.name
}

func (s *Session) setName(v string) {
	s.mu.Lock()
	s.name = v
	s.mu.Unlock()
}

func (s *Session) DisplayName() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.displayName != "" {
		return s.displayName
	}
	if s.name != "" {
		return s.name
	}
	return s.Key
}

func (s *Session) SetDisplayName(v string) {
	s.mu.Lock()
	s.displayName = v
	s.mu.Unlock()
}

func (s *Session) NameTag() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.nameTag != "" {
		return s.nameTag
	}
	if s.name != "" {
		return s.name
	}
	return s.Key
}

func (s *Session) SetNameTag(v string) {
	s.mu.Lock()
	s.nameTag = v
	s.mu.Unlock()
}

func (s *Session) WorldName() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.worldName == "" {
		return worldDirectoryName()
	}
	return s.worldName
}

func (s *Session) setWorld(name string, dim int32) {
	s.mu.Lock()
	s.worldName = name
	s.dimension = dim
	s.mu.Unlock()
}

func (s *Session) Dimension() int32 {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.dimension
}

func (s *Session) IP() string {
	if s.Conn != nil && s.Conn.Addr() != nil && s.Conn.Addr().IP != nil {
		return s.Conn.Addr().IP.String()
	}
	if i := strings.LastIndexByte(s.Key, ':'); i > 0 {
		return s.Key[:i]
	}
	return s.Key
}

func (s *Session) Identity() string {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.identity == "" {
		return s.name
	}

	return s.identity
}

func (s *Session) setIdentity(v string, authenticated bool) {
	s.mu.Lock()
	s.identity = v
	s.authenticated = authenticated
	s.mu.Unlock()
}

func (s *Session) setXUID(v string) {
	s.mu.Lock()
	s.xuid = v
	s.mu.Unlock()
}

func (s *Session) XUID() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.xuid
}

func (s *Session) Authenticated() bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.authenticated
}

func (s *Session) setProfile(uuid []byte, skinID string, skinData []byte) {
	s.mu.Lock()
	if len(uuid) == 16 {
		copy(s.uuid[:], uuid)
		s.hasUUID = true
	} else {
		s.hasUUID = false
	}
	s.skinID = skinID
	s.skinData = append(s.skinData[:0], skinData...)
	s.mu.Unlock()
}

func (s *Session) Profile() (uuid []byte, skinID string, skinData []byte) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.hasUUID {
		uuid = append([]byte(nil), s.uuid[:]...)
	}
	skinID = s.skinID
	skinData = append([]byte(nil), s.skinData...)
	return
}

func (s *Session) GameMode() int32 {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.gameMode
}

func (s *Session) setGameMode(v int32) {
	s.mu.Lock()
	s.gameMode = v
	s.mu.Unlock()
}

func (s *Session) Position() (float32, float32, float32) {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.x, s.y, s.z
}

func (s *Session) setPosition(x, y, z, yaw, pitch float32) {
	s.mu.Lock()
	s.x, s.y, s.z = x, y, z
	s.yaw, s.pitch = yaw, pitch
	s.mu.Unlock()
}

func (s *Session) Motion() (float32, float32, float32) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.motionX, s.motionY, s.motionZ
}

func (s *Session) setMotion(x, y, z float32) {
	s.mu.Lock()
	s.motionX, s.motionY, s.motionZ = x, y, z
	s.mu.Unlock()
}

func (s *Session) setOnGround(v bool) {
	s.mu.Lock()
	s.onGround = v
	if !v {
		s.fallFrom = s.y
	}
	s.mu.Unlock()
}

func (s *Session) movementState() (onGround bool, ySize float64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.onGround, s.movementYSize
}

func (s *Session) setMovementYSize(ySize float64) {
	s.mu.Lock()
	s.movementYSize = ySize
	s.mu.Unlock()
}

func (s *Session) consumeMovementBudget() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.moveRateInitialised {
		s.moveRateLimit = movementInitialBudget
		s.moveRateInitialised = true
	}
	s.moveRateLimit--
	if s.moveRateLimit < 0 {
		s.moveRateExceeded = true
		return false
	}
	return true
}

func (s *Session) refillMovementBudget() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.moveRateInitialised {
		s.moveRateLimit = movementInitialBudget
		s.moveRateInitialised = true
		return false
	}
	exceeded := s.moveRateExceeded || s.moveRateLimit < 0
	if s.moveRateLimit < 0 {
		s.moveRateLimit = 0
	}
	s.moveRateLimit += movementPacketsPerTick
	if s.moveRateLimit > movementBacklogSize {
		s.moveRateLimit = movementBacklogSize
	}
	s.moveRateExceeded = false
	return exceeded
}

func (s *Session) lockMovementTo(x, y, z float32) {
	s.mu.Lock()
	s.forceMoveSync = true
	s.forceMoveSyncUntil = time.Now().Add(1500 * time.Millisecond)
	s.forceMoveX, s.forceMoveY, s.forceMoveZ = x, y, z
	s.movementYSize = 0
	s.mu.Unlock()
}

func (s *Session) acceptMovementSync(x, y, z float32) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.forceMoveSync {
		return true
	}
	if !s.forceMoveSyncUntil.IsZero() && time.Now().After(s.forceMoveSyncUntil) {
		s.forceMoveSync = false
		return true
	}
	dx := float64(x - s.forceMoveX)
	dy := float64(y - s.forceMoveY)
	dz := float64(z - s.forceMoveZ)
	if dx*dx+dy*dy+dz*dz > 4.0 {
		return false
	}
	s.forceMoveSync = false
	return true
}

func (s *Session) allowMovementCorrection(now time.Time) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.lastMoveRejectAt.IsZero() && now.Sub(s.lastMoveRejectAt) < 250*time.Millisecond {
		return false
	}
	s.lastMoveRejectAt = now
	return true
}

func (s *Session) Rotation() (float32, float32) {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.yaw, s.pitch
}

const FallSafeDistance = 3.0

func (s *Session) Health() float32 {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.health
}

func (s *Session) IsDead() bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.dead
}

func (s *Session) applyDamage(amount float32) float32 {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.health -= amount

	if s.health < 0 {
		s.health = 0
	}

	return s.health
}

func (s *Session) restoreTotemLife() {
	s.mu.Lock()
	s.health = 1
	s.absorption = 8
	s.regenTick = 0
	s.fireTicks = 0
	s.mu.Unlock()
}

func (s *Session) absorbDamage(amount float32) float32 {
	s.mu.Lock()
	if s.absorption > 0 {
		used := amount
		if used > s.absorption {
			used = s.absorption
		}
		s.absorption -= used
		amount -= used
	}
	s.mu.Unlock()
	return amount
}

func (s *Session) heal(amount float32) (float32, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.dead || s.health >= packet.MaxHealth {
		return s.health, false
	}

	s.health += amount

	if s.health > packet.MaxHealth {
		s.health = packet.MaxHealth
	}

	return s.health, true
}

func (s *Session) markDead() bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.dead {
		return false
	}

	s.dead = true
	s.health = 0

	return true
}

func (s *Session) inventoryStore() *inventory.Inventory {
	s.mu.Lock()
	if s.inv == nil {
		s.inv = inventory.New()
	}
	inv := s.inv
	s.mu.Unlock()
	return inv
}

func (s *Session) ledgerStore() *inventory.Ledger {
	s.mu.Lock()
	if s.ledger == nil {
		s.ledger = inventory.NewLedger()
	}
	ledger := s.ledger
	s.mu.Unlock()
	return ledger
}

func (s *Session) SelectedHotbar() int32 {
	s.mu.Lock()
	v := s.selectedHotbar
	s.mu.Unlock()
	return v
}

func (s *Session) HeldSlot() int32 {
	s.mu.Lock()
	slot := s.heldSlot
	s.mu.Unlock()
	if slot < 0 || slot >= inventory.PlayerSlots {
		return -1
	}
	return slot
}

func (s *Session) HotbarMapping() [9]int32 {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.hotbar
}

func (s *Session) resetHotbar() {
	s.mu.Lock()
	for i := int32(0); i < 9; i++ {
		s.hotbar[i] = i
	}
	s.selectedHotbar = 0
	s.heldSlot = 0
	s.mu.Unlock()
}

func (s *Session) selectHotbar(selected int32, rawSlot byte) {
	if selected < 0 || selected >= 9 {
		return
	}

	mapped := int32(-1)
	if rawSlot != 0xff {
		v := int32(rawSlot) - 9
		if v >= 0 && v < inventory.PlayerSlots {
			mapped = v
		}
	}

	s.mu.Lock()
	old := s.hotbar[selected]
	if mapped >= 0 {
		for i := int32(0); i < 9; i++ {
			if i != selected && s.hotbar[i] == mapped {
				s.hotbar[i] = old
				break
			}
		}
	}
	s.hotbar[selected] = mapped
	s.selectedHotbar = selected
	s.heldSlot = mapped
	s.mu.Unlock()
}

func (s *Session) reconcileHotbarLinks() {
	inv := s.inventoryStore().Snapshot()

	s.mu.Lock()
	defer s.mu.Unlock()

	used := make(map[int32]bool, 9)
	for h := int32(0); h < 9; h++ {
		slot := s.hotbar[h]
		if slot < 0 || slot >= inventory.PlayerSlots || used[slot] {
			s.hotbar[h] = -1
			continue
		}
		used[slot] = true
	}

	for slot := int32(0); slot < inventory.PlayerSlots; slot++ {
		if inv[slot].Empty() || used[slot] {
			continue
		}
		targetHotbar := int32(-1)

		if slot < 9 {
			cur := s.hotbar[slot]
			if cur < 0 || inv[cur].Empty() {
				targetHotbar = slot
			}
		}
		if targetHotbar < 0 {
			for h := int32(0); h < 9; h++ {
				cur := s.hotbar[h]
				if cur < 0 || inv[cur].Empty() {
					targetHotbar = h
					break
				}
			}
		}
		if targetHotbar < 0 {
			break
		}
		if prev := s.hotbar[targetHotbar]; prev >= 0 {
			delete(used, prev)
		}
		s.hotbar[targetHotbar] = slot
		used[slot] = true
	}

	for h := int32(0); h < 9; h++ {
		if s.hotbar[h] >= 0 {
			continue
		}
		if !used[h] && inv[h].Empty() {
			s.hotbar[h] = h
			used[h] = true
			continue
		}
		for slot := int32(0); slot < inventory.PlayerSlots; slot++ {
			if !used[slot] && inv[slot].Empty() {
				s.hotbar[h] = slot
				used[slot] = true
				break
			}
		}
	}

	if s.selectedHotbar >= 0 && s.selectedHotbar < 9 {
		s.heldSlot = s.hotbar[s.selectedHotbar]
	}
}

func (s *Session) HeldItem() item.Stack {
	return s.inventoryStore().Slot(s.HeldSlot())
}

func (s *Session) InventorySnapshot() [inventory.PlayerSlots]item.Stack {
	return s.inventoryStore().Snapshot()
}

func (s *Session) ArmorSnapshot() [4]item.Stack {
	return s.inventoryStore().ArmorSnapshot()
}

func (s *Session) setArmorSlot(slot int32, stack item.Stack) bool {
	return s.inventoryStore().SetArmor(slot, stack)
}

func (s *Session) armorPoints(points func(item.Stack) int32) int32 {
	armor := s.ArmorSnapshot()
	var total int32
	for _, stack := range armor {
		total += points(stack)
	}
	return total
}

func (s *Session) canTakeHit(now time.Time) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if now.Before(s.invulnerableUntil) {
		return false
	}
	if !s.lastDamage.IsZero() && now.Sub(s.lastDamage) < 500*time.Millisecond {
		return false
	}
	s.lastDamage = now
	return true
}

func (s *Session) protectAfterRespawn(until time.Time) {
	s.mu.Lock()
	s.invulnerableUntil = until
	s.mu.Unlock()
}

func (s *Session) startBowUse(now time.Time) {
	s.mu.Lock()
	s.bowUseArmed = true
	s.bowUseStarted = now
	s.mu.Unlock()
}

func (s *Session) finishBowUse(now time.Time) (time.Duration, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.bowUseArmed {
		return 0, false
	}
	d := now.Sub(s.bowUseStarted)
	s.bowUseArmed = false
	return d, true
}

func (s *Session) inventorySlot(slot int32) item.Stack {
	return s.inventoryStore().Slot(slot)
}

func (s *Session) loadInventory(slots [inventory.PlayerSlots]item.Stack) {
	s.inventoryStore().Load(slots)
}

func (s *Session) Food() float32 {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.food
}

func (s *Session) CanSprint() bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.food > sprintFoodThreshold
}

func (s *Session) addExhaustion(amount float32) (float32, float32, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.food <= 0 && s.saturation <= 0 {
		return s.food, s.saturation, false
	}

	s.exhaustion += amount

	changed := false

	for s.exhaustion >= exhaustionThreshold {
		s.exhaustion -= exhaustionThreshold
		changed = true

		if s.saturation > 0 {
			s.saturation--

			if s.saturation < 0 {
				s.saturation = 0
			}

			continue
		}

		if s.food > 0 {
			s.food--
		}
	}

	return s.food, s.saturation, changed
}

func (s *Session) eat(restore, saturation float32) (float32, float32) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.food += restore
	if s.food > MaxFood {
		s.food = MaxFood
	}

	s.saturation += saturation

	if s.saturation > s.food {
		s.saturation = s.food
	}

	return s.food, s.saturation
}

func (s *Session) startFoodUse(held item.Stack, slot int32, now time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.foodUseArmed && slot == s.eatingSlot && held.ID == s.eatingItemID && held.Damage == s.eatingDamage {
		return
	}

	s.foodUseArmed = true
	s.eatingItemID = held.ID
	s.eatingDamage = held.Damage
	s.eatingSlot = slot
	s.eatingStarted = now
}

func (s *Session) consumeFoodUse(held item.Stack, slot int32, now time.Time) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	if !s.foodUseArmed {
		return false
	}
	elapsed := now.Sub(s.eatingStarted)
	if elapsed < 1200*time.Millisecond || elapsed > 5*time.Second {
		if elapsed > 5*time.Second {
			s.foodUseArmed = false
		}
		return false
	}
	if slot != s.eatingSlot || held.ID != s.eatingItemID || held.Damage != s.eatingDamage {
		s.foodUseArmed = false
		return false
	}

	s.foodUseArmed = false
	s.lastFoodConsume = now
	return true
}

func (s *Session) cancelFoodUse() {
	s.mu.Lock()
	s.foodUseArmed = false
	s.mu.Unlock()
}

func (s *Session) HungerState() (food, saturation, exhaustion float32) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.food, s.saturation, s.exhaustion
}

func (s *Session) spendFoodForRegen() bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.food < 18 {
		return false
	}

	s.exhaustion += exhaustionRegen

	for s.exhaustion >= exhaustionThreshold {
		s.exhaustion -= exhaustionThreshold

		if s.saturation > 0 {
			s.saturation--
		} else if s.food > 0 {
			s.food--
		}
	}

	return true
}

func (s *Session) Sprinting() bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.sprinting
}

func (s *Session) setSprinting(v bool) {
	s.mu.Lock()
	s.sprinting = v
	s.mu.Unlock()
}

func (s *Session) lastFoodOrNow() time.Time {
	return time.Now()
}

func (s *Session) grantMotionGrace(d time.Duration) {
	until := time.Now().Add(d)
	s.mu.Lock()
	if until.After(s.motionGraceUntil) {
		s.motionGraceUntil = until
	}
	s.airHoverTicks = 0
	s.mu.Unlock()
}

func (s *Session) inMotionGrace(now time.Time) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return now.Before(s.motionGraceUntil)
}

func (s *Session) Sleeping() bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.sleeping
}

func (s *Session) setSleeping(v bool) {
	s.mu.Lock()
	s.sleeping = v
	s.mu.Unlock()
}

func (s *Session) SpawnPoint() (int32, int32, int32, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.spawnX, s.spawnY, s.spawnZ, s.hasSpawn
}

func (s *Session) setSpawnPoint(x, y, z int32) {
	s.mu.Lock()
	s.spawnX, s.spawnY, s.spawnZ = x, y, z
	s.hasSpawn = true
	s.mu.Unlock()
}

func (s *Session) OpenFurnace() (int32, int32, int32, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.furnaceX, s.furnaceY, s.furnaceZ, s.furnaceOpen
}

func (s *Session) nextContainerWindowIDLocked() byte {

	next := s.containerWindowSeq + 1
	if next < 3 || next >= 90 {
		next = 3
	}
	s.containerWindowSeq = next
	s.containerWindowID = next
	return next
}

func (s *Session) setOpenFurnace(x, y, z int32) byte {
	s.mu.Lock()
	windowID := s.nextContainerWindowIDLocked()
	s.furnaceX, s.furnaceY, s.furnaceZ = x, y, z
	s.furnaceOpen = true
	s.chestOpen = false
	s.extraOpen = false
	s.containerEpoch++
	s.mu.Unlock()
	return windowID
}

func (s *Session) clearOpenFurnace() {
	s.mu.Lock()
	s.furnaceOpen = false
	if !s.chestOpen && !s.extraOpen {
		s.containerWindowID = 0
	}
	s.containerEpoch++
	s.mu.Unlock()
}

func (s *Session) OpenChest() (int32, int32, int32, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.chestX, s.chestY, s.chestZ, s.chestOpen
}

func (s *Session) setOpenChest(x, y, z int32) byte {
	s.mu.Lock()
	windowID := s.nextContainerWindowIDLocked()
	s.chestOpen = true
	s.chestOpenedAt = time.Now()
	s.furnaceOpen = false
	s.extraOpen = false
	s.chestX, s.chestY, s.chestZ = x, y, z
	s.containerEpoch++
	s.mu.Unlock()
	return windowID
}

func (s *Session) chestOpenDuration() time.Duration {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.chestOpen || s.chestOpenedAt.IsZero() {
		return 0
	}
	return time.Since(s.chestOpenedAt)
}

func (s *Session) clearOpenChest() {
	s.mu.Lock()
	s.chestOpen = false
	if !s.furnaceOpen && !s.extraOpen {
		s.containerWindowID = 0
	}
	s.containerEpoch++
	s.mu.Unlock()
}

func (s *Session) ContainerWindowID() (byte, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.chestOpen && !s.furnaceOpen && !s.extraOpen && s.virtualChest == nil {
		return 0, false
	}
	return s.containerWindowID, s.containerWindowID != 0
}

func (s *Session) containerEpochNow() uint64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.containerEpoch
}

func (s *Session) containerStillClosed(epoch uint64) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.containerEpoch == epoch && !s.chestOpen && !s.furnaceOpen && !s.extraOpen
}

func (s *Session) Sneaking() bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.sneaking
}

func (s *Session) setSneaking(v bool) {
	s.mu.Lock()
	s.sneaking = v
	s.mu.Unlock()
}

func (s *Session) Gliding() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.gliding
}

func (s *Session) setGliding(v bool) {
	s.mu.Lock()
	s.gliding = v
	s.mu.Unlock()
}

func (s *Session) setUnderwater(v bool) {
	s.mu.Lock()
	s.underwater = v
	s.mu.Unlock()
}

func (s *Session) playerFlags() int64 {
	s.mu.Lock()
	invis := s.invisible
	if !invis && s.effects != nil {
		if eff, ok := s.effects[effectInvisibility]; ok && eff.Duration > 0 {
			invis = true
		}
	}
	flags := packet.PlayerFullFlags(
		s.fireTicks > 0,
		s.sneaking,
		s.ridingEntityID != 0,
		s.sprinting,
		invis,
		s.immobile,
		s.gliding,
		!s.underwater,
	)
	s.mu.Unlock()
	return flags
}

func (s *Session) setHeldSlot(v int32) {
	if v < -1 || v >= inventory.PlayerSlots {
		return
	}
	s.mu.Lock()
	s.heldSlot = v
	if s.selectedHotbar >= 0 && s.selectedHotbar < 9 {
		s.hotbar[s.selectedHotbar] = v
	}
	s.mu.Unlock()
}

func (s *Session) setInventorySlot(slot int32, stack item.Stack) {
	s.inventoryStore().Set(slot, stack)
}

func (s *Session) damageHeld(amount int32) (item.Stack, bool, bool) {
	return s.inventoryStore().Damage(s.HeldSlot(), amount)
}

func (s *Session) beginBreak(x, y, z, blockID, heldID, ticks int32, now time.Time) {
	s.mu.Lock()
	s.breakActive = true
	s.breakX, s.breakY, s.breakZ = x, y, z
	s.breakBlockID = blockID
	s.breakHeldID = heldID
	s.breakTicks = ticks
	s.breakStarted = now
	s.mu.Unlock()
}

func (s *Session) cancelBreak() {
	s.mu.Lock()
	s.breakActive = false
	s.mu.Unlock()
}

func (s *Session) breakReady(x, y, z, blockID, heldID int32, now time.Time) bool {
	if s.GameMode() == 1 {
		return true
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.breakActive || s.breakX != x || s.breakY != y || s.breakZ != z || s.breakBlockID != blockID || s.breakHeldID != heldID {
		return false
	}
	required := time.Duration(s.breakTicks) * 50 * time.Millisecond
	allowance := 100 * time.Millisecond
	if required > allowance {
		required -= allowance
	} else {
		required = 0
	}
	ready := now.Sub(s.breakStarted) >= required
	if ready {
		s.breakActive = false
	}
	return ready
}

func (s *Session) updateAir(buried bool) (int32, bool, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	before := s.air

	if !buried {
		if s.air >= MaxAir {
			return s.air, false, false
		}

		s.air = MaxAir

		return s.air, true, false
	}

	s.air -= airPerCheck

	if s.air <= airDrowningFloor {
		s.air = 0

		return s.air, before != 0, true
	}

	return s.air, true, false
}

func (s *Session) resetFall(y float32) {
	s.mu.Lock()
	s.fallFrom = y
	s.fallDistance = 0
	s.onGround = true
	s.mu.Unlock()
}

func (s *Session) resetFallCurrent() {
	_, y, _ := s.Position()
	s.resetFall(y)
}

func (s *Session) reviveAt(x, y, z float32) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.dead = false
	s.health = packet.MaxHealth
	s.absorption = 0
	s.regenTick = 0
	s.lastDamage = time.Time{}
	s.bowUseArmed = false
	s.foodUseArmed = false
	s.air = MaxAir
	s.food = MaxFood
	s.saturation = MaxFood
	s.exhaustion = 0

	s.x, s.y, s.z = x, y, z
	s.fallFrom = y
	s.fallDistance = 0
	s.fireTicks = 0
	s.sneaking = false
	s.sprinting = false
	s.gliding = false
	s.underwater = false
	s.onGround = true
}

func (s *Session) ViewDistance() int32 {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.viewDistance
}

func (s *Session) setViewDistance(v int32) {
	s.mu.Lock()
	s.viewDistance = v
	s.mu.Unlock()
}

func (s *Session) gcSplits(now time.Time) {
	s.Conn.GCSplits(now)
}

type sessionManager struct {
	mu   sync.RWMutex
	list map[string]*Session
}

func newSessionManager() *sessionManager {
	return &sessionManager{
		list: make(map[string]*Session),
	}
}

func (m *sessionManager) get(key string) *Session {
	m.mu.RLock()
	defer m.mu.RUnlock()

	return m.list[key]
}

func (m *sessionManager) add(s *Session) {
	m.mu.Lock()
	m.list[s.Key] = s
	m.mu.Unlock()
}

func (m *sessionManager) remove(s *Session) {
	m.mu.Lock()
	if m.list[s.Key] == s {
		delete(m.list, s.Key)
	}
	m.mu.Unlock()
}

func (m *sessionManager) all() []*Session {
	m.mu.RLock()
	defer m.mu.RUnlock()

	out := make([]*Session, 0, len(m.list))

	for _, s := range m.list {
		out = append(out, s)
	}

	return out
}

func (m *sessionManager) byName(name string) *Session {
	m.mu.RLock()
	defer m.mu.RUnlock()
	for _, s := range m.list {
		if s != nil && !s.isClosed() && equalFoldASCII(s.Name(), name) {
			return s
		}
	}
	return nil
}

func equalFoldASCII(a, b string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := 0; i < len(a); i++ {
		ca, cb := a[i], b[i]
		if ca >= 'A' && ca <= 'Z' {
			ca += 'a' - 'A'
		}
		if cb >= 'A' && cb <= 'Z' {
			cb += 'a' - 'A'
		}
		if ca != cb {
			return false
		}
	}
	return true
}

func (m *sessionManager) byEntityID(id int64) *Session {
	m.mu.RLock()
	defer m.mu.RUnlock()
	for _, s := range m.list {
		if s.EntityID == id {
			return s
		}
	}
	return nil
}

func (m *sessionManager) count() int {
	m.mu.RLock()
	defer m.mu.RUnlock()

	return len(m.list)
}

func (m *sessionManager) onlineCount() int {
	count := 0
	for _, s := range m.all() {
		if !s.isClosed() && s.State() == StateSpawned {
			count++
		}
	}
	return count
}
