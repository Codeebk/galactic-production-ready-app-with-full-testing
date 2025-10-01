package contract

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/getkin/kin-openapi/openapi3filter"
	"github.com/getkin/kin-openapi/routers"
	"github.com/getkin/kin-openapi/routers/gorillamux"
	"github.com/gin-gonic/gin"
)

// SchemaValidator validates HTTP requests and responses against OpenAPI schema
type SchemaValidator struct {
	router  routers.Router
	swagger *openapi3.T
}

// Router returns the OpenAPI router used by the validator
// This is helpful for debugging and direct route access
func (v *SchemaValidator) Router() routers.Router {
	return v.router
}

// NewSchemaValidator creates a new validator from an OpenAPI spec file
func NewSchemaValidator(specPath string) (*SchemaValidator, error) {
	// Load the OpenAPI specification
	absPath, err := filepath.Abs(specPath)
	if err != nil {
		return nil, fmt.Errorf("failed to get absolute path: %w", err)
	}

	loader := openapi3.NewLoader()
	doc, err := loader.LoadFromFile(absPath)
	if err != nil {
		return nil, fmt.Errorf("failed to load OpenAPI spec: %w", err)
	}

	// Validate the OpenAPI spec itself
	err = doc.Validate(loader.Context)
	if err != nil {
		return nil, fmt.Errorf("invalid OpenAPI spec: %w", err)
	}

	// Create a router for the paths in the OpenAPI spec
	router, err := gorillamux.NewRouter(doc)
	if err != nil {
		return nil, fmt.Errorf("failed to create router: %w", err)
	}

	return &SchemaValidator{
		router:  router,
		swagger: doc,
	}, nil
}

// ValidateRequest validates an HTTP request against the OpenAPI spec
func (v *SchemaValidator) ValidateRequest(req *http.Request) error {
	// Find the route for this request
	route, pathParams, err := v.router.FindRoute(req)
	if err != nil {
		return fmt.Errorf("route not found: %w", err)
	}

	// Set up the request validation input
	requestValidationInput := &openapi3filter.RequestValidationInput{
		Request:    req,
		PathParams: pathParams,
		Route:      route,
		Options: &openapi3filter.Options{
			AuthenticationFunc: openapi3filter.NoopAuthenticationFunc,
		},
	}

	// Validate the request
	err = openapi3filter.ValidateRequest(req.Context(), requestValidationInput)
	if err != nil {
		return fmt.Errorf("request validation failed: %w", err)
	}

	return nil
}

// ValidateResponse validates an HTTP response against the OpenAPI spec
func (v *SchemaValidator) ValidateResponse(req *http.Request, status int, body []byte) error {
	// Find the route for this request
	route, pathParams, err := v.router.FindRoute(req)
	if err != nil {
		return fmt.Errorf("route not found: %w", err)
	}

	// Create a response to validate
	responseValidationInput := &openapi3filter.ResponseValidationInput{
		RequestValidationInput: &openapi3filter.RequestValidationInput{
			Request:    req,
			PathParams: pathParams,
			Route:      route,
			Options: &openapi3filter.Options{
				AuthenticationFunc: openapi3filter.NoopAuthenticationFunc,
			},
		},
		Status: status,
		Options: &openapi3filter.Options{
			IncludeResponseStatus: true,
		},
	}

	// Add body if non-empty
	if len(body) > 0 {
		responseValidationInput.SetBodyBytes(body)
	}

	// Validate the response
	err = openapi3filter.ValidateResponse(req.Context(), responseValidationInput)
	if err != nil {
		return fmt.Errorf("response validation failed: %w", err)
	}

	return nil
}

// ValidateResponseDirect validates a response directly without using a response recorder
// This is useful for debugging and direct validation
func (v *SchemaValidator) ValidateResponseDirect(
	req *http.Request,
	route *routers.Route,
	pathParams map[string]string,
	status int,
	header http.Header,
	body []byte,
) error {
	// Create the validation inputs
	requestValidationInput := &openapi3filter.RequestValidationInput{
		Request:    req,
		PathParams: pathParams,
		Route:      route,
		Options: &openapi3filter.Options{
			AuthenticationFunc: openapi3filter.NoopAuthenticationFunc,
		},
	}
	
	// Create the response validation input
	responseValidationInput := &openapi3filter.ResponseValidationInput{
		RequestValidationInput: requestValidationInput,
		Status:                status,
		Header:                header,
		Options: &openapi3filter.Options{
			ExcludeRequestBody:    true,
			ExcludeResponseBody:   false,
			IncludeResponseStatus: true,
			MultiError:            true,
			AuthenticationFunc:    openapi3filter.NoopAuthenticationFunc,
		},
	}
	
	// Set the response body
	if len(body) > 0 {
		responseValidationInput.SetBodyBytes(body)
	}
	
	// Validate the response
	err := openapi3filter.ValidateResponse(req.Context(), responseValidationInput)
	if err != nil {
		return fmt.Errorf("response validation failed: %w", err)
	}
	
	return nil
}

