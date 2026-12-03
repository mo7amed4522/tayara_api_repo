package plugin

import (
	"github.com/gin-gonic/gin"
)

const (
	OnlyFuncName = "Plugin"
)

// Plugin Plug-in mode interface
type Plugin interface {
	Register(group *gin.RouterGroup)
	RouterPath() string
}
