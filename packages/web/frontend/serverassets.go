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

//go:build !dev

package frontend

import (
	"io/fs"
	"net/http"

	"github.com/gin-gonic/gin"
)

func serveAssets(e *gin.Engine) {
	subAssets, _ := fs.Sub(assetFS, "static-assets")
	subStyling, _ := fs.Sub(stylingFS, "styling")
	e.StaticFS("/static", http.FS(subAssets))
	e.StaticFS("/styling", http.FS(subStyling))
}
