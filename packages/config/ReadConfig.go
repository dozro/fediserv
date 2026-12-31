// Copyright 2026 Rye
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, you can obtain one at http://mozilla.org/MPL/2.0/.

//go:build !dev
// +build !dev

package config

import (
	"codeberg.org/dozrye/golang_simpleconfig"
	"git.gay/gofedi/fediserv/packages/helper"
	"github.com/gin-gonic/gin"
)

var configHandler golang_simpleconfig.SimpleConfigHandler

// ReadConfig will read your config
// deprecated
func ReadConfig() Configuration {
	configHandler.InitV2(golang_simpleconfig.SimpleConfigHandlerCreationArgs{
		UseEnvValues:  true,
		EnvPrefix:     "ODYSSEY",
		FlagLowerCase: false,
		ReadCmdFlags:  false,
		DontPropagate: false,
		IgnoreErrors:  false,
	})
	httpListenPort := configHandler.GetIntOption(golang_simpleconfig.ConfigEntry{Key: "port", Description: "Port to listen on", DefaultInt: 6176})
	serverName := configHandler.GetStringOption(golang_simpleconfig.ConfigEntry{Key: "server_name", Description: "Name of the server", DefaultString: "fediserv.example.org"})
	serverAddr := configHandler.GetStringOption(golang_simpleconfig.ConfigEntry{Key: "server_addr", Description: "Address of how other servers can reach this server", DefaultString: "odyssey.example.org"})
	dbPath := configHandler.GetStringOption(golang_simpleconfig.ConfigEntry{Key: "db_path", Description: "Path to the database file", DefaultString: "/tmp/fediserv.db"})
	fedRateLimit := configHandler.GetIntOption(golang_simpleconfig.ConfigEntry{Key: "fed_rate_limit", Description: "Fed rate limit", DefaultInt: 600})
	testEndpointsEnable := configHandler.GetBooleanOption(golang_simpleconfig.ConfigEntry{Key: "enable_testing_endpoints", Description: "enable testing endpoints", DefaultBool: true})
	logLevel := configHandler.GetIntOption(golang_simpleconfig.ConfigEntry{Key: "log_level", Description: "verbosity of the log (0: Panic, 1: Fatal, 2: Error, 3: Warn, 4: Info, 5: Debug)", DefaultInt: 5})
	// monitoringEnabled := configHandler.GetBooleanOption(golang_simpleconfig.ConfigEntry{Key: "monitoring_enabled", Description: "enable monitoring endpoints", DefaultBool: true})
	ginDebug := configHandler.GetBooleanOption(golang_simpleconfig.ConfigEntry{Key: "gin_debug", Description: "enable gin debug", DefaultBool: false})
	configHandler.ParseFlags()
	if !*ginDebug {
		gin.SetMode(gin.ReleaseMode)
	}
	defaultServer := ServerConfig{
		ServerName: *serverName,
		Listening: []ListeningConfig{{
			Federation:       true,
			Port:             *httpListenPort,
			InterfaceAddress: "0.0.0.0",
			PublicAddress:    *serverAddr,
		}},
		FederationRateLimit:    int64(*fedRateLimit),
		EnableTestingEndpoints: *testEndpointsEnable,
		MonitoringConfig: ServerMonitoringConfig{
			// Enabled:                     *monitoringEnabled,
			Enabled:                     true,
			ServeAlong:                  false,
			HealthCheckPort:             50096,
			HealthCheckInterfaceAddress: "127.0.0.1",
		},
		WebConfig: WebConfig{
			Enabled: true,
			Listen: ListeningConfig{
				Port:             50095,
				InterfaceAddress: "0.0.0.0",
			},
		},
		DBConfig: SQLiteConfig{
			Path:                *dbPath,
			AutomaticMigrations: true,
		},
		ClientConfig: ClientConfig{
			Enabled: true,
			Listening: ListeningConfig{
				Port:             50094,
				InterfaceAddress: "0.0.0.0",
			},
		},
		SecurityConfig: SecurityConfig{
			ApiKey: "meow",
		},
	}
	return Configuration{
		Version:      helper.VersionString(),
		ServerConfig: []ServerConfig{defaultServer},
		LoggerConfig: LoggerConfig{
			LogLevel: *logLevel,
		},
		MonitoringConfig: GlobalMonitoringConfig{
			Enabled:                     true,
			HealthCheckPort:             50097,
			HealthCheckInterfaceAddress: "127.0.0.1",
		},
	}
}
