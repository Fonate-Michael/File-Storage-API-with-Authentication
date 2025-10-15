package routes

import (
	"app/controllers"
	"app/handlers"
	"app/middlewares"

	"github.com/gin-gonic/gin"
)

func RegisteredRoutes(r *gin.Engine) {
	r.POST("/register", controllers.Register)
	r.POST("/login", controllers.Login)

	protectedRoutes := r.Group("/")
	protectedRoutes.Use(middlewares.AuthMiddleWare())

	{
		protectedRoutes.POST("/upload", handlers.UploadFile)
		protectedRoutes.GET("/files", handlers.ListFiles)
		protectedRoutes.GET("/files/:id", handlers.DownloadFile)
		protectedRoutes.DELETE("/files/:id", handlers.DeleteFile)
	}

}
