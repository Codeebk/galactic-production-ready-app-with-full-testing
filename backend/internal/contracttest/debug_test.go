package contracttest

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"my-app/internal/contract"
)

// TestSimpleHealth is a simplified test for debugging validation issues
func TestSimpleHealth(t *testing.T) {
	gin.SetMode(gin.TestMode)

	// Create a simple router with just the health endpoint
	r := gin.New()
	r.GET("/health", func(c *gin.Context) {
		c.Header("Content-Type", "application/json")
		c.JSON(http.StatusOK, gin.H{
			"status":  "ok",
			"message": "Server is running",
			"systems": gin.H{
				"database": "online",
				"engines":  "nominal",
				"shields":  "active",
			},
		})
	})

	// Create a request with full URL 
	req := httptest.NewRequest(http.MethodGet, "http://localhost:8080/health", nil)
	
	// Create a response recorder
	w := httptest.NewRecorder()
	
	// Perform the request
	r.ServeHTTP(w, req)
	
	// Check the status code
	assert.Equal(t, http.StatusOK, w.Code)
	
	// Print debug info
	t.Logf("Response Headers: %v", w.Header())
	t.Logf("Response Body: %s", w.Body.String())
	
	// Verify JSON structure before validation
	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)
	assert.Contains(t, response, "status")
	assert.Contains(t, response, "message")
	assert.Contains(t, response, "systems")

	// Load the schema validator
	specPath := filepath.Join("..", "..", "..", "api", "openapi.yaml")
	validator, err := contract.NewSchemaValidator(specPath)
	require.NoError(t, err)

	// Try direct validation without using ValidateGinResponse
	route, pathParams, err := validator.Router().FindRoute(req)
	require.NoError(t, err, "Failed to find route")
	
	// Create content to match application/json
	header := http.Header{}
	header.Set("Content-Type", "application/json")
	
	// Create the response validation input
	status := w.Code
	body := w.Body.Bytes()
	
	t.Logf("Testing validation with: Status=%d, Headers=%v, BodyLength=%d", 
		status, header, len(body))
	
	err = validator.ValidateResponseDirect(req, route, pathParams, status, header, body)
	require.NoError(t, err, "Response does not match OpenAPI schema")
}