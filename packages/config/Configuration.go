// Copyright 2026 Rye
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, you can obtain one at http://mozilla.org/MPL/2.0/.

package config

type Configuration struct {
	Version                string                 `toml:"version" yaml:"version"`
	ServerConfig           []ServerConfig         `toml:"server" yaml:"server"`
	LoggerConfig           LoggerConfig           `toml:"logger" yaml:"logger"`
	MonitoringConfig       GlobalMonitoringConfig `toml:"monitoring" yaml:"monitoring"`
	EnableTestingEndpoints bool                   `toml:"enable_testing_endpoints" yaml:"enable_testing_endpoints"`
}
