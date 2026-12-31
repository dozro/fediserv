// Copyright 2026 Rye
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, you can obtain one at http://mozilla.org/MPL/2.0/.

package config

type GlobalMonitoringConfig struct {
	Enabled         bool            `mapstructure:"enabled"`
	ListeningConfig ListeningConfig `mapstructure:"listen"`
}
type ServerMonitoringConfig struct {
	Enabled         bool            `mapstructure:"enabled"`
	ServeAlong      bool            `mapstructure:"along"`
	ServeStandalone bool            `mapstructure:"standalone"`
	ListeningConfig ListeningConfig `mapstructure:"listen"`
}
