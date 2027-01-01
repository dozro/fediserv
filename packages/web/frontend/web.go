// Copyright 2026 Rye
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package frontend

import (
	"embed"
	"fmt"

	"git.gay/gofedi/fediserv/packages/config"
	"git.gay/gofedi/fediserv/packages/fileStorage"
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

//go:embed templates/*
var templatesFS embed.FS

//go:embed styling/*
var stylingFS embed.FS

//go:embed static-assets/*
var assetFS embed.FS

func StartWeb(scfg *config.ServerConfig, db *gorm.DB, fs fileStorage.FileStorageI) {
	router := gin.Default()
	router.Use(gin.Recovery())

	homepage(router, scfg)
	profilepage(router, scfg, db)
	serveAssets(router)

	logrus.Infof("Starting frontend web server on %s:%d", scfg.WebConfig.Listen.InterfaceAddress, scfg.WebConfig.Listen.Port)
	go router.Run(fmt.Sprintf("%s:%d", scfg.WebConfig.Listen.InterfaceAddress, scfg.WebConfig.Listen.Port))
}
