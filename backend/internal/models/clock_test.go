package models

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestRealClock(t *testing.T) {
	// Create a RealClock instance
	clock := RealClock{}

	// Get the system time before calling Now()
	before := time.Now()

	// Call the Now() method
	result := clock.Now()

	// Get the system time after calling Now()
	after := time.Now()

	// The result should be between before and after, or very close to them
	// (allowing for small timing variations)
	require.True(t,
		result.After(before.Add(-10*time.Millisecond)) &&
			result.Before(after.Add(10*time.Millisecond)),
		"RealClock.Now() should return a time close to the current time",
	)
}
