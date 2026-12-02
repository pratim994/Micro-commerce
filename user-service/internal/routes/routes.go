package routes

import (
	"harsh/internal/controller"

	"github.com/gin-gonic/gin"
)

func UserRoutes(router *gin.Engine, userController *controller.UserController) {
	userGroup := router.Group("/api/v1/users")

	userGroup.GET("/:id", userController.GetUser)
	userGroup.POST("/register", userController.CreateUser)
	userGroup.POST("/login", userController.Login)
}
