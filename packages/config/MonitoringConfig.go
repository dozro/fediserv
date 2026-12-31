// Copyright 2026 Rye
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, you can obtain one at http://mozilla.org/MPL/2.0/.

package config

type GlobalMonitoringConfig struct {
	Enabled                     bool   `toml:"enabled" yaml:"enabled"`
	ListeningConfig ListeningConfig `toml:"listen" yaml:"listen"`

}
type ServerMonitoringConfig struct {
	Enabled                     bool   `toml:"enabled" yaml:"enabled"`
	ServeAlong                  bool   `toml:"along" yaml:"along"`
	ServeStandalone             bool   `toml:"standalone" yaml:"standalone"`
	ListeningConfig ListeningConfig `toml:"listen" yaml:"listen"`
}
