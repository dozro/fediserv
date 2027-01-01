// Copyright 2026 Rye
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, you can obtain one at http://mozilla.org/MPL/2.0/.

package ClientMediaEndpoints

import (
	"context"
	"net/http"

	"git.gay/gofedi/fediserv/packages/config"
	MediaDb "git.gay/gofedi/fediserv/packages/db/media"
	fileStorageTools "git.gay/gofedi/fediserv/packages/fileStorage/tools"
	"git.gay/gofedi/fediserv/packages/logger"
	mediaTypes "git.gay/gofedi/fediserv/packages/types/media"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func CreateRemoteMedia(cnf *config.Configuration, scnf *config.ServerConfig, db *gorm.DB) func(c *gin.Context) {
	maxMediaSize, mediaSizeErr := cnf.LimitConfig.GetMaxRemoteFileSize()
	currentOp := "creating/adding remote file"
	sn := scnf.ServerName
	if mediaSizeErr != nil {
		logger.ErrorLog(logger.ClientLog{Servername: scnf.ServerName, CurrentOp: currentOp}, "Error getting max media size: %v", mediaSizeErr)
	}
	return func(c *gin.Context) {
		var req RemoteMediaCreationRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			logger.ErrorLog(logger.ClientLog{Servername: sn, CurrentOp: currentOp, ClientIP: c.ClientIP()}, "Error binding JSON: %v", err)
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
			return
		}
		ctx := context.TODO()
		cIp := c.ClientIP()
		size, sha3sum, _, err := fileStorageTools.DownloadBounded(ctx, http.DefaultClient, req.RemoteUrl, "", int64(maxMediaSize), false)
		if err != nil {
			logger.ErrorLog(logger.ClientLog{Servername: sn, CurrentOp: currentOp, ClientIP: c.ClientIP()}, "Size check of %s failed with error: %v", req.RemoteUrl, err)
			c.JSON(http.StatusForbidden, gin.H{"error": "Size check failed with error"})
			return
		}
		mr, err := mediaTypes.NewRemoteFileMediaRecord(mediaTypes.RemoteFileMediaRecordCreationP{
			Url:         req.RemoteUrl,
			AltText:     req.AltText,
			Attr:        req.Attribution,
			SizeBytes:   size,
			ContentType: "TO-DO",
			Sha3sum:     sha3sum,
			ClientIp:    cIp,
		})
		if err != nil {
			c.AbortWithError(http.StatusInternalServerError, err)
		}
		mrr, err := MediaDb.CreateRemoteMedia(db, mr)
		if err != nil {
			c.AbortWithError(http.StatusInternalServerError, err)
		}
		c.JSON(http.StatusCreated, mrr)
	}
}
