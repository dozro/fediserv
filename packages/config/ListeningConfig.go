// Copyright 2026 Rye
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, you can obtain one at http://mozilla.org/MPL/2.0/.

package config

type ListeningConfig struct {
	Federation       bool   `mapstructure:"enable_federation"`
	Port             int    `mapstructure:"port"`
	InterfaceAddress string `mapstructure:"interface_address"`
	PublicAddress    string `mapstructure:"public_address"`
}
