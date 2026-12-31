// Copyright 2026 Rye
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, you can obtain one at http://mozilla.org/MPL/2.0/.

package client

import (
	"net/http"
	"strings"

	"git.gay/gofedi/fediserv/packages/config"
	"git.gay/gofedi/fediserv/packages/logger"
	"github.com/gin-gonic/gin"
)

func ApiKeyAuthChecker(scnf *config.ServerConfig, sn string) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := strings.TrimSpace(c.GetHeader("Authorization"))
		if authHeader == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "missing authorization header",
			})
			return
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "invalid authorization header format",
			})
			return
		}

		token := strings.TrimSpace(parts[1])
		if token == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "bearer token is empty",
			})
			return
		}

		if token != scnf.SecurityConfig.ApiKey {
			logger.SecurityLog(logger.ClientLog{Servername: sn, CurrentOp: "Client API Key Auth", ClientIP: c.ClientIP()}, "Invalid API key used")
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "invalid API key. use the API key from your config file",
			})
			return
		}
		/*
			// Validate the token
			userID, err := validateToken(token)
			if err != nil {
				c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
					"error": "invalid or expired token",
				})
				return
			}

		*/
		c.Next()
	}
}
