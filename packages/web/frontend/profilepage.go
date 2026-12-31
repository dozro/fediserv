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

	"git.gay/gofedi/fediserv/packages/config"
	ProfilesDb "git.gay/gofedi/fediserv/packages/db/profiles"
	"git.gay/gofedi/fediserv/packages/logger"
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

func profilepage(e *gin.Engine, scfg *config.ServerConfig, db *gorm.DB) {
	profileTpl, err := template.ParseFS(
		templatesFS,
		"templates/base.tmpl",
		"templates/profile.tmpl",
	)
	if err != nil {
		logger.ErrorLog(logger.FrontendLog{
			Servername:  scfg.ServerName,
			CurrentOp:   "parse profile template",
			ClientIP:    "N/A",
			CurrentSite: "profile",
		}, "Failed to parse profile template: %v", err)
	}
	e.GET("/@:username", func(c *gin.Context) {
		username := c.Param("username")

		profileData, err := ProfilesDb.GetProfileByUsername(db, username)
		if err != nil {
			logger.ErrorLog(logger.FrontendLog{
				Servername:  scfg.ServerName,
				CurrentOp:   "get profile data",
				ClientIP:    c.ClientIP(),
				CurrentSite: c.FullPath(),
			}, "Failed to get profile data: %v", err)
			c.AbortWithStatus(http.StatusNotFound)
			return
		}

		var avatarUrl string
		if profileData.Avatar != nil {
			avatarUrl = profileData.Avatar.File.FSMediaFile.GetStaticUrl()
		} else {
			avatarUrl = ""
		}

		err = profileTpl.ExecuteTemplate(c.Writer, "base.tmpl", gin.H{
			"Title":       fmt.Sprintf("Profile: %s", username),
			"DisplayName": profileData.DisplayName,
			"AvatarURL":   fmt.Sprintf("%s", avatarUrl),
			"Bio":         profileData.Bio,
			"Pronouns":    profileData.Pronouns,
			"FediHandle":  fmt.Sprintf("@%s@%s", username, scfg.ServerName),
		})
		if err != nil {
			logger.ErrorLog(logger.FrontendLog{
				Servername:  scfg.ServerName,
				CurrentOp:   "render profile",
				ClientIP:    c.ClientIP(),
				CurrentSite: c.FullPath(),
			}, "Failed to render profile: %v", err)
			logrus.WithError(err).Error("render profile")
		}
		c.Status(http.StatusOK)
	})
}
