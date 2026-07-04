package config

import (
	"imo-server-storage/src/controller"
	"imo-server-storage/src/repo"
	"imo-server-storage/src/routes"
	"imo-server-storage/src/service"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func Config(db *gorm.DB) *gin.Engine {
	eng := gin.Default()

	eng.MaxMultipartMemory = 8 << 20

	userRepo := repo.NewUserRepository(db)
	userService := service.NewUserService(&userRepo)
	userController := controller.NewUserController(&userService)

	fileRepo := repo.NewFileRepository(db)
	fileService := service.NewFileService(&fileRepo)
	fileController := controller.NewFileController(&fileService)

	shareRepo := repo.NewShareRepository(db)
	shareService := service.NewShareService(&shareRepo)
	shareController := controller.NewShareController(&shareService)

	routes.Hello(eng)
	routes.User(eng, userController)
	routes.File(eng, fileController)
	routes.Share(eng, shareController)

	return eng
}
