//   _____            _             _____
//  / ____|          | |           / ____|
// | |     ___  _ __ | |_ _ __ ___| |     __ _ _ __ _ __ ___
// | |    / _ \| '_ \| __| '__/ _ \ |    / _` | '__| '__/ _ \
// | |___| (_) | | | | |_| | | (_) | |___| (_| | |  | | | (_) |
//  \_____\___/|_| |_|\__|_|  \___/ \_____\__,_|_|  |_|  \___/
// author: vk.com/kamacyta

package config

import (
	"os"
	"strconv"
	"strings"

	"ControCarro/logger"
)

type CoreConfig struct {
	Settings      CoreSettings
	Messages      CoreMessages
	Network       CoreNetwork
	Chat          CoreChat
	World         CoreWorld
	ResourcePacks CoreResourcePacks
	AutoSave      CoreAutoSave
	Aliases       map[string]string
}

type CoreSettings struct {
	EnableQuery           bool
	QueryPlugins          bool
	MaxSessionsPerIP      int
	ForceGameMode         bool
	AllowFlight           bool
	AntiCheat             bool
	VirtualChestAllowTake bool
}

type CoreMessages struct {
	Shutdown           string
	Whitelist          string
	ServerFull         string
	OutdatedClient     string
	TooManyConnections string
	IPBanned           string
	Join               string
	Quit               string
}

type CoreNetwork struct {
	CompressionLevel int
	BatchThreshold   int
	ChunksPerTick    int
	ChunkCache       bool
	SpawnThreshold   int
	MaxMTU           int
	SessionTimeout   int
	RCONMaxClients   int
}

type CoreChat struct {
	Format     string
	MaxLength  int
	CooldownMs int
}

type CoreWorld struct {
	MobAI            bool
	MaxMobs          int
	Weather          bool
	Redstone         bool
	ItemDespawnTicks int64
	ChunkGCTicks     int64
	AllowNether      bool
	NetherName       string
}

type CoreResourcePacks struct {
	Enabled        bool
	ForceResources bool
	Folder         string
}

type CoreAutoSave struct {
	Enabled       bool
	IntervalTicks int64
}

func DefaultCoreConfig(lang string) CoreConfig {
	cfg := CoreConfig{
		Settings: CoreSettings{
			EnableQuery:           true,
			QueryPlugins:          true,
			MaxSessionsPerIP:      8,
			ForceGameMode:         false,
			AllowFlight:           false,
			AntiCheat:             false,
			VirtualChestAllowTake: false,
		},
		Network: CoreNetwork{
			CompressionLevel: 6,
			BatchThreshold:   256,
			ChunksPerTick:    4,
			ChunkCache:       true,
			SpawnThreshold:   16,
			MaxMTU:           1492,
			SessionTimeout:   10,
			RCONMaxClients:   16,
		},
		Chat: CoreChat{
			Format:     "<{player}> {message}",
			MaxLength:  256,
			CooldownMs: 450,
		},
		World: CoreWorld{
			MobAI:            true,
			MaxMobs:          80,
			Weather:          false,
			Redstone:         true,
			ItemDespawnTicks: 6000,
			ChunkGCTicks:     600,
			AllowNether:      true,
			NetherName:       "nether",
		},
		ResourcePacks: CoreResourcePacks{
			Enabled:        true,
			ForceResources: true,
			Folder:         "resource_packs",
		},
		AutoSave: CoreAutoSave{
			Enabled:       true,
			IntervalTicks: 1200,
		},
		Aliases: map[string]string{},
	}
	if strings.EqualFold(lang, "en") {
		cfg.Messages = CoreMessages{
			Shutdown:           "§cServer is shutting down.",
			Whitelist:          "§cServer is whitelisted: you are not on the whitelist.",
			ServerFull:         "§cServer is full.",
			OutdatedClient:     "§cThis server supports Minecraft PE 1.1.0 - 1.1.7 (protocol 113).",
			TooManyConnections: "§cToo many connections from your IP address.",
			IPBanned:           "§cYour IP address is banned from this server.",
			Join:               "§e{player} §7joined the game",
			Quit:               "§e{player} §7left the game",
		}
	} else {
		cfg.Messages = CoreMessages{
			Shutdown:           "§cСервер выключается.",
			Whitelist:          "§cСервер закрыт: вас нет в вайтлисте.",
			ServerFull:         "§cСервер переполнен.",
			OutdatedClient:     "§cСервер поддерживает Minecraft PE 1.1.0 - 1.1.7 (protocol 113).",
			TooManyConnections: "§cСлишком много подключений с вашего IP-адреса.",
			IPBanned:           "§cВаш IP-адрес забанен на этом сервере.",
			Join:               "§e{player} §7присоединился",
			Quit:               "§e{player} §7вышел",
		}
	}
	return cfg
}

