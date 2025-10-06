package contracttest

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"

	"my-app/internal/contract"
	"my-app/internal/datastore"
	"my-app/internal/router"
)

func setupTestRouter() (*gin.Engine, *datastore.Store) {
	gin.SetMode(gin.TestMode)

	// Create a new data store
	store := datastore.NewStore()

	// Use the REAL router from the application
	return router.SetupRouter(store), store
}

// TestHealthEndpointContract tests that the health endpoint adheres to the OpenAPI contract
func TestHealthEndpointContract(t *testing.T) {
	r, _ := setupTestRouter()

	// Create a test request with the host and scheme for proper URL parsing by the validator
	req, err := http.NewRequest(http.MethodGet, "http://localhost:8080/health", nil)
	require.NoError(t, err)

	// Create a response recorder
	w := httptest.NewRecorder()
	w.Header().Set("Content-Type", "application/json")

	// Perform the request
	r.ServeHTTP(w, req)

	// Check the status code
	require.Equal(t, http.StatusOK, w.Code)

	// Load the schema validator
	specPath := filepath.Join("..", "..", "..", "api", "openapi.yaml")
	validator, err := contract.NewSchemaValidator(specPath)
	require.NoError(t, err)

	// Validate the response against the OpenAPI schema
	err = validator.ValidateGinResponse(w, req)
	require.NoError(t, err, "Response does not match OpenAPI schema")

	// Verify the response structure
	var response map[string]interface{}
	err = json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)

	// Check required fields
	require.Contains(t, response, "status")
	require.Contains(t, response, "message")
	require.Contains(t, response, "systems")
}

