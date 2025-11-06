package router

import (
	"github.com/V-gillet/backend/internal/controller"
	"github.com/V-gillet/backend/internal/middleware"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func SetupRouter(db *gorm.DB) *gin.Engine {
	router := gin.Default()
	c := controller.NewBaseController(db)

	router.Use(middleware.ApiKeyMiddleware())
	router.Use(middleware.CORSMiddleware())
	router.Use(middleware.WithHeaders())

	router.GET("/health", c.HealthCheck)

	v1 := router.Group("/api/v1")
	{
		v1.GET("/hello", c.HelloWorld)
		v1.POST("/signup", c.Signup)
		v1.POST("/login", c.Login)
		// other routes here
	}

	return router
}