// ValidateGinResponse is a utility to validate a Gin test response
func (v *SchemaValidator) ValidateGinResponse(w *httptest.ResponseRecorder, req *http.Request) error {
	// Find the route for this request
	route, pathParams, err := v.router.FindRoute(req)
	if err != nil {
		return fmt.Errorf("route not found: %w", err)
	}
	
	// Create header with Content-Type for validation
	header := make(http.Header)
	
	// Copy headers from the recorder
	for k, v := range w.Header() {
		header[k] = v
	}
	
	// Ensure Content-Type is set to application/json if not already set
	if header.Get("Content-Type") == "" {
		header.Set("Content-Type", "application/json")
	}
	
	// Use the direct validation method
	return v.ValidateResponseDirect(
		req,
		route,
		pathParams,
		w.Code,
		header,
		w.Body.Bytes(),
	)
}

// SetupContractValidationMiddleware returns a Gin middleware that validates requests and responses
func (v *SchemaValidator) SetupContractValidationMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Only validate in test mode
		if os.Getenv("CONTRACT_VALIDATION") != "1" {
			c.Next()
			return
		}

		// Clone the request for validation
		reqBody := []byte{}
		if c.Request.Body != nil {
			reqBody, _ = c.GetRawData()
			c.Request.Body = NewReadCloser(reqBody)
		}

		// Validate request
		err := v.ValidateRequest(c.Request)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error":   "Contract violation",
				"message": fmt.Sprintf("Request does not match API contract: %s", err.Error()),
			})
			c.Abort()
			return
		}

		// Create a response writer that captures the response
		writer := &responseBodyWriter{
			ResponseWriter: c.Writer,
			body:           &strings.Builder{},
		}
		c.Writer = writer

		// Process the request
		c.Next()

		// Don't validate further if response already has errors
		if c.Writer.Status() >= 500 {
			return
		}

		// Get the response body
		responseBody := writer.body.String()

		// Create a test request for validation
		testReq, _ := http.NewRequest(c.Request.Method, c.Request.URL.String(), nil)
		testReq = testReq.WithContext(c.Request.Context())
		for k, v := range c.Request.Header {
			testReq.Header[k] = v
		}

		// Validate response
		err = v.ValidateResponse(testReq, c.Writer.Status(), []byte(responseBody))
		if err != nil {
			fmt.Printf("Response validation failed: %s\n", err.Error())
			// We can't modify the response here as it's already sent
			// This is just for logging in tests
		}
	}
}

// Helper to re-read request body
type readCloser struct {
	data []byte
	pos  int
}

func NewReadCloser(data []byte) *readCloser {
	return &readCloser{data: data}
}

func (r *readCloser) Read(p []byte) (int, error) {
	if r.pos >= len(r.data) {
		return 0, errors.New("EOF")
	}
	n := copy(p, r.data[r.pos:])
	r.pos += n
	return n, nil
}

func (r *readCloser) Close() error {
	return nil
}

// Helper to capture response body
type responseBodyWriter struct {
	gin.ResponseWriter
	body *strings.Builder
}

func (w *responseBodyWriter) Write(b []byte) (int, error) {
	w.body.Write(b)
	return w.ResponseWriter.Write(b)
}

// Helper to validate JSON against schema directly
func ValidateJSONAgainstSchema(schema *openapi3.SchemaRef, data interface{}) error {
	var jsonData map[string]interface{}
	
	// Convert data to JSON if it's not already
	jsonBytes, err := json.Marshal(data)
	if err != nil {
		return fmt.Errorf("failed to marshal data to JSON: %w", err)
	}
	
	if err := json.Unmarshal(jsonBytes, &jsonData); err != nil {
		return fmt.Errorf("failed to unmarshal JSON: %w", err)
	}
	
	err = schema.Value.VisitJSON(jsonData)
	if err != nil {
		return fmt.Errorf("schema validation failed: %w", err)
	}
	
	return nil
}