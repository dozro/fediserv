// Copyright 2026 Rye
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, you can obtain one at http://mozilla.org/MPL/2.0/.

package db

import (
	"git.gay/gofedi/fediserv/packages/logger"
	"git.gay/gofedi/fediserv/packages/types"
	"gorm.io/gorm"
)

func autoMigrate(db *gorm.DB, sn string) error {
	logger.DebugLog(logger.NoFedLog{Servername: sn, CurrentOp: "Auto-migrating database schema"}, "Auto-migrating database schema")
	err := db.AutoMigrate(&types.Profile{})
	if err != nil {
		return err
	}
	err = db.AutoMigrate(&types.KeyPair{})
	if err != nil {
		return err
	}
	err = db.AutoMigrate(&types.ExternalMetaLink{})
	if err != nil {
		return err
	}
	err = db.AutoMigrate(&types.Post{})
	if err != nil {
		return err
	}
	err = db.AutoMigrate(&types.PostMetadata{})
	if err != nil {
		return err
	}
	err = db.AutoMigrate(&types.FSMediaFile{})
	if err != nil {
		return err
	}
	logger.DebugLog(logger.NoFedLog{Servername: sn, CurrentOp: "Auto-migrating database schema"}, "Auto-migrating database schema completed")
	return nil
}
