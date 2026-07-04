package routes

import (
	"imo-server-storage/src/controller"

	"github.com/gin-gonic/gin"
)

func File(engine *gin.Engine, fileController controller.FileController) {
	routes := engine.Group("/api/file")
	{
		routes.POST("/upload", fileController.UploadFile)
	}
}