var Core = DefaultCoreConfig("ru")

func defaultCoreYAMLText(lang string) string {
	if strings.EqualFold(lang, "en") {
		return `# ControCarro engine, network and gameplay configuration
# Automatically generated on first startup.
# Supports Minecraft PE 1.1.0 - 1.1.7 (protocol 113).

settings:
  # Enable GameSpy4 UDP Query (used by server monitors and bots)
  enable-query: true
  # Include the list of loaded plugins in Query responses
  query-plugins: true
  # Maximum simultaneous connections from one IP address (0 = unlimited)
  max-sessions-per-ip: 8
  # Always reset players to the default gamemode from server.properties on join
  force-gamemode: false
  # Allow survival/adventure players to stay airborne without anti-cheat intervention
  allow-flight: false
  # Enable built-in server-side movement anti-cheat (speed/fly checks)
  anticheat: false
  # Allow players to take or place items in virtual chest menus by default (false = protected GUI)
  virtual-chest-allow-take: false

messages:
  # Kick message shown to online players when the server shuts down
  shutdown: "§cServer is shutting down."
  # Kick message when whitelist is enabled and player is not listed
  whitelist: "§cServer is whitelisted: you are not on the whitelist."
  # Kick message when server reaches max-players
  server-full: "§cServer is full."
  # Kick message for unsupported Minecraft PE client protocol versions
  outdated-client: "§cThis server supports Minecraft PE 1.1.0 - 1.1.7 (protocol 113)."
  # Kick message when an IP exceeds settings.max-sessions-per-ip
  too-many-connections: "§cToo many connections from your IP address."
  # Kick message when a player's IP is in banned-ips.txt
  ip-banned: "§cYour IP address is banned from this server."
  # Broadcast on player join ({player} = nickname, empty to disable)
  join: "§e{player} §7joined the game"
  # Broadcast on player quit ({player} = nickname, empty to disable)
  quit: "§e{player} §7left the game"

network:
  # Zlib batch compression level (1..9). Higher = less bandwidth, more CPU (recommended: 6)
  compression-level: 6
  # Minimum uncompressed batch size (bytes) before zlib compression is applied (0 = always compress)
  batch-threshold: 256
  # Maximum chunks streamed per player per flush cycle (1..16)
  chunks-per-tick: 4
  # Cache compressed chunk batches in RAM for faster streaming
  chunk-cache: true
  # Minimum chunks streamed around a player before completing spawn (4..64)
  spawn-threshold: 16
  # Maximum RakNet UDP MTU size (576..1492)
  max-mtu: 1492
  # Idle timeout (seconds) before disconnecting unresponsive clients (5..300)
  session-timeout: 10
  # Maximum simultaneous Source RCON TCP clients (1..64)
  rcon-max-clients: 16

chat:
  # Chat message format ({player} = display name, {message} = text)
  format: "<{player}> {message}"
  # Maximum chat message length in characters (32..512)
  max-length: 256
  # Minimum delay between chat/command actions per player in milliseconds (0 = off)
  cooldown-ms: 450

world:
  # Enable mob AI, pathfinding, and combat updates
  mob-ai: true
  # Maximum active mobs per world (0 = unlimited)
  max-mobs: 80
  # Enable dynamic weather (rain, thunderstorms, lightning)
  weather: false
  # Enable redstone dust, torches, repeaters, lamps, pressure plates, dispensers
  redstone: true
  # Lifetime of dropped items in ticks before despawn (6000 = 5 minutes)
  item-despawn-ticks: 6000
  # Interval in ticks between unused distant chunk eviction sweeps (600 = 30 seconds)
  chunk-gc-ticks: 600
  # Enable the Nether dimension and obsidian Nether portals
  allow-nether: true
  # World folder name used for the Nether dimension under worlds/
  nether-name: "nether"

resource-packs:
  # Load .zip and .mcpack resource packs from the resource_packs folder
  enabled: true
  # Force players to accept server resource packs before joining
  force-resources: true
  # Directory containing server resource packs
  folder: "resource_packs"

auto-save:
  # Periodically save world chunks, mobs and online players to disk
  enabled: true
  # Auto-save interval in server ticks (20 ticks = 1 second; 1200 = 1 minute)
  interval-ticks: 1200

aliases:
  # Custom command aliases (example: hub: "spawn")
`
	}
	return `# ControCarro — настройки движка, сети и мира (создаётся автоматически при запуске)
# Поддерживаются клиенты Minecraft PE 1.1.0 - 1.1.7 (protocol 113).

settings:
  # Включить GameSpy4 UDP Query (опрос сервера для мониторингов и ботов)
  enable-query: true
  # Показывать ли список загруженных плагинов в ответе Query
  query-plugins: true
  # Максимум одновременных подключений с одного IP (0 — без лимита)
  max-sessions-per-ip: 8
  # Принудительно сбрасывать режим игрока на дефолтный из server.properties при входе
  force-gamemode: false
  # Разрешить ли зависание/полёт в выживании без срабатывания античита
  allow-flight: false
  # Включить встроенный серверный античит (проверки скорости и полёта)
  anticheat: false
  # Разрешить игрокам забирать и класть предметы в виртуальных сундуках (false = защита меню)
  virtual-chest-allow-take: false

messages:
  # Сообщение игрокам при выключении сервера
  shutdown: "§cСервер выключается."
  # Сообщение при отказе входа по вайтлисту
  whitelist: "§cСервер закрыт: вас нет в вайтлисте."
  # Сообщение при попытке входа на заполненный сервер
  server-full: "§cСервер переполнен."
  # Сообщение при неподдерживаемой версии клиента
  outdated-client: "§cСервер поддерживает Minecraft PE 1.1.0 - 1.1.7 (protocol 113)."
  # Сообщение при превышении лимита подключений с одного IP
  too-many-connections: "§cСлишком много подключений с вашего IP-адреса."
  # Сообщение при входе с забаненного IP-адреса
  ip-banned: "§cВаш IP-адрес забанен на этом сервере."
  # Сообщение в чат при входе игрока ({player} = ник; пустая строка — отключить)
  join: "§e{player} §7присоединился"
  # Сообщение в чат при выходе игрока ({player} = ник; пустая строка — отключить)
  quit: "§e{player} §7вышел"

network:
  # Уровень zlib-сжатия сетевых пакетов (1..9). Выше = меньше трафика, больше CPU (рекомендуется 6)
  compression-level: 6
  # Минимальный размер батча в байтах для сжатия (мелкие пакеты шлются без затрат CPU на сжатие)
  batch-threshold: 256
  # Максимум чанков на игрока за один цикл отправки (1..16)
  chunks-per-tick: 4
  # Кэшировать сжатые чанки в оперативной памяти для быстрой отдачи игрокам
  chunk-cache: true
  # Сколько чанков прогрузить вокруг игрока перед завершением спавна (4..64)
  spawn-threshold: 16
  # Максимальный MTU RakNet-пакетов в байтах (576..1492)
  max-mtu: 1492
  # Таймаут неактивности клиента в секундах до отключения (5..300)
  session-timeout: 10
  # Максимум одновременных TCP-клиентов Source RCON (1..64)
  rcon-max-clients: 16

chat:
  # Формат сообщений в чате ({player} = имя игрока, {message} = текст)
  format: "<{player}> {message}"
  # Максимальная длина сообщения в чате в символах (32..512)
  max-length: 256
  # Минимальная пауза между сообщениями/командами (антифлуд) в миллисекундах (0 — выкл)
  cooldown-ms: 450

world:
  # Включить ИИ, передвижение и бой мобов
  mob-ai: true
  # Лимит активных мобов на мир (0 — без лимита)
  max-mobs: 80
  # Включить смену погоды (дождь, гроза, молнии)
  weather: false
  # Включить логику редстоуна (пыль, факелы, повторители, лампы, плиты, раздатчики)
  redstone: true
  # Время жизни выброшенных предметов в тиках до исчезновения (6000 = 5 минут)
  item-despawn-ticks: 6000
  # Интервал выгрузки дальних неиспользуемых чанков из памяти в тиках (600 = 30 сек)
  chunk-gc-ticks: 600
  # Включить измерение Ада (Nether) и обсидиановые порталы
  allow-nether: true
  # Имя папки мира Ада внутри worlds/
  nether-name: "nether"

resource-packs:
  # Загружать ресурспаки (.zip / .mcpack) из папки resource_packs
  enabled: true
  # Требовать обязательную установку ресурспаков сервера при входе
  force-resources: true
  # Папка с ресурспаками сервера
  folder: "resource_packs"

auto-save:
  # Включить периодическое автосохранение мира, мобов и игроков
  enabled: true
  # Интервал автосохранения в тиках (20 тиков = 1 сек; 1200 = 1 минута)
  interval-ticks: 1200

aliases:
  # Пользовательские алиасы команд (пример: hub: "spawn")
`
}

