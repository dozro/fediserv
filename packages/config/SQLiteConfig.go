// Copyright 2026 Rye
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, you can obtain one at http://mozilla.org/MPL/2.0/.

package config

type SQLiteConfig struct {
	Path                string `toml:"path" json:"path" yaml:"path" xml:"path"`
	AutomaticMigrations bool   `toml:"automatic_migrations" json:"automatic_migrations" yaml:"automatic_migrations" xml:"automatic_migrations"`
}

func (s SQLiteConfig) GetType() string {
	return "sqlite"
}

func (s SQLiteConfig) IsLocal() bool {
	return true
}

func (s SQLiteConfig) GetDSN() string {
	return s.Path
}

func (s SQLiteConfig) ShouldAutomaticallyMigrate() bool {
	return s.AutomaticMigrations
}
