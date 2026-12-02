// Copyright 2026 Rye
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, you can obtain one at http://mozilla.org/MPL/2.0/.

package http

import (
	"strings"

	"git.gay/gofedi/fediserv/packages/config"
	"git.gay/gofedi/fediserv/packages/federation/internals"
	"github.com/gin-gonic/gin"
)

func WebfingerServer(cnf config.ServerConfig) func(c *gin.Context) {
	return func(c *gin.Context) {
		requestedResource, qS := c.Params.Get("resource")
		if !qS {
			c.JSON(400, gin.H{"error": "Missing resource parameter"})
			return
		}
		if strings.HasPrefix(requestedResource, "acct:") {
			acctId := strings.TrimPrefix(requestedResource, "acct:")
			internals.UserResourceRequestHandler(acctId)
		}

	}
}
