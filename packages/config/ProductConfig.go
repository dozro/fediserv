// Copyright 2026 Rye
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, you can obtain one at http://mozilla.org/MPL/2.0/.

package config

type ProductConfig struct {
	SoftName string `toml:"soft_name" yaml:"soft_name" mapstructure:"soft_name"`
	CodeName string `toml:"code_name" yaml:"code_name" mapstructure:"code_name"`
}
