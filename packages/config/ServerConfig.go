// Copyright 2026 Rye
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, you can obtain one at http://mozilla.org/MPL/2.0/.

package config

import mediaRepoConfig "git.gay/gofedi/fediserv/packages/config/mediaRepo"

type ServerConfig struct {
	ServerName          string                 `mapstructure:"server_name" yaml:"server_name"`
	DBConfig            DBConfig               `mapstructure:"db" yaml:"db"`
	Listening           []ListeningConfig      `mapstructure:"listen" yaml:"listening"`
	ClientConfig        ClientConfig           `mapstructure:"client" yaml:"client"`
	FederationRateLimit int64                  `mapstructure:"federation_rate_limit" yaml:"federation_rate_limit,omitempty"`
	LoggerConfig        LoggerConfig           `mapstructure:"logger" yaml:"logger,omitempty"`
	MonitoringConfig    ServerMonitoringConfig `mapstructure:"monitoring" yaml:"monitoring,omitempty"`
	// MediaRepoConfig defines how media should be handled
	MediaRepoConfig mediaRepoConfig.MediaRepoConfig `mapstructure:"media" yaml:"media,omitempty"`
	WebConfig       WebConfig                       `mapstructure:"web" yaml:"web,omitempty"`
	SecurityConfig  SecurityConfig                  `mapstructure:"security" yaml:"security"`
	// LimitConfig set limits to what is possible
	LimitConfig LimitConfig `mapstructure:"limits" yaml:"limits"`
}
