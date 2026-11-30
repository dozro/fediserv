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
	"git.gay/odyssey/odyssey/internal/config"
	"git.gay/odyssey/odyssey/pkg/helper"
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
	wellKnownPort := configHandler.GetIntOption(golang_simpleconfig.ConfigEntry{Key: "advertised_port", Description: "Port to advertise", DefaultInt: 8448})
	serverName := configHandler.GetStringOption(golang_simpleconfig.ConfigEntry{Key: "server_name", Description: "Name of the server", DefaultString: "odyssey.example.org"})
	serverAddr := configHandler.GetStringOption(golang_simpleconfig.ConfigEntry{Key: "server_addr", Description: "Address of how other servers can reach this server", DefaultString: "odyssey.example.org"})
	supportSupportPage := configHandler.GetStringOption(golang_simpleconfig.ConfigEntry{Key: "support_page", Description: "Support page for support", DefaultString: "https://support.odyssey.example.org"})
	supportContantEmail := configHandler.GetStringOption(gossword", DefaultString: "rootpass"})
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
		ServeServerWellKnown: true,
		ServerWellKnown: config.ServerWellKnown{
			ServerAddr: *serverAddr,
			Port:       *wellKnownPort,
		},
		ServerName: *serverName,
		Listening: []config.ListeningConfig{{
			Federation:       true,
			Port:             *httpListenPort,
			InterfaceAddress: "0.0.0.0",
			PublicAddress:    *serverAddr,
		}},
		SupportWellKnown: config.SupportWellKnown{
			SupportPage: *supportSupportPage,
			SupportContacts: []config.SupportContact{{
				ContactEmailAddress: *supportContantEmail,
				ContactRole:         "m.role.admin",
				ContactMxId:         *supportContactMxId,
			}},
		},
		FederationRateLimit:    int64(*fedRateLimit),
		ClientRateLimit:        int64(*fedRateLimit),
		EnableTestingEndpoints: *testEndpointsEnable,
		MonitoringConfig: config.ServerMonitoringConfig{
			// Enabled:                     *monitoringEnabled,
			Enabled:                     true,
			ServeAlongMatrix:            false,
			HealthCheckPort:             50096,
			HealthCheckInterfaceAddress: "127.0.0.1",
		},
		WebConfig: config.WebConfig{
			Enabled:             true,
			ListenPort:          50095,
			ListenInterfaceAddr: "0.0.0.0",
		},
	}
	return config.Configuration{
		Version:      helper.VersionString(),
		ServerConfig: []config.ServerConfig{defaultServer},
		// TO-DO should be configurable
		TrustedKeyServer: []string{"matrix.org", "cisnt.fyi"},
		DBConfig: config.DBConfig{
			Type:     *dbType,
			Host:     *dbHost,
			Port:     *dbPort,
			SSL:      *dbSsl,
			Username: *dbUser,
			Password: *dbPassword,
		},
		LoggerConfig: config.LoggerConfig{
			LogLevel: *logLevel,
		},
		MonitoringConfig: config.GlobalMonitoringConfig{
			Enabled:                     true,
			HealthCheckPort:             50097,
			HealthCheckInterfaceAddress: "127.0.0.1",
		},
		ContentRepo: config.GlobalContentRepoConfig{
			Enabled:                true,
			ListenPort:             50098,
			ListenInterfaceAddress: "0.0.0.0",
			ServerName:             "media.odyssey.example.org",
			UploadSizeLimit:        "10MB",
			MediaRepoPath:          "/var/odyssey/media",
		},
	}
}
