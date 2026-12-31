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
	"git.gay/gofedi/fediserv/packages/logger"
	ClientProfileEndpoints "git.gay/gofedi/fediserv/packages/web/client/ProfileEndpoints"
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

func StartClientServer(cnf config.ServerConfig, gcnf *config.Configuration, db *gorm.DB) {
	if len(cnf.Listening) < 1 {
		logrus.Fatalf("Missing listening config for %s", cnf.ServerName)
	}
	logger.InfoLog(logger.NoFedLog{Servername: cnf.ServerName, CurrentOp: "Starting Client Server"}, "Starting client (API) server %s, listening on %s:%d", cnf.ServerName, cnf.ClientConfig.Listening.InterfaceAddress, cnf.ClientConfig.Listening.Port)
	router := gin.Default()
	router.Use(gin.Recovery())
	router.Use(ApiKeyAuthChecker(&cnf.ClientConfig, cnf.ServerName))
	ae := router.Group("/api/v1")
	ae.GET("/ping", func(ctx *gin.Context) {ctx.JSON(http.StatusOK, gin.H{"message": "pong"})})
	ae.POST("/profile", ClientProfileEndpoints.CreateProfile(cnf.ServerName, db))
	ae.GET("/profile/@:username", ClientProfileEndpoints.GetProfileByUserName(cnf.ServerName, db))
	err := router.Run(fmt.Sprintf("%s:%d", cnf.ClientConfig.Listening.InterfaceAddress, cnf.ClientConfig.Listening.Port))
	if err != nil {
		logrus.Fatal(err)
	}

}
