// Copyright 2026 Rye
// 
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, you can obtain one at http://mozilla.org/MPL/2.0/.

package config

type DBConfig struct {
	Type     string `toml:"type" json:"type" yaml:"type"`
	Host     string `toml:"db_host" json:"db_host" yaml:"db_host"`
	Port     int    `toml:"db_port" json:"db_port" yaml:"db_port"`
	SSL      bool   `toml:"db_ssl" json:"db_ssl" yaml:"db_ssl"`
	Username string `toml:"db_username" json:"db_username" yaml:"db_username"`
	Password string `toml:"password" json:"password" yaml:"password"`
}