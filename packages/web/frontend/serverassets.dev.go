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

//go:build dev
// +build dev

package frontend

import (
	"embed"
	"io/fs"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

func listFS(f embed.FS) {
	entries, _ := fs.ReadDir(f, ".")
	for _, e := range entries {
		logrus.Debugf("entry: %s", e.Name())
	}
}

func serveAssets(e *gin.Engine) {
	logrus.Info("serving assets")
	listFS(stylingFS)
	logrus.Info("serving static assets")
	listFS(assetFS)
	subAssets, _ := fs.Sub(assetFS, "static-assets")
	subStyling, _ := fs.Sub(stylingFS, "styling")
	e.StaticFS("/static", http.FS(subAssets))
	e.StaticFS("/styling", http.FS(subStyling))
}
