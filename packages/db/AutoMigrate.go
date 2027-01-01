// Copyright 2026 Rye
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, you can obtain one at http://mozilla.org/MPL/2.0/.

package db

import (
	"git.gay/gofedi/fediserv/packages/logger"
	"git.gay/gofedi/fediserv/packages/types"
	mediaTypes "git.gay/gofedi/fediserv/packages/types/media"
	"gorm.io/gorm"
)

func autoMigrate(db *gorm.DB, sn string) error {
	const currentOp = "Auto-migrating database schema"
	logger.InfoLog(logger.NoFedLog{Servername: sn, CurrentOp: currentOp}, "Auto-migrating database schema")
	logger.DebugLog(logger.NoFedLog{Servername: sn, CurrentOp: currentOp}, "Auto-migrating profile database schema")
	err := db.AutoMigrate(&types.Profile{})
	if err != nil {
		return err
	}
	// logger.DebugLog(logger.NoFedLog{Servername: sn, CurrentOp: currentOp}, "Auto-migrating key pair database schema")
	// err = db.AutoMigrate(&types.KeyPair{})
	// if err != nil {
	//	return err
	// }
	logger.DebugLog(logger.NoFedLog{Servername: sn, CurrentOp: currentOp}, "Auto-migrating meta link database schema")
	err = db.AutoMigrate(&types.ExternalMetaLink{})
	if err != nil {
		return err
	}
	logger.DebugLog(logger.NoFedLog{Servername: sn, CurrentOp: currentOp}, "Auto-migrating post database schema")
	err = db.AutoMigrate(&types.Post{})
	if err != nil {
		return err
	}
	logger.DebugLog(logger.NoFedLog{Servername: sn, CurrentOp: currentOp}, "Auto-migrating post metadata database schema")
	err = db.AutoMigrate(&types.PostMetadata{})
	if err != nil {
		return err
	}
	logger.DebugLog(logger.NoFedLog{Servername: sn, CurrentOp: currentOp}, "Auto-migrating mediarecord database schema")
	err = db.AutoMigrate(&mediaTypes.MediaRecord{})
	if err != nil {
		return err
	}
	logger.DebugLog(logger.NoFedLog{Servername: sn, CurrentOp: currentOp}, "Auto-migrating s3 file database schema")
	err = db.AutoMigrate(&mediaTypes.S3File{})
	if err != nil {
		return err
	}
	logger.DebugLog(logger.NoFedLog{Servername: sn, CurrentOp: currentOp}, "Auto-migrating local file database schema")
	err = db.AutoMigrate(&mediaTypes.LocalFile{})
	if err != nil {
		return err
	}
	logger.DebugLog(logger.NoFedLog{Servername: sn, CurrentOp: currentOp}, "Auto-migrating remote file database schema")
	err = db.AutoMigrate(&mediaTypes.RemoteFile{})
	if err != nil {
		return err
	}
	logger.DebugLog(logger.NoFedLog{Servername: sn, CurrentOp: currentOp}, "Auto-migrating database schema completed")
	return nil
}
