package routes

import (
	"github.com/gin-gonic/gin"

	"secure-task-management/internal/handler"
	"secure-task-management/internal/middleware"
)

func SetupAdminRoutes(
	router *gin.Engine,
	taskHandler *handler.TaskHandler,
) {
	adminRoutes := router.Group("/api/admin")

	adminRoutes.Use(middleware.AuthMiddleware())
	adminRoutes.Use(middleware.RequireAdmin())

	adminRoutes.GET("/tasks", taskHandler.GetAll)
}
