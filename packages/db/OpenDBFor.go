package db

import (
	"errors"

	"git.gay/gofedi/fediserv/packages/config"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func OpenDBFor(scfg *config.ServerConfig, cfg *config.Configuration) (db *gorm.DB, err error) {
	dbCfg := scfg.DBConfig
	switch dbCfg.GetType() {
	case "sqlite":
		db, err = gorm.Open(sqlite.Open(dbCfg.GetDSN()), &gorm.Config{})
		if err != nil {
			return nil, err
		}
		if dbCfg.ShouldAutomaticallyMigrate() {
			err := autoMigrate(db, scfg.ServerName)
			if err != nil {
				return nil, err
			}
		}
		return db, err
	}
	return nil, errors.New("unknown db type")
}
