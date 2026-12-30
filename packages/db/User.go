// Copyright 2026 Rye
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, you can obtain one at http://mozilla.org/MPL/2.0/.

package db

import (
	"context"

	"git.gay/gofedi/fediserv/packages/types"
	"gorm.io/gorm"
)

func GetUserByUserName(handle string, db *gorm.DB, ctx *context.Context) (profile *types.ProfileData, err error) {
	var user types.ProfileData
	tx := db.Model(&types.ProfileData{}).Where("user_name = ?", handle).First(&user)
	if tx.Error != nil {
		return nil, tx.Error
	}
	return &user, nil
}

func GetUserById(id string, db *gorm.DB, ctx *context.Context) (profile *types.ProfileData, err error) {
	var user types.ProfileData
	tx := db.Model(&types.ProfileData{}).Where("id = ?", id).First(&user)
	if tx.Error != nil {
		return nil, tx.Error
	}
	return &user, nil
}
