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
	"html/template"
	"net/http"

	"git.gay/odyssey/odyssey/internal/config"
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

func homepage(e *gin.Engine, scfg *config.ServerConfig) {
	homeTpl, err := template.ParseFS(
		templatesFS,
		"templates/base.tmpl",
		"templates/pages/home.tmpl",
	)
	if err != nil {
		logrus.Fatal(err)
	}
	e.GET("/", func(c *gin.Context) {
		c.Status(http.StatusOK)
		err := homeTpl.ExecuteTemplate(c.Writer, "base.tmpl", gin.H{
			"Title":            "Home",
			"MatrixServerName": scfg.ServerName,
		})
		if err != nil {
			logrus.WithError(err).Error("render home")
		}
	})
}
