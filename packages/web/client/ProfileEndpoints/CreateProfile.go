// Copyright 2026 Rye
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, you can obtain one at http://mozilla.org/MPL/2.0/.

package ClientProfileEndpoints

import (
	"net/http"

	"git.gay/gofedi/fediserv/packages/apcrypto"
	"git.gay/gofedi/fediserv/packages/config"
	ProfilesDb "git.gay/gofedi/fediserv/packages/db/profiles"
	"git.gay/gofedi/fediserv/packages/logger"
	"git.gay/gofedi/fediserv/packages/types"
	clientTypes "git.gay/gofedi/fediserv/packages/web/client/types"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func CreateProfile(sn string, db *gorm.DB, scnf *config.ServerConfig) func(c *gin.Context) {
	currentOp := "CreateProfile"
	key := scnf.SecurityConfig.HmacKey
	return func(c *gin.Context) {
		var req clientTypes.CreateProfileRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			logger.ErrorLog(logger.ClientLog{Servername: sn, CurrentOp: currentOp, ClientIP: c.ClientIP()}, "Error binding JSON: %v", err)
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
			return
		}
		logger.InfoLog(logger.ClientLog{Servername: sn, CurrentOp: currentOp}, "Received request to create profile with username %s", req.ProfileData.UserName)
		privK, pubK, kE := apcrypto.GenerateActorKeyPair(4096)
		if kE != nil {
			logger.ErrorLog(logger.ClientLog{Servername: sn, CurrentOp: currentOp, ClientIP: c.ClientIP()}, "Error generating keypair: %v", kE)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Error generating keypair"})
		}
		pd := req.ProfileData
		cpd, dbErr := ProfilesDb.CreateNewProfile(db, types.NewProfileData(pd, privK, pubK, "RSA4096", key, c.ClientIP()))
		if dbErr != nil {
			logger.ErrorLog(logger.ClientLog{Servername: sn, CurrentOp: currentOp, ClientIP: c.ClientIP()}, "Error creating profile: %v", dbErr)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Error creating profile"})
			return
		}
		resp := clientTypes.CreateProfileResponse{
			Message:             "Profile created successfully",
			ProfileId:           cpd.ProfileId,
			ProfileIdentityHMAC: cpd.IdentityIntegrityCheck,
		}
		c.JSON(http.StatusCreated, resp)
		logger.InfoLog(logger.ClientLog{Servername: sn, CurrentOp: currentOp, ClientIP: c.ClientIP()}, "Profile created successfully with ID %s and username %s", cpd.ProfileId, cpd.UserName)
	}
}
