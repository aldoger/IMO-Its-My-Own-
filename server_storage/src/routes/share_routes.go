package routes

import (
	"imo-server-storage/src/controller"

	"github.com/gin-gonic/gin"
)

func Share(engine *gin.Engine, shareController controller.ShareController) {
	routes := engine.Group("/api/share")
	{
		routes.POST("", shareController.CreateShare)
	}
}
