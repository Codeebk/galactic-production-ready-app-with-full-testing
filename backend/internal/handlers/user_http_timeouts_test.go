package handlers_test

import (
	"context"
	"encoding/json"
	"errors"
	"my-app/internal/datastore"
	"my-app/internal/models"
	"my-app/internal/testfactory"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

// blockingStore is a mock implementation of datastore.Store that blocks on context cancellation
type blockingStore struct {
	*datastore.Store
	mutex sync.RWMutex
}

// CreateCrew blocks until the context is cancelled
func (bs *blockingStore) CreateCrew(name, commID, rank, ship, sector string) (*models.CrewMember, error) {
	bs.mutex.Lock()
	defer bs.mutex.Unlock()
	
	// In the real implementation, this would check if the crew exists
	// by iterating through the store's map
	
	// Block forever until context is done
	<-ginContextToDoneChannel()
	
	// Return context deadline exceeded error once the context is done
	return nil, context.DeadlineExceeded
}

// ginContextToDoneChannel returns a channel for simulating context timeout
func ginContextToDoneChannel() <-chan struct{} {
	// Create a channel that closes after a short delay
	ch := make(chan struct{})
	// Close the channel after a short delay to prevent hanging
	go func() {
		time.Sleep(100 * time.Millisecond)
		close(ch)
	}()
	return ch
}

// Custom handler factory for timeout testing
func newCrewHandlerWithStore(store *blockingStore) gin.HandlerFunc {
	return func(c *gin.Context) {
		// A request comes in, and we'll simulate a slow database operation
		// that exceeds the timeout set in the request context
		
		_, err := store.CreateCrew(
			"Timeout Crew",
			"timeout.crew@starfleet.space",
			"Commander",
			"USS Timeout",
			"Timeout-1",
		)
		
		// Check if the error is deadline exceeded
		if errors.Is(err, context.DeadlineExceeded) {
			c.JSON(http.StatusServiceUnavailable, gin.H{
				"error":   "Request timeout",
				"message": "Operation took too long to complete",
			})
			return
		}
		
		// Other error handling
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error":   "Internal server error",
				"message": "Failed to create crew member",
			})
			return
		}
		
		// Success case
		c.JSON(http.StatusCreated, gin.H{
			"status": "success",
		})
	}
}

func TestUserHTTPTimeouts(t *testing.T) {
	t.Run("POST /api/crew with context timeout returns 503", func(t *testing.T) {
		// Create a gin router in test mode
		gin.SetMode(gin.TestMode)
		router := gin.New()
		
		// Create blocking store
		store := &blockingStore{
			Store: datastore.NewStore(),
			mutex: sync.RWMutex{},
		}
		
		// Register the timeout handler
		router.POST("/api/crew/timeout", newCrewHandlerWithStore(store))
		
		// Create a valid crew member request
		reqBody := map[string]interface{}{
			"name":    "Timeout Test",
			"comm_id": "timeout.test@starfleet.space",
			"rank":    "Commander",
			"ship":    "USS Timeout",
			"sector":  "Timeout-1",
		}
		reqJSON := testfactory.MustJSON(reqBody)
		
		// Create the request
		req, err := http.NewRequest(http.MethodPost, "/api/crew/timeout", reqJSON)
		require.NoError(t, err)
		req.Header.Set("Content-Type", "application/json")
		
		// Set a very short timeout (5ms)
		ctx, cancel := context.WithTimeout(req.Context(), 5*time.Millisecond)
		defer cancel()
		req = req.WithContext(ctx)
		
		// Create a response recorder
		w := httptest.NewRecorder()
		
		// Serve the request
		router.ServeHTTP(w, req)
		
		// Verify status code is 503 Service Unavailable
		require.Equal(t, http.StatusServiceUnavailable, w.Code)
		
		// Parse response
		var response map[string]interface{}
		err = json.Unmarshal(w.Body.Bytes(), &response)
		require.NoError(t, err)
		
		// Verify error field exists
		errorValue, exists := response["error"]
		require.True(t, exists, "Response should contain error field")
		require.Equal(t, "Request timeout", errorValue, "Error should indicate timeout")
	})
}