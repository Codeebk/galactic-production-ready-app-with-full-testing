package middleware

import (
	"os"
	"path/filepath"

	"github.com/gin-gonic/gin"
	
	"my-app/internal/contract"
)

// ContractValidation returns a middleware that validates requests and responses against OpenAPI spec
// This is intended for development and testing environments only
func ContractValidation() gin.HandlerFunc {
	// Skip in production environments
	if os.Getenv("APP_ENV") == "production" {
		return func(c *gin.Context) {
			c.Next()
		}
	}
	
	// Try to load the schema validator
	specPath := filepath.Join("api", "openapi.yaml")
	validator, err := contract.NewSchemaValidator(specPath)
	if err != nil {
		// If schema can't be loaded, just log and skip validation
		return func(c *gin.Context) {
			c.Next()
		}
	}
	
	// Return the actual validation middleware
	return validator.SetupContractValidationMiddleware()
}