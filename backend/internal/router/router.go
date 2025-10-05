package router

import (
	"github.com/gin-gonic/gin"

	"my-app/internal/datastore"
	"my-app/internal/handlers"
	"my-app/pkg/middleware"
)

func SetupRouter(store *datastore.Store) *gin.Engine {
	r := gin.Default()

	// Middleware
	r.Use(middleware.RequestID()) // Add request ID for observability
	r.Use(middleware.CORS())
	r.Use(gin.Logger())
	r.Use(gin.Recovery())

	// Health check
	r.GET("/health", handlers.HealthCheck)

	// Crew handlers
	crewHandler := handlers.NewCrewHandler(store)

	// API routes
	api := r.Group("/api")
	{
		crew := api.Group("/crew")
		{
			crew.GET("", crewHandler.GetCrew)
			crew.GET("/:id", crewHandler.GetCrewMember)
			crew.POST("", crewHandler.CreateCrewMember)
			crew.PUT("/:id", crewHandler.UpdateCrewMember)
			crew.DELETE("/:id", crewHandler.DeleteCrewMember)
		}
	}

	return r
}
