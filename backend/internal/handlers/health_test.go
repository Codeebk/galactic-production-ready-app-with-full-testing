package handlers_test

import (
	"encoding/json"
	"my-app/internal/datastore"
	"my-app/internal/testfactory"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestHealthCheck(t *testing.T) {
	// Create a new store and test router
	store := datastore.NewStore()
	router := testfactory.NewTestRouter(store)

	// Create a test request
	req, err := http.NewRequest("GET", "/health", nil)
	require.NoError(t, err)

	// Create a test response recorder
	w := httptest.NewRecorder()

	// Serve the request
	router.ServeHTTP(w, req)

	// Assert status code
	require.Equal(t, http.StatusOK, w.Code)

	// Assert response body
	var response map[string]interface{}
	err = json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)

	// Check that status is "operational"
	status, exists := response["status"]
	require.True(t, exists)
	require.Equal(t, "operational", status)

	// Check that other fields exist
	_, exists = response["message"]
	require.True(t, exists)

	_, exists = response["systems"]
	require.True(t, exists)
}
