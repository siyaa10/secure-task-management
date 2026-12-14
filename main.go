package main

import (
	"context"
	"log"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"

	"secure-task-management/internal/database"
	"secure-task-management/internal/handler"

	"secure-task-management/internal/repository"
	"secure-task-management/internal/service"
	"secure-task-management/routes"
)

func main() {
	client, err := database.Connect()
	if err != nil {
		log.Fatal("Database connection failed:", err)
	}
	defer client.Close()

	ctx, cancel := context.WithTimeout(
		context.Background(), 30*time.Second,
	)
	defer cancel()

	if err := database.Migrate(ctx, client); err != nil {
		log.Fatal("Database migration failed:", err)
	}

	authService := service.NewAuthService(client)
	authHandler := handler.NewAuthHandler(authService)

	taskRepo := repository.NewTaskRepository(client)
	taskService := service.NewTaskService(taskRepo)
	taskHandler := handler.NewTaskHandler(taskService)

	router := gin.Default()
	router.SetTrustedProxies(nil)
	router.Use(cors.New(cors.Config{
		AllowOrigins: []string{"http://localhost:4200"},
		AllowMethods: []string{
			"GET", "POST", "PUT", "DELETE", "OPTIONS",
		},
		AllowHeaders: []string{
			"Origin", "Content-Type", "Authorization",
		},
		AllowCredentials: false,
		MaxAge:           12 * time.Hour,
	}))

	routes.SetupAuthRoutes(router, authHandler)
	routes.SetupTaskRoutes(router, taskHandler)
	routes.SetupAdminRoutes(router, taskHandler)

	log.Println("Database connected and migration successful!")
	log.Println("Server running on port 8080")

	if err := router.Run(":8080"); err != nil {
		log.Fatal("Server failed:", err)
	}
}
