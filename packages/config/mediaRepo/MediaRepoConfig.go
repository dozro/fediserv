// Copyright 2026 Rye
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, you can obtain one at http://mozilla.org/MPL/2.0/.

package mediaRepoConfig

import "git.gay/gofedi/fediserv/packages/helper"

type MediaRepoType string

const (
	LocalMediaRepo MediaRepoType = "local"
	S3MediaRepo    MediaRepoType = "s3"
	TmpMediaRepo   MediaRepoType = "tmp"
)

type MediaRepoConfig struct {
	Type MediaRepoType `mapstructure:"type"`
	// DevOverride will set it to "tmp" when in a dev build even when Type says something else
	DevOverride                    bool                 `mapstructure:"dev_override"`
	LocalStore                     LocalMediaRepoConfig `mapstructure:"local,omitempty"`
	S3Config                       S3MediaRepoConfig    `mapstructure:"s3,omitempty"`
	CacheRemoteFilesInOwnMediaRepo bool                 `mapstructure:"cache_remote"`
	ProxyFileAccess                bool                 `mapstructure:"proxy"`
}

func (mrc *MediaRepoConfig) GetType() MediaRepoType {
	if mrc.DevOverride && helper.IsDevBuild {
		return TmpMediaRepo
	}
	return mrc.Type
}
