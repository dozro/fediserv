// Copyright 2026 Rye
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, you can obtain one at http://mozilla.org/MPL/2.0/.

package config

type ServerConfig struct {
	ServerName             string                 `toml:"server_name" yaml:"server_name"`
	DBConfig               DBConfig               `toml:"db" yaml:"db"`
	Listening              []ListeningConfig      `toml:"listen" yaml:"listening"`
	ClientConfig           ClientConfig           `toml:"client" yaml:"client"`
	FederationRateLimit    int64                  `toml:"federation_rate_limit" yaml:"federation_rate_limit,omitempty"`
	EnableTestingEndpoints bool                   `toml:"enable_testing_endpoints" yaml:"enable_testing_endpoints"`
	LoggerConfig           LoggerConfig           `toml:"logger" yaml:"logger,omitempty"`
	MonitoringConfig       ServerMonitoringConfig `toml:"monitoring" yaml:"monitoring,omitempty"`
	MediaRepoConfig        MediaRepoConfig        `toml:"media" yaml:"media,omitempty"`
	WebConfig              WebConfig              `toml:"web_config" yaml:"web_config,omitempty"`
	ApiKey                 string                 `toml:"api_key" yaml:"api_key,omitempty"`
}
