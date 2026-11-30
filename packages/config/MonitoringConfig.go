// Copyright 2026 Rye
// 
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, you can obtain one at http://mozilla.org/MPL/2.0/.

package config

type GlobalMonitoringConfig struct {
	Enabled                     bool   `toml:"enabled" yaml:"enabled"`
	HealthCheckPort             int    `toml:"health_check_port" yaml:"health_check_port"`
	HealthCheckInterfaceAddress string `toml:"health_check_interface_address" yaml:"health_check_interface_address"`
}
type ServerMonitoringConfig struct {
	Enabled                     bool   `toml:"enabled" yaml:"enabled"`
	ServeAlongMatrix            bool   `toml:"serve_along_matrix" yaml:"serve_along_matrix"`
	ServeStandalone             bool   `toml:"serve_standalone" yaml:"serve_standalone"`
	HealthCheckPort             int    `toml:"health_check_port" yaml:"health_check_port"`
	HealthCheckInterfaceAddress string `toml:"health_check_interface_address" yaml:"health_check_interface_address"`
}
