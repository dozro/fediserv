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
	"fmt"
	"html/template"
	"net/http"

	"git.gay/odyssey/odyssey/internal/config"
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

func profilepage(e *gin.Engine, scfg *config.ServerConfig) {
	profileTpl, err := template.ParseFS(
		templatesFS,
		"templates/base.tmpl",
		"templates/profile.tmpl",
	)
	if err != nil {
		logrus.Fatal(err)
	}
	e.GET("/@:username", func(c *gin.Context) {
		username := c.Param("username")
		c.Status(http.StatusOK)
		err := profileTpl.ExecuteTemplate(c.Writer, "base.tmpl", gin.H{
			"Title":            fmt.Sprintf("Profile: %s", username),
			"DisplayName":      username,
			"MatrixLink":       fmt.Sprintf("https://matrix.to/#/@%s:%s", username, scfg.ServerName),
			"MatrixHandle":     fmt.Sprintf("@%s:%s", username, scfg.ServerName),
			"MatrixServerName": scfg.ServerName,
		})
		if err != nil {
			logrus.WithError(err).Error("render profile")
		}
	})
}
