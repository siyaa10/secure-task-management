package routes

import (
	"github.com/gin-gonic/gin"

	"secure-task-management/internal/handler"
	"secure-task-management/internal/middleware"
)

func SetupTaskRoutes(router *gin.Engine, taskHandler *handler.TaskHandler) {
	taskRoutes := router.Group("/api/tasks")

	taskRoutes.Use(middleware.AuthMiddleware())

	taskRoutes.POST("", taskHandler.Create)
	taskRoutes.GET("", taskHandler.GetAll)
	taskRoutes.GET("/:id", taskHandler.GetByID)
	taskRoutes.PUT("/:id", taskHandler.Update)
	taskRoutes.DELETE("/:id", taskHandler.Delete)
}
