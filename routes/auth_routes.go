package routes

import (
	"github.com/gin-gonic/gin"

	"secure-task-management/internal/handler"
)

func SetupAuthRoutes(router *gin.Engine, authHandler *handler.AuthHandler) {
	authRoutes := router.Group("/api/auth")

	authRoutes.POST("/register", authHandler.Register)
	authRoutes.POST("/login", authHandler.Login)
}