func LoadCoreConfig() {
	LoadCoreConfigFrom("ControCarro.yml")
}

func LoadCoreConfigFrom(path string) {
	Core = DefaultCoreConfig(Properties.Language)

	if _, err := os.Stat(path); os.IsNotExist(err) {
		_ = os.WriteFile(path, []byte(defaultCoreYAMLText(Properties.Language)), 0644)
		logger.Info("Created default %s", path)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		logger.Warn("Failed to read %s: %v", path, err)
		return
	}

	parseCoreYAML(string(data), &Core)
	validateCoreConfig(&Core)
}

func parseCoreYAML(text string, cfg *CoreConfig) {
	if cfg.Aliases == nil {
		cfg.Aliases = make(map[string]string)
	}
	section := ""
	for _, rawLine := range strings.Split(text, "\n") {
		line := strings.TrimRight(rawLine, "\r")
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}

		if !strings.HasPrefix(line, " ") && !strings.HasPrefix(line, "\t") && strings.HasSuffix(trimmed, ":") {
			section = strings.ToLower(strings.TrimSpace(strings.TrimSuffix(trimmed, ":")))
			continue
		}

		colon := strings.IndexByte(trimmed, ':')
		if colon <= 0 {
			continue
		}
		key := strings.ToLower(strings.TrimSpace(trimmed[:colon]))
		val := parseYAMLValue(trimmed[colon+1:])

		indented := strings.HasPrefix(line, " ") || strings.HasPrefix(line, "\t")
		if section == "aliases" && indented {
			aliasKey := strings.TrimPrefix(key, "/")
			aliasTarget := strings.TrimSpace(strings.TrimPrefix(val, "/"))
			if aliasKey != "" && aliasTarget != "" {
				cfg.Aliases[aliasKey] = aliasTarget
			}
			continue
		}

		fullKey := key
		if section != "" && indented {
			fullKey = section + "." + key
		} else {
			section = ""
		}

		switch fullKey {
		case "settings.enable-query":
			cfg.Settings.EnableQuery = parseBoolProp(val)
		case "settings.query-plugins":
			cfg.Settings.QueryPlugins = parseBoolProp(val)
		case "settings.max-sessions-per-ip":
			if v, err := strconv.Atoi(val); err == nil {
				cfg.Settings.MaxSessionsPerIP = v
			}
		case "settings.force-gamemode":
			cfg.Settings.ForceGameMode = parseBoolProp(val)
		case "settings.allow-flight":
			cfg.Settings.AllowFlight = parseBoolProp(val)
		case "settings.anticheat":
			cfg.Settings.AntiCheat = parseBoolProp(val)
		case "settings.virtual-chest-allow-take":
			cfg.Settings.VirtualChestAllowTake = parseBoolProp(val)

		case "messages.shutdown":
			cfg.Messages.Shutdown = val
		case "messages.whitelist":
			cfg.Messages.Whitelist = val
		case "messages.server-full":
			cfg.Messages.ServerFull = val
		case "messages.outdated-client":
			cfg.Messages.OutdatedClient = val
		case "messages.too-many-connections":
			cfg.Messages.TooManyConnections = val
		case "messages.ip-banned":
			cfg.Messages.IPBanned = val
		case "messages.join":
			cfg.Messages.Join = val
		case "messages.quit":
			cfg.Messages.Quit = val

		case "network.compression-level":
			if v, err := strconv.Atoi(val); err == nil {
				cfg.Network.CompressionLevel = v
			}
		case "network.batch-threshold":
			if v, err := strconv.Atoi(val); err == nil {
				cfg.Network.BatchThreshold = v
			}
		case "network.chunks-per-tick":
			if v, err := strconv.Atoi(val); err == nil {
				cfg.Network.ChunksPerTick = v
			}
		case "network.chunk-cache":
			cfg.Network.ChunkCache = parseBoolProp(val)
		case "network.spawn-threshold":
			if v, err := strconv.Atoi(val); err == nil {
				cfg.Network.SpawnThreshold = v
			}
		case "network.max-mtu":
			if v, err := strconv.Atoi(val); err == nil {
				cfg.Network.MaxMTU = v
			}
		case "network.session-timeout":
			if v, err := strconv.Atoi(val); err == nil {
				cfg.Network.SessionTimeout = v
			}
		case "network.rcon-max-clients":
			if v, err := strconv.Atoi(val); err == nil {
				cfg.Network.RCONMaxClients = v
			}

		case "chat.format":
			if val != "" {
				cfg.Chat.Format = val
			}
		case "chat.max-length":
			if v, err := strconv.Atoi(val); err == nil {
				cfg.Chat.MaxLength = v
			}
		case "chat.cooldown-ms":
			if v, err := strconv.Atoi(val); err == nil {
				cfg.Chat.CooldownMs = v
			}

		case "world.mob-ai":
			cfg.World.MobAI = parseBoolProp(val)
		case "world.max-mobs":
			if v, err := strconv.Atoi(val); err == nil {
				cfg.World.MaxMobs = v
			}
		case "world.weather":
			cfg.World.Weather = parseBoolProp(val)
		case "world.redstone":
			cfg.World.Redstone = parseBoolProp(val)
		case "world.item-despawn-ticks":
			if v, err := strconv.ParseInt(val, 10, 64); err == nil {
				cfg.World.ItemDespawnTicks = v
			}
		case "world.chunk-gc-ticks":
			if v, err := strconv.ParseInt(val, 10, 64); err == nil {
				cfg.World.ChunkGCTicks = v
			}
		case "world.allow-nether":
			cfg.World.AllowNether = parseBoolProp(val)
		case "world.nether-name":
			if val != "" {
				cfg.World.NetherName = val
			}

		case "resource-packs.enabled":
			cfg.ResourcePacks.Enabled = parseBoolProp(val)
		case "resource-packs.force-resources":
			cfg.ResourcePacks.ForceResources = parseBoolProp(val)
		case "resource-packs.folder":
			if val != "" {
				cfg.ResourcePacks.Folder = val
			}

		case "auto-save.enabled":
			cfg.AutoSave.Enabled = parseBoolProp(val)
		case "auto-save.interval-ticks":
			if v, err := strconv.ParseInt(val, 10, 64); err == nil {
				cfg.AutoSave.IntervalTicks = v
			}
		}
	}
}

