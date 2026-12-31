// Copyright 2026 Rye
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, you can obtain one at http://mozilla.org/MPL/2.0/.

package fedHttpEndpoints

import (
	"context"

	"git.gay/gofedi/fediserv/packages/config"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func WellKnownServer(ge *gin.Engine, cnf *config.ServerConfig, db *gorm.DB, ctx *context.Context) {
	wks := ge.Group("/.well-known")
	wks.GET("/webfinger", WebfingerServer(cnf, db))
}
