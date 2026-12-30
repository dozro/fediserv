// Copyright 2026 Rye
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, you can obtain one at http://mozilla.org/MPL/2.0/.

package http

import (
	"context"

	"git.gay/gofedi/fediserv/packages/config"
	"git.gay/gofedi/fediserv/packages/db/profiles"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func ActorEndpoint(cnf config.ServerConfig, db *gorm.DB, ctx *context.Context) func(c *gin.Context) {
	return func(c *gin.Context){
		actorId := c.Param("actorId")
		_, err := profiles.GetProfileById(db, actorId)
		if err != nil {
			c.AbortWithError(500, err)
		}

	}
}