func parseYAMLValue(raw string) string {
	s := strings.TrimSpace(raw)
	if len(s) >= 2 && s[0] == '"' && s[len(s)-1] == '"' {
		inner := s[1 : len(s)-1]
		inner = strings.ReplaceAll(inner, `\"`, `"`)
		inner = strings.ReplaceAll(inner, `\\`, `\`)
		return inner
	}
	if len(s) >= 2 && s[0] == '\'' && s[len(s)-1] == '\'' {
		return strings.ReplaceAll(s[1:len(s)-1], "''", "'")
	}

	if idx := strings.Index(s, " #"); idx >= 0 {
		s = strings.TrimSpace(s[:idx])
	}
	return s
}

func validateCoreConfig(cfg *CoreConfig) {
	if cfg.Settings.MaxSessionsPerIP < 0 {
		cfg.Settings.MaxSessionsPerIP = 0
	}
	if cfg.Network.CompressionLevel < 1 {
		cfg.Network.CompressionLevel = 1
	}
	if cfg.Network.CompressionLevel > 9 {
		cfg.Network.CompressionLevel = 9
	}
	if cfg.Network.BatchThreshold < 0 {
		cfg.Network.BatchThreshold = 0
	}
	if cfg.Network.ChunksPerTick < 1 {
		cfg.Network.ChunksPerTick = 1
	}
	if cfg.Network.ChunksPerTick > 16 {
		cfg.Network.ChunksPerTick = 16
	}
	if cfg.Network.SpawnThreshold < 4 {
		cfg.Network.SpawnThreshold = 4
	}
	if cfg.Network.SpawnThreshold > 64 {
		cfg.Network.SpawnThreshold = 64
	}
	if cfg.Network.MaxMTU < 576 {
		cfg.Network.MaxMTU = 576
	}
	if cfg.Network.MaxMTU > 1492 {
		cfg.Network.MaxMTU = 1492
	}
	if cfg.Network.SessionTimeout < 5 {
		cfg.Network.SessionTimeout = 5
	}
	if cfg.Network.SessionTimeout > 300 {
		cfg.Network.SessionTimeout = 300
	}
	if cfg.Network.RCONMaxClients < 1 {
		cfg.Network.RCONMaxClients = 1
	}
	if cfg.Network.RCONMaxClients > 64 {
		cfg.Network.RCONMaxClients = 64
	}
	if cfg.Chat.MaxLength < 32 {
		cfg.Chat.MaxLength = 32
	}
	if cfg.Chat.MaxLength > 512 {
		cfg.Chat.MaxLength = 512
	}
	if cfg.Chat.CooldownMs < 0 {
		cfg.Chat.CooldownMs = 0
	}
	if cfg.Chat.Format == "" {
		cfg.Chat.Format = "<{player}> {message}"
	}
	if cfg.AutoSave.IntervalTicks < 100 {
		cfg.AutoSave.IntervalTicks = 100
	}
	if cfg.World.MaxMobs < 0 {
		cfg.World.MaxMobs = 0
	}
	if cfg.World.ItemDespawnTicks < 100 {
		cfg.World.ItemDespawnTicks = 100
	}
	if cfg.World.ChunkGCTicks < 100 {
		cfg.World.ChunkGCTicks = 100
	}
	if strings.TrimSpace(cfg.World.NetherName) == "" {
		cfg.World.NetherName = "nether"
	}
	if strings.TrimSpace(cfg.ResourcePacks.Folder) == "" {
		cfg.ResourcePacks.Folder = "resource_packs"
	}
}
