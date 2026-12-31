// Copyright 2026 Rye
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, you can obtain one at http://mozilla.org/MPL/2.0/.

package ClientProfileEndpoints

import (
	ProfilesDb "git.gay/gofedi/fediserv/packages/db/profiles"
	"git.gay/gofedi/fediserv/packages/logger"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func GetProfileByUserName(sn string, db *gorm.DB) func(c *gin.Context) {
	return func(c *gin.Context) {
		logger.DebugLog(logger.ClientLog{CurrentOp: "ProfileEndpoints", Servername: sn, ClientIP: c.ClientIP()}, "GetProfileByUserName called")
		un, ex := c.Params.Get("username")
		if ex != true {
			c.JSON(400, gin.H{"error": "Missing username parameter"})
			return
		}
		pd, err := ProfilesDb.GetProfileByUsername(db, un)
		if err != nil {
			c.JSON(404, gin.H{"error": "Profile not found"})
			return
		}
		c.JSON(200, pd)
	}
}
