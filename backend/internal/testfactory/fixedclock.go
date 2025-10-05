package testfactory

import (
	"my-app/internal/models"
	"time"
)

// WithFixedClock sets the models.DefaultClock to return a fixed time
// and returns a function to restore the original clock when done.
// This is useful for making tests deterministic when working with time.
func WithFixedClock(fixedTime time.Time) func() {
	// Store the original clock implementation
	originalClock := models.DefaultClock
	
	// Create a test clock implementation
	testClock := &testClock{fixedTime: fixedTime}
	
	// Replace the default clock
	models.DefaultClock = testClock
	
	// Return a cleanup function that restores the original clock
	return func() {
		models.DefaultClock = originalClock
	}
}

// testClock implements the models.Clock interface for testing
type testClock struct {
	fixedTime time.Time
}

// Now returns the fixed test time
func (c *testClock) Now() time.Time {
	return c.fixedTime
}