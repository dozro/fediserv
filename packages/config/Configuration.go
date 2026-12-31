// Copyright 2026 Rye
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, you can obtain one at http://mozilla.org/MPL/2.0/.

package config

type Configuration struct {
	Version                string                 `mapstructure:"version"`
	ServerConfig           []ServerConfig         `mapstructure:"server"`
	LoggerConfig           LoggerConfig           `mapstructure:"logger"`
	MonitoringConfig       GlobalMonitoringConfig `mapstructure:"monitoring"`
	EnableTestingEndpoints bool                   `mapstructure:"enable_testing_endpoints"`
	// LimitConfig set limits to what is possible (global)
	LimitConfig             LimitConfig   `mapstructure:"limits"`
	ProductConfig           ProductConfig `mapstructure:"product"`
	InternalConfigReadCheck string        `mapstructure:"internal_config_read_check"`
	// WatchForConfigChanges will reload the application on config change TO-DO
	WatchForConfigChanges bool `mapstructure:"watch_for_config_changes"`
}
