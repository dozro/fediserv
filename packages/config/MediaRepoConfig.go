// Copyright 2026 Rye
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, you can obtain one at http://mozilla.org/MPL/2.0/.

package config

type MediaRepoConfig struct {
	// Type of media repository (e.g., "local", "s3", "gcs")
	Type                  string `toml:"type" yaml:"type"`
	MediaRepoConfigAccess `toml:"access" yaml:"access"`
}
