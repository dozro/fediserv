// Copyright 2026 Rye
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, you can obtain one at http://mozilla.org/MPL/2.0/.

//go:build !dev
// +build !dev

package main

import (
	"codeberg.org/dozrye/golang_simpleconfig"
	"git.gay/gofedi/fediserv/packages/config"
	"git.gay/gofedi/fediserv/packages/helper"
	"github.com/gin-gonic/gin"
)

var configHandler golang_simpleconfig.SimpleConfigHandler

func readConfig() config.Configuration {
	configHandler.InitV2(golang_simpleconfig.SimpleConfigHandlerCreationArgs{
		UseEnvValues:  true,
		EnvPrefix:     "ODYSSEY",
		FlagLowerCase: false,
		ReadCmdFlags:  false,
		DontPropagate: false,
		IgnoreErrors:  false,
	})
	httpListenPort := configHandler.GetIntOption(golang_simpleconfig.ConfigEntry{Key: "port", Description: "Port to listen on", DefaultInt: 6176})
	serverName := configHandler.GetStringOption(golang_simpleconfig.ConfigEntry{Key: "server_name", Description: "Name of the server", DefaultString: "odyssey.example.org"})
	serverAddr := configHandler.GetStringOption(golang_simpleconfig.ConfigEntry{Key: "server_addr", Description: "Address of how other servers can reach this server", DefaultString: "odyssey.example.org"})
	dbType := configHandler.GetStringOption(golang_simpleconfig.ConfigEntry{Key: "db_type", Description: "Database Type", DefaultString: "mongo"})
	fedRateLimit := configHandler.GetIntOption(golang_simpleconfig.ConfigEntry{Key: "fed_rate_limit", Description: "Fed rate limit", DefaultInt: 600})
	testEndpointsEnable := configHandler.GetBooleanOption(golang_simpleconfig.ConfigEntry{Key: "enable_testing_endpoints", Description: "enable testing endpoints", DefaultBool: true})
	logLevel := configHandler.GetIntOption(golang_simpleconfig.ConfigEntry{Key: "log_level", Description: "verbosity of the log (0: Panic, 1: Fatal, 2: Error, 3: Warn, 4: Info, 5: Debug)", DefaultInt: 5})
	// monitoringEnabled := configHandler.GetBooleanOption(golang_simpleconfig.ConfigEntry{Key: "monitoring_enabled", Description: "enable monitoring endpoints", DefaultBool: true})
	ginDebug := configHandler.GetBooleanOption(golang_simpleconfig.ConfigEntry{Key: "gin_debug", Description: "enable gin debug", DefaultBool: false})
	configHandler.ParseFlags()
	if !*ginDebug {
		gin.SetMode(gin.ReleaseMode)
	}
	defaultServer := config.ServerConfig{
		ServerName: *serverName,
		Listening: []config.ListeningConfig{{
			Federation:       true,
			Port:             *httpListenPort,
			InterfaceAddress: "0.0.0.0",
			PublicAddress:    *serverAddr,
		}},
		FederationRateLimit:    int64(*fedRateLimit),
		EnableTestingEndpoints: *testEndpointsEnable,
		MonitoringConfig: config.ServerMonitoringConfig{
			// Enabled:                     *monitoringEnabled,
			Enabled:                     true,
			ServeAlong:                  false,
			HealthCheckPort:             50096,
			HealthCheckInterfaceAddress: "127.0.0.1",
		},
		WebConfig: config.WebConfig{
			Enabled: true,
			Listen: config.ListeningConfig{
				Port:             50095,
				InterfaceAddress: "0.0.0.0",
			},
		},
	}
	return config.Configuration{
		Version:      helper.VersionString(),
		ServerConfig: []config.ServerConfig{defaultServer},
		DBConfig: config.DBConfig{
			Type: *dbType,
		},
		LoggerConfig: config.LoggerConfig{
			LogLevel: *logLevel,
		},
		MonitoringConfig: config.GlobalMonitoringConfig{
			Enabled:                     true,
			HealthCheckPort:             50097,
			HealthCheckInterfaceAddress: "127.0.0.1",
		},
	}
}
