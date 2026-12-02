// Copyright 2026 Rye
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, you can obtain one at http://mozilla.org/MPL/2.0/.

package http

import (
	"github.com/gin-gonic/gin"
)

func WebfingerServer(serverAddress string, serverPort int) func(c *gin.Context) {
	return func(c *gin.Context) {
		requestedResource := c.Params.Get("resource")
		// Do something with the requested resource, e.g., look it up in a databas
	}
}
