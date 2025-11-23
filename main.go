package main

import (
	"os"
	"todo-api/controller"
	"todo-api/db"
	"todo-api/middleware"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"

	"log"
)

func main() {
	err := godotenv.Load(".env")
	if err != nil {
		log.Fatalf("Error loading .env: %v", err)
	}

	if os.Getenv("ENV") == "PRODUCTION" {
		gin.SetMode(gin.ReleaseMode)
	}

	// Init DB Connection
	if err := db.InitDB(); err != nil {
		log.Fatalf("Error connecting to database: %v", err)
	}

	router := gin.Default()

	// Middleware
	router.Use(middleware.CorsMiddleware())
	router.Use(middleware.RequestMiddleware())

	v1 := router.Group("/api/v1")

	au := v1.Group("/auth")
	{
		ac := new(controller.AuthController)
		au.POST("/login", ac.LoginController)
		au.POST("/register", ac.RegisterController)
		au.GET("/logout", ac.LogoutController)
	}

	td := v1.Group("/todos")
	{
		tc := new(controller.TodoController)
		td.Use(middleware.TokenMiddleware()) // Protected route
		td.GET("/", tc.GetAllTodosOfUserController)
		td.GET("/:id", tc.GetTodoByIDController)
		td.POST("/", tc.AddTodoController)
		td.PUT("/:id", tc.UpdateTodoController)
		td.DELETE("/:id", tc.DeleteTodoController)
		td.GET("/:id/switch", tc.ToggleCompletedController)
	}

	router.Run(":" + os.Getenv("PORT"))
}
