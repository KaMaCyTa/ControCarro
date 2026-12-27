//   _____            _             _____
//  / ____|          | |           / ____|
// | |     ___  _ __ | |_ _ __ ___| |     __ _ _ __ _ __ ___
// | |    / _ \| '_ \| __| '__/ _ \ |    / _` | '__| '__/ _ \
// | |___| (_) | | | | |_| | | (_) | |___| (_| | |  | | | (_) |
//  \_____\___/|_| |_|\__|_|  \___/ \_____\__,_|_|  |_|  \___/
// author: vk.com/kamacyta

package server

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"ControCarro/access"
	"ControCarro/config"
	"ControCarro/lang"
	"ControCarro/logger"
	"ControCarro/world"
)

func worldDirectoryName() string {
	name := strings.TrimSpace(config.Properties.LevelName)
	name = strings.ReplaceAll(name, "/", "_")
	name = strings.ReplaceAll(name, "\\", "_")
	if name == "" || name == "." || name == ".." {
		return "world"
	}
	return name
}

func worldDirPath() string {
	return filepath.Join("worlds", worldDirectoryName())
}

func worldLevelExists() bool {
	st, err := os.Stat(filepath.Join(worldDirPath(), "level.dat"))
	return err == nil && !st.IsDir()
}

func loadConfiguredWorld() error {
	newWorld := !worldLevelExists()
	seed := world.ConfiguredSeed(config.Properties.Seed, newWorld)
	world.SetGenerator(config.Properties.Generator, seed)
	logger.Info("%s", lang.T("server.preparing_world", worldDirectoryName()))
	world.Default.ConfigureMetadata(config.Properties.LevelName, int32(config.Properties.GameMode), int32(config.Properties.Difficulty))
	world.Worlds.RegisterPrimary(worldDirectoryName(), worldDirPath(), world.Default)
	if err := world.Default.Load(worldDirPath()); err != nil {
		return fmt.Errorf("failed to load world %s: %w", worldDirPath(), err)
	}
	resolveWorldSpawn()
	if newWorld {
		if err := world.Default.Save(worldDirPath()); err != nil {
			return fmt.Errorf("failed to create world directory %s: %w", worldDirPath(), err)
		}
		logger.Debug("Created world directory %s", worldDirPath())
	}

	const permDBKey = "~cc_meta_permissions"
	access.Permissions.SetBackend(
		func() ([]byte, bool, error) {
			return world.Default.GetMetaRecord(worldDirPath(), permDBKey)
		},
		func(data []byte) error {
			return world.Default.PutMetaRecord(worldDirPath(), permDBKey, data)
		},
	)

	if config.Core.World.AllowNether {
		netherName := strings.TrimSpace(config.Core.World.NetherName)
		if netherName == "" {
			netherName = "nether"
		}
		logger.Info("%s", lang.T("server.preparing_nether", netherName))
		if _, err := world.Worlds.LoadOrCreate(netherName, "nether", seed); err != nil {
			logger.Warn("Failed to prepare Nether world %q: %v", netherName, err)
		}
	}
	return nil
}
