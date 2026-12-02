package db

import (
	"git.gay/gofedi/fediserv/packages/logger"
	"git.gay/gofedi/fediserv/packages/types"
	"gorm.io/gorm"
)

func autoMigrate(db *gorm.DB, sn string) error {
	logger.DebugLog(logger.LogArgsNoFed{Servername: sn, CurrentOp: "Auto-migrating database schema"}, "Auto-migrating database schema")
	err := db.AutoMigrate(&types.ProfileData{})
	if err != nil {
		return err
	}
	err = db.AutoMigrate(&types.PostData{})
	if err != nil {
		return err
	}
	err = db.AutoMigrate(&types.FSMediaFile{})
	if err != nil {
		return err
	}
	logger.DebugLog(logger.LogArgsNoFed{Servername: sn, CurrentOp: "Auto-migrating database schema"}, "Auto-migrating database schema completed")
	return nil
}
