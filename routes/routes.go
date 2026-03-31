package routes

import (
	"go-resume/handlers"
	"go-resume/middleware"

	"github.com/gin-gonic/gin"
)

func SetupRouter() *gin.Engine {
	r := gin.Default()

	// Serve static files
	r.Static("/static", "./public")

	// Public Routes
	r.GET("/", func(c *gin.Context) {
		c.File("./public/index.html")
	})

	r.GET("/api/resume", handlers.GetResume)
	r.POST("/api/login", handlers.Login)

	// Admin Routes
	admin := r.Group("/admin")
	{
		// Admin dashboard page
		admin.GET("/", handlers.AdminDashboard)

		// Protected API routes
		api := admin.Group("/api")
		api.Use(middleware.AuthMiddleware())
		{
			api.POST("/resume", handlers.UpdateResume)
		}
	}

	return r
}
