// Copyright 2026 Rye
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, you can obtain one at http://mozilla.org/MPL/2.0/.

package federation

import (
	"context"
	"fmt"

	"git.gay/gofedi/fediserv/packages/config"
	"git.gay/gofedi/fediserv/packages/constants"
	fedHttpEndpoints "git.gay/gofedi/fediserv/packages/federation/http"
	"git.gay/gofedi/fediserv/packages/fileStorage"
	"git.gay/gofedi/fediserv/packages/logger"
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

func FederationServer(cnf *config.ServerConfig, gcnf *config.Configuration, db *gorm.DB, fs fileStorage.FileStorageI) {
	if len(cnf.Listening) < 1 {
		logrus.Fatalf("Missing listening config for %s", cnf.ServerName)
	}
	backgroundContext := context.Background()
	logger.InfoLog(logger.NoFedLog{Servername: cnf.ServerName, CurrentOp: "Starting"}, "Starting server %s, listening on %s:%d", cnf.ServerName, cnf.Listening[0].InterfaceAddress, cnf.Listening[0].Port)
	fedRatelimit := rateLimit(cnf.FederationRateLimit)
	router := gin.Default()
	router.Use(gin.Recovery())
	router.Use(fedRatelimit)
	fedHttpEndpoints.WellKnownServer(router, cnf, db, &backgroundContext)
	actG := router.Group(constants.FedActorPath)
	actG.GET(":actorId", fedHttpEndpoints.ActorGetEndpoint(cnf, db, &backgroundContext))
	actG.GET(":actorId/!/:postId", fedHttpEndpoints.PostGetEndpoint(cnf, db, &backgroundContext))
	err := router.Run(fmt.Sprintf("%s:%d", cnf.Listening[0].InterfaceAddress, cnf.Listening[0].Port))
	if err != nil {
		logrus.Fatal(err)
	}
}
