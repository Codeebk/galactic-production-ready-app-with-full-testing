package handlers_test

import (
	"bytes"
	"encoding/json"
	"my-app/internal/datastore"
	"my-app/internal/testfactory"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestUserHTTPErrors(t *testing.T) {
	t.Run("POST /api/crew with invalid JSON returns 400", func(t *testing.T) {
		// Create a fresh store and router for this test
		store := datastore.NewStore()
		router := testfactory.NewTestRouter(store)

		// Create an invalid JSON payload (missing closing brace)
		invalidJSON := bytes.NewBufferString(`{
			"name": "Invalid JSON",
			"comm_id": "invalid.json@starfleet.space",
			"rank": "Commander",
			"ship": "USS Invalid",
			"sector": "Invalid-1"
		`) // Missing closing brace

		// Create a request with invalid JSON
		req, err := http.NewRequest(http.MethodPost, "/api/crew", invalidJSON)
		require.NoError(t, err)
		req.Header.Set("Content-Type", "application/json")

		// Create a response recorder
		w := httptest.NewRecorder()

		// Serve the request
		router.ServeHTTP(w, req)

		// Verify status code
		require.Equal(t, http.StatusBadRequest, w.Code)

		// Parse response
		var response map[string]interface{}
		err = json.Unmarshal(w.Body.Bytes(), &response)
		require.NoError(t, err)

		// Verify error field exists
		_, exists := response["error"]
		require.True(t, exists, "Response should contain error field")
	})

	t.Run("POST /api/crew with missing required fields returns 400", func(t *testing.T) {
		// Create a fresh store and router for this test
		store := datastore.NewStore()
		router := testfactory.NewTestRouter(store)

		// Create a payload missing required fields
		missingFields := map[string]interface{}{
			"name": "Missing Fields",
			// Missing comm_id, rank, ship, sector
		}
		reqJSON := testfactory.MustJSON(missingFields)

		// Create a request with missing fields
		req, err := http.NewRequest(http.MethodPost, "/api/crew", reqJSON)
		require.NoError(t, err)
		req.Header.Set("Content-Type", "application/json")

		// Create a response recorder
		w := httptest.NewRecorder()

		// Serve the request
		router.ServeHTTP(w, req)

		// Verify status code
		require.Equal(t, http.StatusBadRequest, w.Code)

		// Parse response
		var response map[string]interface{}
		err = json.Unmarshal(w.Body.Bytes(), &response)
		require.NoError(t, err)

		// Verify error field exists
		_, exists := response["error"]
		require.True(t, exists, "Response should contain error field")
	})

	t.Run("POST /api/crew with duplicate comm_id returns 409", func(t *testing.T) {
		// Create a fresh store and router for this test
		store := datastore.NewStore()
		router := testfactory.NewTestRouter(store)

		// Create crew data with a unique comm_id
		crewData := map[string]interface{}{
			"name":    "Original Crew",
			"comm_id": "duplicate@starfleet.space", // Will be duplicated
			"rank":    "Commander",
			"ship":    "USS Original",
			"sector":  "Original-1",
		}
		reqJSON := testfactory.MustJSON(crewData)

		// Create the first crew member
		req, err := http.NewRequest(http.MethodPost, "/api/crew", reqJSON)
		require.NoError(t, err)
		req.Header.Set("Content-Type", "application/json")
		
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		require.Equal(t, http.StatusCreated, w.Code)

		// Attempt to create another crew member with the same comm_id
		duplicateData := map[string]interface{}{
			"name":    "Duplicate Crew",
			"comm_id": "duplicate@starfleet.space", // Same as the first one
			"rank":    "Lieutenant",
			"ship":    "USS Duplicate",
			"sector":  "Duplicate-1",
		}
		duplicateJSON := testfactory.MustJSON(duplicateData)

		// Create request with duplicate comm_id
		dupReq, err := http.NewRequest(http.MethodPost, "/api/crew", duplicateJSON)
		require.NoError(t, err)
		dupReq.Header.Set("Content-Type", "application/json")

		// Create a new response recorder
		dupW := httptest.NewRecorder()

		// Serve the request
		router.ServeHTTP(dupW, dupReq)

		// Verify status code
		require.Equal(t, http.StatusConflict, dupW.Code)

		// Parse response
		var response map[string]interface{}
		err = json.Unmarshal(dupW.Body.Bytes(), &response)
		require.NoError(t, err)

		// Verify error field exists
		_, exists := response["error"]
		require.True(t, exists, "Response should contain error field")
	})

	t.Run("GET /api/crew/:id with unknown ID returns 404", func(t *testing.T) {
		// Create a fresh store and router for this test
		store := datastore.NewStore()
		router := testfactory.NewTestRouter(store)

		// Create a request for a non-existent crew member
		req, err := http.NewRequest(http.MethodGet, "/api/crew/non-existent-id", nil)
		require.NoError(t, err)

		// Create a response recorder
		w := httptest.NewRecorder()

		// Serve the request
		router.ServeHTTP(w, req)

		// Verify status code
		require.Equal(t, http.StatusNotFound, w.Code)

		// Parse response
		var response map[string]interface{}
		err = json.Unmarshal(w.Body.Bytes(), &response)
		require.NoError(t, err)

		// Verify error field exists
		_, exists := response["error"]
		require.True(t, exists, "Response should contain error field")
	})

	t.Run("PUT /api/crew/:id with unknown ID returns 404", func(t *testing.T) {
		// Create a fresh store and router for this test
		store := datastore.NewStore()
		router := testfactory.NewTestRouter(store)

		// Create valid update data
		updateData := map[string]interface{}{
			"name":    "Updated Crew",
			"comm_id": "updated.crew@starfleet.space",
			"rank":    "Lieutenant",
			"ship":    "USS Updated",
			"sector":  "Updated-1",
		}
		updateJSON := testfactory.MustJSON(updateData)

		// Create a request for a non-existent crew member
		req, err := http.NewRequest(http.MethodPut, "/api/crew/non-existent-id", updateJSON)
		require.NoError(t, err)
		req.Header.Set("Content-Type", "application/json")

		// Create a response recorder
		w := httptest.NewRecorder()

		// Serve the request
		router.ServeHTTP(w, req)

		// Verify status code
		require.Equal(t, http.StatusNotFound, w.Code)

		// Parse response
		var response map[string]interface{}
		err = json.Unmarshal(w.Body.Bytes(), &response)
		require.NoError(t, err)

		// Verify error field exists
		_, exists := response["error"]
		require.True(t, exists, "Response should contain error field")
	})

	t.Run("DELETE /api/crew/:id with unknown ID returns 404", func(t *testing.T) {
		// Create a fresh store and router for this test
		store := datastore.NewStore()
		router := testfactory.NewTestRouter(store)

		// Create a request for a non-existent crew member
		req, err := http.NewRequest(http.MethodDelete, "/api/crew/non-existent-id", nil)
		require.NoError(t, err)

		// Create a response recorder
		w := httptest.NewRecorder()

		// Serve the request
		router.ServeHTTP(w, req)

		// Verify status code
		require.Equal(t, http.StatusNotFound, w.Code)

		// Parse response
		var response map[string]interface{}
		err = json.Unmarshal(w.Body.Bytes(), &response)
		require.NoError(t, err)

		// Verify error field exists
		_, exists := response["error"]
		require.True(t, exists, "Response should contain error field")
	})
}