// Copyright 2026 Rye
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, you can obtain one at http://mozilla.org/MPL/2.0/.

package starter

import (
	"fmt"

	"git.gay/gofedi/fediserv/packages/config"
	mediaRepoConfig "git.gay/gofedi/fediserv/packages/config/mediaRepo"
	db2 "git.gay/gofedi/fediserv/packages/db"
	"git.gay/gofedi/fediserv/packages/federation"
	"git.gay/gofedi/fediserv/packages/fileStorage"
	"git.gay/gofedi/fediserv/packages/web/client"
	"git.gay/gofedi/fediserv/packages/web/frontend"
	"github.com/sirupsen/logrus"
)

func startFor(scfg *config.ServerConfig, cfg *config.Configuration) {
	if scfg == nil {
		logrus.Fatal("The server configuration is undefined. I can't work without it. I will quit.")
	}
	logrus.Infof("starting partial server for %s in own routine", scfg.ServerName)
	db, dbErr := db2.OpenDBFor(scfg, cfg)
	if dbErr != nil {
		logrus.Fatalf("Failed to open database for %s: %v", scfg.ServerName, dbErr)
	}
	var fs fileStorage.FileStorageI
	if scfg.MediaRepoConfig.DevOverride || scfg.MediaRepoConfig.GetType() == mediaRepoConfig.TmpMediaRepo {
		fs = fileStorage.NewLocalFileStorage(scfg.MediaRepoConfig.LocalStore.GetBasePath(), fmt.Sprintf("%s/%s", scfg.ClientConfig.Listening.PublicAddress, "file-proxy"))
	}
	go federation.FederationServer(scfg, cfg, db, fs)
	if scfg.ClientConfig.Enabled {
		logrus.Infof("starting client server for %s in own routine", scfg.ServerName)
		go client.StartClientServer(scfg, cfg, db, fs)
	}
	logrus.Infof("starting standalone monitoring server for %s in own routine", scfg.ServerName)
	//go monitoring.ServerHealthcheckStandalone(&scfg)
	go frontend.StartWeb(scfg, db, fs)
}
