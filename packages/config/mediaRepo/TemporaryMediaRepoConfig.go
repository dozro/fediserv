// Copyright 2026 Rye
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, you can obtain one at http://mozilla.org/MPL/2.0/.

package mediaRepoConfig

type TemporaryMediaRepoConfig struct {
	ClearAfterEachRestart bool `mapstructure:"clear_restart"`
}

func (mr *TemporaryMediaRepoConfig) GetType() MediaRepoType {
	return TmpMediaRepo
}

func (mr *TemporaryMediaRepoConfig) GetBasePath() string {
	return "/tmp/fediserv/media"
}
