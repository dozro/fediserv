// Copyright 2026 Rye
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, you can obtain one at http://mozilla.org/MPL/2.0/.

package fedHttpEndpoints

import (
	"context"
	"net/http"

	"git.gay/gofedi/fediserv/packages/config"
	"git.gay/gofedi/fediserv/packages/constants"
	PostsDb "git.gay/gofedi/fediserv/packages/db/posts"
	fedpathbuilder "git.gay/gofedi/fediserv/packages/federation/fed-path-builder"
	"git.gay/gofedi/fediserv/packages/federation/types"
	"git.gay/gofedi/fediserv/packages/federation/types/apcontext"
	"github.com/gin-gonic/gin"
	"github.com/go-ap/jsonld"
	"gorm.io/gorm"
)

func PostGetEndpoint(cnf *config.ServerConfig, db *gorm.DB, ctx *context.Context) func(c *gin.Context) {
	return func(c *gin.Context) {
		postId := c.Param("postId")
		p, err := PostsDb.GetPostById(db, postId)
		actId := p.Metadata.PostedById
		if err != nil {
			c.AbortWithError(http.StatusInternalServerError, err)
			return
		}
		payload := types.FedPost{
			Context: jsonld.Context{
				apcontext.ContextElementActivitystreams,
				apcontext.ContextElementOstatusNs,
				apcontext.ContextElementToot,
				apcontext.ContextElementAtomUri,
				apcontext.ContextElementMisskeyNs,
				apcontext.ContextElementGtsNs,
				apcontext.ContextElementFedisurfNs,
				apcontext.ContextElementLitePubNs,
				apcontext.ContextElementEmoji,
				apcontext.ContextElementDirectMessage,
				apcontext.ContextElementDiscoverable,
				apcontext.ContextElementDiscussionUrl,
				apcontext.ContextElementFsRobots,
				apcontext.ContextElementFsPostContentServerHMAC,
			},
			ID:        fedpathbuilder.PostIRIBuilder(cnf, actId, p.PostId),
			Summary:   p.Title,
			Published: p.Metadata.FirstPublished,
		}
		raw, err := jsonld.Marshal(payload)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "marshal failed"})
			return
		}

		c.Data(http.StatusOK, constants.JsonLdType, raw)
	}
}
