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

func TestUserHTTPHappy(t *testing.T) {
	t.Run("POST /api/crew valid creates crew member", func(t *testing.T) {
		// Create a fresh store and router for this test
		store := datastore.NewStore()
		router := testfactory.NewTestRouter(store)

		// Create a valid crew member request
		reqBody := map[string]interface{}{
			"name":    "Test Crew",
			"comm_id": "test.crew@starfleet.space",
			"rank":    "Commander",
			"ship":    "USS Test",
			"sector":  "Test-1",
		}
		reqJSON := testfactory.MustJSON(reqBody)

		// Create a request to post the crew member
		req, err := http.NewRequest(http.MethodPost, "/api/crew", reqJSON)
		require.NoError(t, err)
		req.Header.Set("Content-Type", "application/json")

		// Create a response recorder
		w := httptest.NewRecorder()

		// Serve the request
		router.ServeHTTP(w, req)

		// Verify status code
		require.Equal(t, http.StatusCreated, w.Code)

		// Parse response
		var response map[string]interface{}
		err = json.Unmarshal(w.Body.Bytes(), &response)
		require.NoError(t, err)

		// Verify data exists
		data, exists := response["data"]
		require.True(t, exists, "Response should contain data field")

		// Convert data to map for assertions
		dataMap, ok := data.(map[string]interface{})
		require.True(t, ok, "Data should be a JSON object")

		// Verify fields
		require.Equal(t, reqBody["name"], dataMap["name"])
		require.Equal(t, reqBody["comm_id"], dataMap["comm_id"])
		require.Equal(t, reqBody["rank"], dataMap["rank"])
		require.Equal(t, reqBody["ship"], dataMap["ship"])
		require.Equal(t, reqBody["sector"], dataMap["sector"])

		// Verify ID is present
		require.NotEmpty(t, dataMap["id"], "ID should not be empty")

		// Verify timestamps are present (don't check exact values)
		require.NotNil(t, dataMap["enlisted"], "Enlisted timestamp should be present")
		require.NotNil(t, dataMap["updated"], "Updated timestamp should be present")
	})

	t.Run("GET /api/crew returns list of crew members", func(t *testing.T) {
		// Create a fresh store and router for this test
		store := datastore.NewStore()
		router := testfactory.NewTestRouter(store)

		// Create a test crew member
		_, err := store.CreateCrew("Test Crew", "test.crew@starfleet.space", "Commander", "USS Test", "Test-1")
		require.NoError(t, err)

		// Create a request to get the crew list
		req, err := http.NewRequest(http.MethodGet, "/api/crew", nil)
		require.NoError(t, err)

		// Create a response recorder
		w := httptest.NewRecorder()

		// Serve the request
		router.ServeHTTP(w, req)

		// Verify status code
		require.Equal(t, http.StatusOK, w.Code)

		// Parse response
		var response map[string]interface{}
		err = json.Unmarshal(w.Body.Bytes(), &response)
		require.NoError(t, err)

		// Verify data exists
		data, exists := response["data"]
		require.True(t, exists, "Response should contain data field")

		// Verify data is an array
		dataArray, ok := data.([]interface{})
		require.True(t, ok, "Data should be a JSON array")

		// Verify there is at least one crew member
		require.GreaterOrEqual(t, len(dataArray), 1, "Should have at least one crew member")

		// Verify the count matches
		count, exists := response["count"]
		require.True(t, exists, "Response should contain count field")
		require.Equal(t, float64(len(dataArray)), count, "Count should match array length")
	})

	t.Run("PUT /api/crew/:id updates a crew member", func(t *testing.T) {
		// Create a fresh store and router for this test
		store := datastore.NewStore()
		router := testfactory.NewTestRouter(store)

		// Create a test crew member
		crewMember, err := store.CreateCrew("Original Crew", "original.crew@starfleet.space", "Ensign", "USS Original", "Original-1")
		require.NoError(t, err)

		// Create an update request
		updateBody := map[string]interface{}{
			"name":    "Updated Crew",
			"comm_id": "updated.crew@starfleet.space",
			"rank":    "Lieutenant",
			"ship":    "USS Updated",
			"sector":  "Updated-1",
		}
		updateJSON := testfactory.MustJSON(updateBody)

		// Create a request to update the crew member
		url := "/api/crew/" + crewMember.ID
		req, err := http.NewRequest(http.MethodPut, url, updateJSON)
		require.NoError(t, err)
		req.Header.Set("Content-Type", "application/json")

		// Create a response recorder
		w := httptest.NewRecorder()

		// Serve the request
		router.ServeHTTP(w, req)

		// Verify status code
		require.Equal(t, http.StatusOK, w.Code)

		// Parse response
		var response map[string]interface{}
		err = json.Unmarshal(w.Body.Bytes(), &response)
		require.NoError(t, err)

		// Verify data exists
		data, exists := response["data"]
		require.True(t, exists, "Response should contain data field")

		// Convert data to map for assertions
		dataMap, ok := data.(map[string]interface{})
		require.True(t, ok, "Data should be a JSON object")

		// Verify updated fields
		require.Equal(t, updateBody["name"], dataMap["name"])
		require.Equal(t, updateBody["comm_id"], dataMap["comm_id"])
		require.Equal(t, updateBody["rank"], dataMap["rank"])
		require.Equal(t, updateBody["ship"], dataMap["ship"])
		require.Equal(t, updateBody["sector"], dataMap["sector"])

		// Verify ID remains the same
		require.Equal(t, crewMember.ID, dataMap["id"])

		// Verify timestamps are present
		require.NotNil(t, dataMap["enlisted"], "Enlisted timestamp should be present")
		require.NotNil(t, dataMap["updated"], "Updated timestamp should be present")

		// Get the crew member directly to verify update was persisted
		updatedCrew, err := store.GetCrewByID(crewMember.ID)
		require.NoError(t, err)

		// Verify fields were updated correctly
		require.Equal(t, updateBody["name"], updatedCrew.Name)
		require.Equal(t, updateBody["comm_id"], updatedCrew.CommID)
		require.Equal(t, updateBody["rank"], updatedCrew.Rank)
		require.Equal(t, updateBody["ship"], updatedCrew.Ship)
		require.Equal(t, updateBody["sector"], updatedCrew.Sector)

		// Verify enlisted time didn't change but updated time did
		require.Equal(t, crewMember.Enlisted, updatedCrew.Enlisted)
		// Just check that the updated time exists (don't compare actual values as they'll be different)
		require.NotZero(t, updatedCrew.Updated)
	})

	t.Run("DELETE /api/crew/:id deletes a crew member", func(t *testing.T) {
		// Create a fresh store and router for this test
		store := datastore.NewStore()
		router := testfactory.NewTestRouter(store)

		// Create a test crew member
		crew, err := store.CreateCrew("Delete Test", "delete.test@starfleet.space", "Ensign", "USS Delete", "Delete-1")
		require.NoError(t, err)

		// Create a request to delete the crew member
		url := "/api/crew/" + crew.ID
		req, err := http.NewRequest(http.MethodDelete, url, nil)
		require.NoError(t, err)

		// Create a response recorder
		w := httptest.NewRecorder()

		// Serve the request
		router.ServeHTTP(w, req)

		// Verify status code
		require.Equal(t, http.StatusOK, w.Code)

		// Try to get the deleted crew member
		_, err = store.GetCrewByID(crew.ID)
		require.Error(t, err)
		require.Equal(t, datastore.ErrCrewNotFound, err, "Crew member should be deleted")
	})
}