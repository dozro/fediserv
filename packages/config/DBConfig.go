// Copyright 2026 Rye
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, you can obtain one at http://mozilla.org/MPL/2.0/.

package config

type DBType string

const (
	DBSQLite DBType = "sqlite"
)

type DBConfig struct {
	Type                DBType `mapstructure:"type"`
	AutomaticMigrations bool   `mapstructure:"automatic_migrations"`
	SqliteConfig        `mapstructure:"sqlite"`
}

type SqliteConfig struct {
	Path string `mapstructure:"path"`
}
