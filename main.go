//   _____            _             _____
//  / ____|          | |           / ____|
// | |     ___  _ __ | |_ _ __ ___| |     __ _ _ __ _ __ ___
// | |    / _ \| '_ \| __| '__/ _ \ |    / _` | '__| '__/ _ \
// | |___| (_) | | | | |_| | | (_) | |___| (_| | |  | | | (_) |
//  \_____\___/|_| |_|\__|_|  \___/ \_____\__,_|_|  |_|  \___/
// author: vk.com/kamacyta

package main

import (
	"os"
	"os/signal"
	"syscall"

	"ControCarro/config"
	"ControCarro/lang"
	"ControCarro/logger"
	"ControCarro/packet"
	"ControCarro/server"
)

func main() {
	logger.Banner()

	config.LoadServerProperties()
	lang.Set(config.Properties.Language)
	config.LoadCoreConfig()
	packet.SetCompressionLevel(config.Core.Network.CompressionLevel)
	packet.SetBatchThreshold(config.Core.Network.BatchThreshold)

	if lvl, ok := logger.ParseLevel(config.Properties.LogLevel); ok {
		logger.SetLevel(lvl)
	}

	logger.Info("%s", lang.T("server.starting"))

	srv := server.NewServer(config.Properties.IP, config.Properties.Port)

	if err := srv.Start(); err != nil {
		logger.Error("Startup failed: %v", err)
		os.Exit(1)
	}

	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt, syscall.SIGTERM)

	select {
	case <-c:
		logger.Info("%s", lang.T("server.shutdown_signal"))
	case <-srv.Stopped():
		logger.Info("%s", lang.T("server.stopping_console"))
	}

	srv.Stop()
}
