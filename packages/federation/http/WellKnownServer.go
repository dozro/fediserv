package http

import (
	"git.gay/gofedi/fediserv/packages/config"
	"github.com/gin-gonic/gin"
)

func WellKnownServer(ge *gin.Engine, cnf config.ServerConfig) {
	wks := ge.Group("/.well-known")
	wks.GET("/webfinger", WebfingerServer(cnf))
}
