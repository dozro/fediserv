// Copyright 2026 Rye
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, you can obtain one at http://mozilla.org/MPL/2.0/.

package mediaRepoConfig

type LocalMediaRepoConfig struct {
	// BasePath to the local media repository
	BasePath string `mapstructure:"base_path"`
}

func (lmrc *LocalMediaRepoConfig) GetType() MediaRepoType {
	return LocalMediaRepo
}

func (lmrc *LocalMediaRepoConfig) GetBasePath() string {
	return lmrc.BasePath
}
