// Copyright 2026 Rye
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, you can obtain one at http://mozilla.org/MPL/2.0/.

package ProfilesDb

import (
	"git.gay/gofedi/fediserv/packages/types"
	"gorm.io/gorm"
)

func GetProfileByUsername(db *gorm.DB, username string) (*types.Profile, error) {
	var profile types.Profile
	result := db.Model(&types.Profile{}).Where("user_name = ?", username).First(&profile)
	if result.Error != nil {
		return nil, result.Error
	}
	return &profile, nil
}

func GetProfileById(db *gorm.DB, id string) (*types.Profile, error) {
	var profile types.Profile
	result := db.Model(&types.Profile{}).Where("profile_id = ?", id).First(&profile)
	if result.Error != nil {
		return nil, result.Error
	}
	return &profile, nil
}
