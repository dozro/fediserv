// Copyright 2026 Rye
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, you can obtain one at http://mozilla.org/MPL/2.0/.

package fedHttpEndpoints

import (
	"context"
	"fmt"
	"net/http"

	"git.gay/gofedi/fediserv/packages/config"
	"git.gay/gofedi/fediserv/packages/constants"
	ProfilesDb "git.gay/gofedi/fediserv/packages/db/profiles"
	fedpathbuilder "git.gay/gofedi/fediserv/packages/federation/fed-path-builder"
	"git.gay/gofedi/fediserv/packages/federation/types"
	"git.gay/gofedi/fediserv/packages/federation/types/apcontext"
	"github.com/gin-gonic/gin"
	"github.com/go-ap/jsonld"
	"gorm.io/gorm"
)

func ActorGetEndpoint(cnf *config.ServerConfig, db *gorm.DB, ctx *context.Context) func(c *gin.Context) {
	return func(c *gin.Context) {
		actorId := c.Param("actorId")
		p, err := ProfilesDb.GetProfileById(db, actorId)
		if err != nil {
			c.AbortWithError(http.StatusInternalServerError, err)
			return
		}
		if p == nil {
			c.AbortWithError(http.StatusInternalServerError, fmt.Errorf("no profile data returned for %s", actorId))
		}
		kp := p.Metadata.MainKeyPair
		pk := types.PublicKey{
			ID:           jsonld.IRI(fmt.Sprintf("%s#main-key", fedpathbuilder.ActorEndpointURLBuilder(cnf, p.ProfileId))),
			Owner:        fedpathbuilder.ActorEndpointIRIBuilder(cnf, p.ProfileId),
			PublicKeyPem: kp.PublicKey,
		}
		var pType string
		if p.Metadata.IsBot {
			pType = "Service"
		} else {
			pType = "Person"
		}
		payload := types.FedActor{
			Context: jsonld.Context{
				apcontext.ContextElementActivitystreams,
				apcontext.ContextElementSecurity,
				apcontext.ContextElementManuallyApprovesFollowers,
				apcontext.ContextElementFedibirdNs,
				apcontext.ContextElementQuoteUri,
				apcontext.ContextElementQuoteUrl,
				apcontext.ContextElementToot,
				apcontext.ContextElementDiscoverable,
				apcontext.ContextElementEmoji,
				apcontext.ContextElementIndexable,
				apcontext.ContextElementFeatured,
				apcontext.ContextElementMisskeyNs,
				apcontext.ContextElementSchemaNs,
				apcontext.ContextElementIsCat,
				apcontext.ContextElementFirefishNs,
				apcontext.ContextElementSpeakAsCat,
				apcontext.ContextElementSharkeyNs,
				apcontext.ContextElementSharkeyEnableRSS,
				apcontext.ContextElementSharkeyHideOnlineStatus,
				apcontext.ContextElementSharkeyBackgroundUrl,
				apcontext.ContextElementSharkeyListenbrainz,
				apcontext.ContextElementMemorial,
				apcontext.ContextElementShowFeatured,
				apcontext.ContextElementSuspended,
				apcontext.ContextElementShowMedia,
				apcontext.ContextElementGtsNs,
				apcontext.ContextElementGtsCanQuote,
				apcontext.ContextElementHashtag,
				apcontext.ContextElementFedisurfNs,
				apcontext.ContextElementFsRobots,
				apcontext.ContextElementFsColabPolicy,
				apcontext.ContextElementFsColabAllowedWith,
				apcontext.ContextElementFsIdentityIntegrityServerHMAC,
				apcontext.ContextElementPronouns,
			},
			ID:                fedpathbuilder.ActorEndpointIRIBuilder(cnf, p.ProfileId),
			Type:              pType,
			PreferredUsername: p.UserName,
			Name:              p.DisplayName,
			IdentityHmac:      p.IdentityIntegrityCheck,
			Summary:           p.Bio.PlainText,

			Inbox:     fedpathbuilder.ActorInboxIRIBuilder(cnf, p.ProfileId),
			Outbox:    fedpathbuilder.ActorOutboxIRIBuilder(cnf, p.ProfileId),
			Followers: fedpathbuilder.ActorFollowersIRIBuilder(cnf, p.ProfileId),
			Following: fedpathbuilder.ActorFollowingIRIBuilder(cnf, p.ProfileId),

			PubKey: &pk,

			ManuallyApprovesFollowers: p.Metadata.ManuallyApprovesFollowers,
			Discoverable:              p.Metadata.Discoverable,
			Indexable:                 p.Metadata.Indexable,
			RobotsPolicy:              p.Metadata.RobotsPolicy,
		}
		raw, err := jsonld.Marshal(payload)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "marshal failed"})
			return
		}

		c.Data(http.StatusOK, constants.JsonLdType, raw)
	}
}
