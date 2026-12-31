// Copyright 2026 Rye
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, you can obtain one at http://mozilla.org/MPL/2.0/.

package config

import "github.com/dustin/go-humanize"

type LimitConfig struct {
	// MaxRemoteMediaFileSize defines the maximum size of remote media files
	MaxRemoteMediaFileSize string `mapstructure:"max_remote_media_file_size"`
}

func (lc *LimitConfig) GetMaxRemoteFileSize() (fileSize uint64, err error) {
	fileSize, err = humanize.ParseBytes(lc.MaxRemoteMediaFileSize)
	return fileSize, err
}
