package models

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// TestClock is a test implementation of the Clock interface
type TestClock struct {
	FixedTime time.Time
}

// Now returns the fixed time for testing
func (c *TestClock) Now() time.Time {
	return c.FixedTime
}

func TestNewCrewMember(t *testing.T) {
	// Define test cases
	testCases := []struct {
		name          string
		inputName     string
		inputCommID   string
		inputRank     string
		inputShip     string
		inputSector   string
		fixedTime     time.Time
		expectedName  string
		expectedEmail string
		expectedRank  string
		expectedShip  string
		expectedSector string
	}{
		{
			name:          "Create new crew member with fixed time",
			inputName:     "Test User",
			inputCommID:   "test.user@starfleet.space",
			inputRank:     "Captain",
			inputShip:     "USS Enterprise",
			inputSector:   "Alpha-1",
			fixedTime:     time.Date(2001, 1, 1, 0, 0, 0, 0, time.UTC),
			expectedName:  "Test User",
			expectedEmail: "test.user@starfleet.space",
			expectedRank:  "Captain", 
			expectedShip:  "USS Enterprise",
			expectedSector: "Alpha-1",
		},
		{
			name:          "Create new crew member with different rank",
			inputName:     "John Doe",
			inputCommID:   "john.doe@starfleet.space",
			inputRank:     "Commander",
			inputShip:     "USS Voyager",
			inputSector:   "Beta-2",
			fixedTime:     time.Date(2001, 1, 1, 0, 0, 0, 0, time.UTC),
			expectedName:  "John Doe",
			expectedEmail: "john.doe@starfleet.space",
			expectedRank:  "Commander",
			expectedShip:  "USS Voyager",
			expectedSector: "Beta-2",
		},
	}

	// Run test cases
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Save original clock
			originalClock := DefaultClock
			
			// Set up a fixed clock for testing
			fixedClock := &TestClock{FixedTime: tc.fixedTime}
			DefaultClock = fixedClock
			
			// Restore original clock after test
			defer func() { DefaultClock = originalClock }()
			
			// Create a new crew member using the original function
			crew := NewCrewMember(tc.inputName, tc.inputCommID, tc.inputRank, tc.inputShip, tc.inputSector)
			
			// Verify ID is a UUID (not empty)
			require.NotEmpty(t, crew.ID)
			
			// Verify other fields match expected values
			require.Equal(t, tc.expectedName, crew.Name)
			require.Equal(t, tc.expectedEmail, crew.CommID)
			require.Equal(t, tc.expectedRank, crew.Rank)
			require.Equal(t, tc.expectedShip, crew.Ship)
			require.Equal(t, tc.expectedSector, crew.Sector)
			
			// Verify time fields match expected fixed time
			require.Equal(t, tc.fixedTime, crew.Enlisted)
			require.Equal(t, tc.fixedTime, crew.Updated)
		})
	}
}

func TestUpdateCrewMember(t *testing.T) {
	// Define creation time and update time
	creationTime := time.Date(2001, 1, 1, 0, 0, 0, 0, time.UTC)
	updateTime := time.Date(2001, 1, 2, 0, 0, 0, 0, time.UTC)
	
	// Define test cases
	testCases := []struct {
		name          string
		initialName   string
		initialCommID string
		initialRank   string
		initialShip   string
		initialSector string
		updateName    string
		updateCommID  string
		updateRank    string
		updateShip    string
		updateSector  string
	}{
		{
			name:          "Update all fields of crew member",
			initialName:   "Initial Name",
			initialCommID: "initial.comm@starfleet.space",
			initialRank:   "Ensign",
			initialShip:   "USS Enterprise", 
			initialSector: "Alpha-1",
			updateName:    "Updated Name",
			updateCommID:  "updated.comm@starfleet.space",
			updateRank:    "Lieutenant", 
			updateShip:    "USS Discovery",
			updateSector:  "Beta-2",
		},
		{
			name:          "Update only some fields",
			initialName:   "John Smith",
			initialCommID: "john.smith@starfleet.space",
			initialRank:   "Commander",
			initialShip:   "USS Voyager",
			initialSector: "Gamma-3",
			updateName:    "John Smith", // Same name
			updateCommID:  "john.smith@starfleet.space", // Same email
			updateRank:    "Captain", // Promoted
			updateShip:    "USS Enterprise", // Transferred
			updateSector:  "Alpha-1", // Sector change
		},
	}

	// Run test cases
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Save original clock
			originalClock := DefaultClock
			
			// Set up a fixed clock for creation time
			creationClock := &TestClock{FixedTime: creationTime}
			DefaultClock = creationClock
			
			// Create initial crew member using original function
			crew := NewCrewMember(
				tc.initialName, 
				tc.initialCommID, 
				tc.initialRank, 
				tc.initialShip, 
				tc.initialSector,
			)
			
			// Switch to update time
			updateClock := &TestClock{FixedTime: updateTime}
			DefaultClock = updateClock
			
			// Make sure we restore the original clock after test
			defer func() { DefaultClock = originalClock }()
			
			// Verify initial state
			require.Equal(t, tc.initialName, crew.Name)
			require.Equal(t, tc.initialCommID, crew.CommID)
			require.Equal(t, tc.initialRank, crew.Rank)
			require.Equal(t, tc.initialShip, crew.Ship)
			require.Equal(t, tc.initialSector, crew.Sector)
			require.Equal(t, creationTime, crew.Enlisted)
			require.Equal(t, creationTime, crew.Updated)
			
			// Update the crew member using original function
			crew.Update(
				tc.updateName, 
				tc.updateCommID, 
				tc.updateRank, 
				tc.updateShip, 
				tc.updateSector,
			)
			
			// Verify updated state
			require.Equal(t, tc.updateName, crew.Name)
			require.Equal(t, tc.updateCommID, crew.CommID)
			require.Equal(t, tc.updateRank, crew.Rank)
			require.Equal(t, tc.updateShip, crew.Ship)
			require.Equal(t, tc.updateSector, crew.Sector)
			
			// Enlisted time should remain unchanged
			require.Equal(t, creationTime, crew.Enlisted)
			
			// Updated time should be changed to update time
			require.Equal(t, updateTime, crew.Updated)
		})
	}
}

// Note: Validation tests are not included as the validation is enforced
// at the handler level using Gin binding tags, not in the model methods.