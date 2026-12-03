package plugin

import (
	"github.com/gin-gonic/gin"
)

// Plugin Plug-in mode interface v2
type Plugin interface {
	Register(group *gin.Engine)
}
