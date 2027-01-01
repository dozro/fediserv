// Copyright 2026 Rye
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, you can obtain one at http://mozilla.org/MPL/2.0/.

package ClientMediaEndpoints

import (
	"net/http"

	"git.gay/gofedi/fediserv/packages/config"
	MediaDb "git.gay/gofedi/fediserv/packages/db/media"
	"git.gay/gofedi/fediserv/packages/fileStorage"
	mediaTypes "git.gay/gofedi/fediserv/packages/types/media"
	simplesTypes "git.gay/gofedi/fediserv/packages/types/simples"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func MediaProxyGET(cnf *config.Configuration, scnf *config.ServerConfig, db *gorm.DB, fs fileStorage.FileStorageI) func(c *gin.Context) {
	return func(c *gin.Context) {
		sFileId := c.Query("file_id")
		if sFileId == "" {
			c.AbortWithStatus(http.StatusNotAcceptable)
			return
		}
		fileId := simplesTypes.FileId(sFileId)
		mr, err := MediaDb.GetMediaRecordById(db, fileId)
		if err != nil {
			c.AbortWithError(http.StatusInternalServerError, err)
			return
		}
		if mr.Kind == mediaTypes.FileKindLocal {
			fE, cE := fs.FileExists(fileId)
			if cE != nil {
				c.AbortWithError(http.StatusInternalServerError, err)
				return
			}
			if !fE {
				c.AbortWithStatus(http.StatusNotFound)
				return
			}
			file, err := fs.GetFile(fileId)
			if err != nil {
				c.AbortWithError(http.StatusInternalServerError, err)
			}
			c.Data(http.StatusOK, mr.ContentType, file)
			return
		} else {
			c.AbortWithStatus(http.StatusNotImplemented)
			return
		}
	}
}
