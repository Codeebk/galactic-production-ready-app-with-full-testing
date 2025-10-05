package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func TestRequestID(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name           string
		incomingReqID  string
		expectGenerate bool
	}{
		{
			name:           "Generates request ID when not provided",
			incomingReqID:  "",
			expectGenerate: true,
		},
		{
			name:           "Uses provided request ID",
			incomingReqID:  "test-request-123",
			expectGenerate: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			router := gin.New()
			router.Use(RequestID())

			var capturedID string
			router.GET("/test", func(c *gin.Context) {
				capturedID = GetRequestID(c)
				c.String(http.StatusOK, "OK")
			})

			req := httptest.NewRequest("GET", "/test", nil)
			if tt.incomingReqID != "" {
				req.Header.Set("X-Request-ID", tt.incomingReqID)
			}

			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			// Check response header
			responseID := w.Header().Get("X-Request-ID")
			assert.NotEmpty(t, responseID, "Response should include X-Request-ID header")

			// Check context value
			assert.Equal(t, responseID, capturedID, "Context request ID should match header")

			if tt.expectGenerate {
				assert.NotEqual(t, tt.incomingReqID, responseID, "Should generate new ID")
				_, err := uuid.Parse(responseID)
				assert.NoError(t, err, "Generated ID should be valid UUID")
			} else {
				assert.Equal(t, tt.incomingReqID, responseID, "Should use provided ID")
			}
		})
	}
}

func TestGetRequestID_NotSet(t *testing.T) {
	gin.SetMode(gin.TestMode)

	c, _ := gin.CreateTestContext(httptest.NewRecorder())

	// Request ID not set in context
	requestID := GetRequestID(c)

	assert.Equal(t, "unknown", requestID, "Should return 'unknown' when not set")
}
