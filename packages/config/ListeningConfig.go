// Copyright 2026 Rye
// 
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, you can obtain one at http://mozilla.org/MPL/2.0/.

package config

type ListeningConfig struct {
	Federation       bool   `toml:"enable_federation" yaml:"enable_federation"`
	Port             int    `toml:"port" yaml:"port"`
	InterfaceAddress string `toml:"interface_address" yaml:"interface_address"`
	PublicAddress    string `toml:"public_address" yaml:"public_address"`
}