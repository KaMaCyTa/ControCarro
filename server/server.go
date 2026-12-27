//   _____            _             _____
//  / ____|          | |           / ____|
// | |     ___  _ __ | |_ _ __ ___| |     __ _ _ __ _ __ ___
// | |    / _ \| '_ \| __| '__/ _ \ |    / _` | '__| '__/ _ \
// | |___| (_) | | | | |_| | | (_) | |___| (_| | |  | | | (_) |
//  \_____\___/|_| |_|\__|_|  \___/ \_____\__,_|_|  |_|  \___/
// author: vk.com/kamacyta

package server

import (
	"ControCarro/access"
	ccapi "ControCarro/api"
	"ControCarro/lang"
	"ControCarro/logger"
	"ControCarro/pluginloader"
)

type Server struct {
	IP   string
	Port int

	net *Engine
}

func NewServer(ip string, port int) *Server {
	return &Server{
		IP:   ip,
		Port: port,
		net:  newEngine(ip, port),
	}
}

func (s *Server) API() *ccapi.Runtime {
	if s.net == nil {
		return nil
	}
	return s.net.API()
}

func (s *Server) Start() error {
	access.EnsureFiles()
	pluginloader.EnsureDirs(pluginloader.DefaultPluginsDir, pluginloader.DefaultPluginDataDir)

	if err := s.net.Listen(); err != nil {
		return err
	}
	if rt := s.API(); rt != nil && rt.Plugins != nil {
		rt.Plugins.SetDataRoot(pluginloader.DefaultPluginDataDir)
		for _, p := range ccapi.RegisteredPlugins() {
			_ = rt.Plugins.Register(p)
		}
		pluginloader.DiscoverAndRegister(rt, pluginloader.DefaultPluginsDir, pluginloader.DefaultPluginDataDir)
		rt.Plugins.EnableAll(rt)
		logger.Info("%s", lang.T("server.plugins_loaded", rt.Plugins.EnabledCount()))
	}
	s.net.LogStartupDone()
	return nil
}

func (s *Server) Stopped() <-chan struct{} {
	return s.net.Stopped()
}

func (s *Server) Stop() {
	if s.net == nil {
		return
	}

	if rt := s.API(); rt != nil && rt.Plugins != nil {
		rt.Plugins.DisableAll()
	}

	s.net.Close()
	s.net.Wait()

	logger.Info("Network stopped")
}
