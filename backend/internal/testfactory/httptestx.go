package testfactory

import (
	"my-app/internal/datastore"
	"my-app/internal/router"

	"github.com/gin-gonic/gin"
)

// NewTestRouter creates a new Gin router configured for testing.
// It sets gin.TestMode and uses the router setup from the app.
func NewTestRouter(store *datastore.Store) *gin.Engine {
	gin.SetMode(gin.TestMode)
	
	// We use the existing router setup from the application
	return router.SetupRouter(store)
}