// TestCrewEndpointsContract tests that the crew endpoints adhere to the OpenAPI contract
func TestCrewEndpointsContract(t *testing.T) {
	r, store := setupTestRouter()
	_ = store // Using store to avoid unused variable warning

	// Load the schema validator
	specPath := filepath.Join("..", "..", "..", "api", "openapi.yaml")
	validator, err := contract.NewSchemaValidator(specPath)
	require.NoError(t, err)

	t.Run("GetAllCrew", func(t *testing.T) {
		// Create a test request with full URL including host and scheme
		req, err := http.NewRequest(http.MethodGet, "http://localhost:8080/api/crew", nil)
		require.NoError(t, err)

		// Create a response recorder
		w := httptest.NewRecorder()
		w.Header().Set("Content-Type", "application/json")

		// Perform the request
		r.ServeHTTP(w, req)

		// Check the status code
		require.Equal(t, http.StatusOK, w.Code)

		// Validate the response against the OpenAPI schema
		err = validator.ValidateGinResponse(w, req)
		require.NoError(t, err, "Response does not match OpenAPI schema")

		// Verify the response structure
		var response map[string]interface{}
		err = json.Unmarshal(w.Body.Bytes(), &response)
		require.NoError(t, err)

		require.Contains(t, response, "data")
		require.Contains(t, response, "count")
		require.Contains(t, response, "status")
	})

	t.Run("CreateCrew", func(t *testing.T) {
		// Create test data
		crewData := map[string]interface{}{
			"name":    "Test Crew Member",
			"comm_id": "test.member@starfleet.space",
			"rank":    "Lieutenant",
			"ship":    "USS Discovery",
			"sector":  "Alpha-7",
		}

		jsonData, err := json.Marshal(crewData)
		require.NoError(t, err)

		// Create a test request with full URL
		req, err := http.NewRequest(http.MethodPost, "http://localhost:8080/api/crew", bytes.NewBuffer(jsonData))
		req.Header.Set("Content-Type", "application/json")
		require.NoError(t, err)

		// Create a response recorder
		w := httptest.NewRecorder()
		w.Header().Set("Content-Type", "application/json")

		// Perform the request
		r.ServeHTTP(w, req)

		// Check the status code
		require.Equal(t, http.StatusCreated, w.Code)

		// Validate the response against the OpenAPI schema
		err = validator.ValidateGinResponse(w, req)
		require.NoError(t, err, "Response does not match OpenAPI schema")

		// Verify the response structure
		var response map[string]interface{}
		err = json.Unmarshal(w.Body.Bytes(), &response)
		require.NoError(t, err)

		require.Contains(t, response, "data")
		require.Contains(t, response, "message")
		require.Contains(t, response, "status")

		// Extract the crew ID from the first response for further tests
		data := response["data"].(map[string]interface{})
		crewID := data["id"].(string)

		// Test idempotency - creating a crew member with the SAME email should fail with 409
		// Create the exact same crew member again to trigger duplicate error
		w2 := httptest.NewRecorder()
		w2.Header().Set("Content-Type", "application/json")

		req2, err := http.NewRequest(http.MethodPost, "http://localhost:8080/api/crew", bytes.NewBuffer(jsonData))
		req2.Header.Set("Content-Type", "application/json")
		require.NoError(t, err)

		r.ServeHTTP(w2, req2)

		// Check conflict status code for duplicate
		require.Equal(t, http.StatusConflict, w2.Code)

		// Validate error response against schema
		err = validator.ValidateGinResponse(w2, req2)
		require.NoError(t, err, "Error response does not match OpenAPI schema")

		// Test Get by ID
		t.Run("GetCrewByID", func(t *testing.T) {
			req, err := http.NewRequest(http.MethodGet, fmt.Sprintf("http://localhost:8080/api/crew/%s", crewID), nil)
			require.NoError(t, err)

			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)

			require.Equal(t, http.StatusOK, w.Code)
			err = validator.ValidateGinResponse(w, req)
			require.NoError(t, err, "Response does not match OpenAPI schema")
		})

		// Test Get by non-existent ID
		t.Run("GetCrewByNonExistentID", func(t *testing.T) {
			req, err := http.NewRequest(http.MethodGet, "http://localhost:8080/api/crew/non-existent-id", nil)
			require.NoError(t, err)

			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)

			require.Equal(t, http.StatusNotFound, w.Code)
			err = validator.ValidateGinResponse(w, req)
			require.NoError(t, err, "Error response does not match OpenAPI schema")
		})

		// Test Update
		t.Run("UpdateCrew", func(t *testing.T) {
			updateData := map[string]interface{}{
				"name":    "Updated Test Crew",
				"comm_id": "test.member@starfleet.space",
				"rank":    "Commander",
				"ship":    "USS Discovery",
				"sector":  "Alpha-7",
			}

			jsonData, err := json.Marshal(updateData)
			require.NoError(t, err)

			req, err := http.NewRequest(http.MethodPut, fmt.Sprintf("http://localhost:8080/api/crew/%s", crewID), bytes.NewBuffer(jsonData))
			req.Header.Set("Content-Type", "application/json")
			require.NoError(t, err)

			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)

			require.Equal(t, http.StatusOK, w.Code)
			err = validator.ValidateGinResponse(w, req)
			require.NoError(t, err, "Response does not match OpenAPI schema")

			// Verify the update worked
			var response map[string]interface{}
			err = json.Unmarshal(w.Body.Bytes(), &response)
			require.NoError(t, err)

			data := response["data"].(map[string]interface{})
			require.Equal(t, "Updated Test Crew", data["name"])
			require.Equal(t, "Commander", data["rank"])
		})

		// Test Delete
		t.Run("DeleteCrew", func(t *testing.T) {
			req, err := http.NewRequest(http.MethodDelete, fmt.Sprintf("http://localhost:8080/api/crew/%s", crewID), nil)
			require.NoError(t, err)

			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)

			require.Equal(t, http.StatusOK, w.Code)
			err = validator.ValidateGinResponse(w, req)
			require.NoError(t, err, "Response does not match OpenAPI schema")

			// Test idempotency - deleting again should return 404
			req2, err := http.NewRequest(http.MethodDelete, fmt.Sprintf("http://localhost:8080/api/crew/%s", crewID), nil)
			require.NoError(t, err)

			w2 := httptest.NewRecorder()
			r.ServeHTTP(w2, req2)

			require.Equal(t, http.StatusNotFound, w2.Code)
			err = validator.ValidateGinResponse(w2, req2)
			require.NoError(t, err, "Error response does not match OpenAPI schema")
		})
	})

	// Test invalid input scenarios
	t.Run("InvalidInput", func(t *testing.T) {
		// Missing required fields
		t.Run("MissingRequiredFields", func(t *testing.T) {
			crewData := map[string]interface{}{
				"name": "Incomplete Crew",
				// Missing other required fields
			}

			jsonData, err := json.Marshal(crewData)
			require.NoError(t, err)

			req, err := http.NewRequest(http.MethodPost, "http://localhost:8080/api/crew", bytes.NewBuffer(jsonData))
			req.Header.Set("Content-Type", "application/json")
			require.NoError(t, err)

			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)

			require.Equal(t, http.StatusBadRequest, w.Code)
			err = validator.ValidateGinResponse(w, req)
			require.NoError(t, err, "Error response does not match OpenAPI schema")
		})

		// Malformed JSON
		t.Run("MalformedJSON", func(t *testing.T) {
			malformedJSON := []byte(`{"name": "Bad JSON", "comm_id": missing_quotes}`)

			req, err := http.NewRequest(http.MethodPost, "http://localhost:8080/api/crew", bytes.NewBuffer(malformedJSON))
			req.Header.Set("Content-Type", "application/json")
			require.NoError(t, err)

			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)

			require.Equal(t, http.StatusBadRequest, w.Code)
			// We don't validate the schema here because the request itself is invalid JSON
		})
	})
}

// TestMiddlewareIntegration tests integrating the validation middleware into the main app
func TestMiddlewareIntegration(t *testing.T) {
	gin.SetMode(gin.TestMode)

	// Skip this test because it's just demonstrating the middleware
	// In a real scenario, we would set up proper routes that match the OpenAPI spec
	t.Skip("Skipping middleware integration test - this is just for demonstration")

	// Load the schema validator
	specPath := filepath.Join("..", "..", "..", "api", "openapi.yaml")
	validator, err := contract.NewSchemaValidator(specPath)
	require.NoError(t, err)

	// Create a test router with middleware
	testRouter := gin.New()
	testRouter.Use(validator.SetupContractValidationMiddleware())

	// Add a test route that violates the contract
	testRouter.GET("/test", func(c *gin.Context) {
		// This is an invalid response that doesn't match any OpenAPI schema
		c.JSON(http.StatusOK, gin.H{
			"invalid_field": "This doesn't match any schema",
		})
	})

	// Turn on contract validation for this test
	t.Setenv("CONTRACT_VALIDATION", "1")

	// This test is mainly to show how the middleware would work
	// In a real app, this would validate live responses in debug/test mode
	req, _ := http.NewRequest(http.MethodGet, "http://localhost:8080/test", nil)
	w := httptest.NewRecorder()
	w.Header().Set("Content-Type", "application/json")
	testRouter.ServeHTTP(w, req)

	// The middleware will log errors but not fail the request
	// In real usage, we'd use this to catch contract violations during dev/test
	require.Equal(t, http.StatusOK, w.Code)
}
