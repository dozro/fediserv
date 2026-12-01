// Copyright 2026 Rye
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, you can obtain one at http://mozilla.org/MPL/2.0/.

package config

import (
	"io"
	"os"
)

type LocalMediaRepoConfig struct {
	// BasePath to the local media repository
	BasePath string `toml:"base_path" yaml:"basePath" json:"base_path" xml:"BasePath"`
}

func (c *LocalMediaRepoConfig) IsLocal() bool {
	return true
}

func (c *LocalMediaRepoConfig) NeedsNetworkAccess() bool {
	return false
}

func (c *LocalMediaRepoConfig) GetFile(fileId string) (io.ReadCloser, error) {
	return os.Open(c.BasePath + fileId)
}

func (c *LocalMediaRepoConfig) GetType() string {
	return "local"
}
