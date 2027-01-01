// Copyright 2026 Rye
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, you can obtain one at http://mozilla.org/MPL/2.0/.

package client

import (
	"fmt"
	"net/http"

	"git.gay/gofedi/fediserv/packages/config"
	"git.gay/gofedi/fediserv/packages/fileStorage"
	"git.gay/gofedi/fediserv/packages/logger"
	ClientMediaEndpoints "git.gay/gofedi/fediserv/packages/web/client/MediaEndpoints"
	ClientProfileEndpoints "git.gay/gofedi/fediserv/packages/web/client/ProfileEndpoints"
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

func StartClientServer(scnf *config.ServerConfig, cnf *config.Configuration, db *gorm.DB, fs fileStorage.FileStorageI) {
	if len(scnf.Listening) < 1 {
		logrus.Fatalf("Missing listening config for %s", scnf.ServerName)
	}
	logger.InfoLog(logger.NoFedLog{Servername: scnf.ServerName, CurrentOp: "Starting Client Server"}, "Starting client (API) server %s, listening on %s:%d", scnf.ServerName, scnf.ClientConfig.Listening.InterfaceAddress, scnf.ClientConfig.Listening.Port)
	router := gin.Default()
	router.Use(gin.Recovery())
	router.Use(ApiKeyAuthChecker(scnf, scnf.ServerName))
	ae := router.Group("/api/v1")
	ae.GET("/ping", func(ctx *gin.Context) { ctx.JSON(http.StatusOK, gin.H{"message": "pong"}) })
	ae.POST("/profile", ClientProfileEndpoints.CreateProfile(scnf.ServerName, db, scnf))
	ae.GET("/profile/@:username", ClientProfileEndpoints.GetProfileByUserName(scnf.ServerName, db))
	mee := ae.Group("media")
	mee.POST("addRemote", ClientMediaEndpoints.CreateRemoteMedia(cnf, scnf, db))
	mee.GET("proxy", ClientMediaEndpoints.MediaProxyGET(cnf, scnf, db, fs))
	err := router.Run(fmt.Sprintf("%s:%d", scnf.ClientConfig.Listening.InterfaceAddress, scnf.ClientConfig.Listening.Port))
	if err != nil {
		logrus.Fatal(err)
	}

}
