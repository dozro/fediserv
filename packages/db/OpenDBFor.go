// Copyright 2026 Rye
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, you can obtain one at http://mozilla.org/MPL/2.0/.

package db

import (
	"fmt"

	"git.gay/gofedi/fediserv/packages/config"
	"git.gay/gofedi/fediserv/packages/logger"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func OpenDBFor(scfg *config.ServerConfig, cfg *config.Configuration) (db *gorm.DB, err error) {
	dbCfg := scfg.DBConfig
	curOp := fmt.Sprintf("db open for %s", scfg.ServerName)
	logger.DebugLog(logger.NoFedLog{CurrentOp: curOp, Servername: scfg.ServerName}, "starting opening database")
	switch dbCfg.Type {
	case config.DBSQLite:
		logger.InfoLog(logger.NoFedLog{CurrentOp: curOp, Servername: scfg.ServerName}, "we are working with a SQLite database, so I will open that")
		db, err = gorm.Open(sqlite.Open(dbCfg.SqliteConfig.Path), &gorm.Config{})
		if err != nil {
			return nil, err
		}
		if dbCfg.AutomaticMigrations {
			err := autoMigrate(db, scfg.ServerName)
			if err != nil {
				return nil, err
			}
		}
		return db, err
	}
	return nil, fmt.Errorf("unknown db type: %s", dbCfg.Type)
}
