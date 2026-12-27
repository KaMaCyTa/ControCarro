//   _____            _             _____
//  / ____|          | |           / ____|
// | |     ___  _ __ | |_ _ __ ___| |     __ _ _ __ _ __ ___
// | |    / _ \| '_ \| __| '__/ _ \ |    / _` | '__| '__/ _ \
// | |___| (_) | | | | |_| | | (_) | |___| (_| | |  | | | (_) |
//  \_____\___/|_| |_|\__|_|  \___/ \_____\__,_|_|  |_|  \___/
// author: vk.com/kamacyta

package config

import (
	"crypto/rand"
	"encoding/hex"
	"os"
	"strconv"
	"strings"

	"ControCarro/logger"
)

type ServerProperties struct {
	Motd         string
	IP           string
	Port         int
	MaxPlayers   int
	LevelName    string
	GameMode     int
	Difficulty   int
	ViewDistance    int
	SpawnProtection int32
	Whitelist       bool
	LogLevel     string
	Language     string
	Generator    string
	Seed         int64
	OnlineMode   bool

	EnableRCON   bool
	RCONPort     int
	RCONPassword string
}

var Properties = ServerProperties{
	Motd:         "§l§cContro§fCarro",
	IP:           "0.0.0.0",
	Port:         19132,
	MaxPlayers:   99,
	LevelName:    "world",
	GameMode:     0,
	Difficulty:   1,
	ViewDistance:    6,
	SpawnProtection: 0,
	Whitelist:       false,
	LogLevel:     "info",
	Language:     "ru",
	Generator:    "normal",
	Seed:         0,
	OnlineMode:   false,
	EnableRCON:   false,
	RCONPort:     19132,
	RCONPassword: "",
}

func randomRCONPassword() string {
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "controcarro"
	}
	return hex.EncodeToString(b[:])
}

func parseBoolProp(v string) bool {
	s := strings.ToLower(strings.TrimSpace(v))
	return s == "true" || s == "1" || s == "on" || s == "yes"
}

func defaultPropertiesText() string {
	return `motd=§l§cContro§fCarro
server-ip=0.0.0.0
server-port=19132
max-players=99
level-name=world
gamemode=0
difficulty=1
view-distance=6
spawn-protection=0
whitelist=false
online-mode=false
language=ru
log-level=info
generator=normal
seed=0
enable-rcon=false
rcon.port=19132
rcon.password=
`
}

func LoadServerProperties() {
	LoadServerPropertiesFrom("server.properties")
}

func LoadServerPropertiesFrom(path string) {
	if _, err := os.Stat(path); os.IsNotExist(err) {
		_ = os.WriteFile(path, []byte(defaultPropertiesText()), 0644)
		logger.Info("Created default %s", path)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		logger.Warn("Failed to read %s: %v", path, err)
		return
	}

	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			continue
		}

		key := strings.TrimSpace(parts[0])
		value := strings.TrimSpace(parts[1])

		switch key {
		case "motd":
			Properties.Motd = value

		case "server-ip":
			Properties.IP = value

		case "server-port":
			if v, err := strconv.Atoi(value); err == nil {
				Properties.Port = v
			}

		case "max-players":
			if v, err := strconv.Atoi(value); err == nil {
				Properties.MaxPlayers = v
			}

		case "level-name":
			Properties.LevelName = value

		case "gamemode":
			if v, err := strconv.Atoi(value); err == nil {
				Properties.GameMode = v
			}

		case "difficulty":
			if v, err := strconv.Atoi(value); err == nil {
				Properties.Difficulty = v
			}

		case "view-distance":
			if v, err := strconv.Atoi(value); err == nil {
				Properties.ViewDistance = v
			}

		case "spawn-protection":
			if v, err := strconv.Atoi(value); err == nil {
				Properties.SpawnProtection = int32(v)
			}

		case "whitelist":
			Properties.Whitelist = parseBoolProp(value)

		case "log-level":
			Properties.LogLevel = value

		case "language":
			Properties.Language = strings.ToLower(strings.TrimSpace(value))

		case "generator":
			Properties.Generator = value

		case "seed":
			if v, err := strconv.ParseInt(value, 10, 64); err == nil {
				Properties.Seed = v
			}

		case "online-mode":
			Properties.OnlineMode = parseBoolProp(value)

		case "enable-rcon":
			Properties.EnableRCON = parseBoolProp(value)

		case "rcon.port":
			if v, err := strconv.Atoi(value); err == nil {
				Properties.RCONPort = v
			}

		case "rcon.password":
			Properties.RCONPassword = value

		case "daylight-cycle", "do-fire-tick":

		case "inventory-strict":
			logger.Warn("inventory-strict is obsolete: inventory transaction validation is always enabled")
		}
	}

	validate()

	if Properties.EnableRCON && strings.TrimSpace(Properties.RCONPassword) == "" {
		Properties.RCONPassword = randomRCONPassword()
		logger.Warn("enable-rcon=true with empty rcon.password; generated temporary session password: %s", Properties.RCONPassword)
	}

	if Properties.OnlineMode {
		logger.Info("online-mode enabled: Xbox Live JWT authentication is required")
	}

	logger.Debug(
		"Config: %s:%d, max-players %d, view-distance %d, gamemode %d, lang %s",
		Properties.IP,
		Properties.Port,
		Properties.MaxPlayers,
		Properties.ViewDistance,
		Properties.GameMode,
		Properties.Language,
	)
}

func validate() {
	if Properties.IP == "" {
		Properties.IP = "0.0.0.0"
	}

	if Properties.Port < 1 || Properties.Port > 65535 {
		logger.Warn("Invalid server-port=%d, falling back to 19132", Properties.Port)
		Properties.Port = 19132
	}

	if Properties.RCONPort < 1 || Properties.RCONPort > 65535 {
		Properties.RCONPort = Properties.Port
	}

	if Properties.MaxPlayers < 1 {
		Properties.MaxPlayers = 1
	}

	if Properties.MaxPlayers > 200 {
		Properties.MaxPlayers = 200
	}

	if Properties.GameMode < 0 || Properties.GameMode > 3 {
		Properties.GameMode = 0
	}

	if Properties.Difficulty < 0 || Properties.Difficulty > 3 {
		Properties.Difficulty = 1
	}

	if Properties.ViewDistance < 2 {
		Properties.ViewDistance = 2
	}

	if Properties.ViewDistance > 12 {
		logger.Warn("view-distance=%d too high, clamped to 12", Properties.ViewDistance)
		Properties.ViewDistance = 12
	}

	if Properties.SpawnProtection < 0 {
		Properties.SpawnProtection = 0
	}

	if Properties.LevelName == "" {
		Properties.LevelName = "world"
	}

	switch strings.ToLower(strings.TrimSpace(Properties.Language)) {
	case "en", "eng", "english":
		Properties.Language = "en"
	default:
		Properties.Language = "ru"
	}

	Properties.Generator = strings.ToLower(strings.TrimSpace(Properties.Generator))
	switch Properties.Generator {
	case "normal", "default":
		Properties.Generator = "normal"
	case "flat":
	default:
		logger.Warn("Invalid generator=%q, falling back to normal", Properties.Generator)
		Properties.Generator = "normal"
	}
}
