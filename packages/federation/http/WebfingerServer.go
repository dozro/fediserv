// Copyright 2026 Rye
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, you can obtain one at http://mozilla.org/MPL/2.0/.

package http

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"git.gay/gofedi/fediserv/packages/config"
	"git.gay/gofedi/fediserv/packages/constants"
	"git.gay/gofedi/fediserv/packages/db/profiles"
	fedpathbuilder "git.gay/gofedi/fediserv/packages/federation/fed-path-builder"
	"git.gay/gofedi/fediserv/packages/federation/types"
	"git.gay/gofedi/fediserv/packages/helper"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func WebfingerServer(cnf config.ServerConfig, db *gorm.DB) func(c *gin.Context) {
	return func(c *gin.Context) {
		requestedResource, qS := c.Params.Get("resource")
		if !qS {
			c.JSON(400, gin.H{"error": "Missing resource parameter"})
			return
		}
		if strings.HasPrefix(requestedResource, "acct:") {
			handle := strings.TrimPrefix(requestedResource, "acct:")
			p, err := profiles.GetProfileByUsername(db, handle)
			if err != nil {
				c.AbortWithError(500, err)
				return
			}
			payload := types.ActorFinger{
				Subject: requestedResource,
				Aliases: []string{requestedResource},
				Links: []types.ActorFingerLink{
					types.ActorFingerLink{
						Rel: constants.SelfRel,
						Href: fedpathbuilder.ActorEndpointURLBuilder(cnf, p.ProfileId),
						Type: constants.ActivityJsonType,
					},
					types.ActorFingerLink{
						Rel: constants.ProfilePageRel,
						Href: helper.UrlBuilder(cnf.ServerName, fmt.Sprintf("%s/%s", constants.UiActorPath, p.UserName)),
						Type: constants.HtmlType,
					},
				},
			}
			raw, err := json.Marshal(payload)
			if err != nil {
				c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "marshal failed"})
				return
			}

			c.Data(http.StatusOK, "application/jrd+json; charset=utf-8", raw)
		}


	}
}
