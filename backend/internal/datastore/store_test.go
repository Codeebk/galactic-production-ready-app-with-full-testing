package datastore_test

import (
	"errors"
	"my-app/internal/datastore"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCreateCrew(t *testing.T) {
	// Define test cases
	testCases := []struct {
		name        string
		initialCrew []testCrewData // Pre-populated crew members
		newCrew     testCrewData   // New crew to add
		expectError error          // Expected error
	}{
		{
			name:        "Create unique crew member",
			initialCrew: []testCrewData{},
			newCrew: testCrewData{
				name:   "New Member",
				commID: "new.member@starfleet.space",
				rank:   "Ensign",
				ship:   "USS Enterprise",
				sector: "Alpha-1",
			},
			expectError: nil,
		},
		{
			name: "Create crew with duplicate comm_id",
			initialCrew: []testCrewData{
				{
					name:   "Existing Member",
					commID: "duplicate@starfleet.space",
					rank:   "Commander",
					ship:   "USS Voyager",
					sector: "Beta-2",
				},
			},
			newCrew: testCrewData{
				name:   "New Member",
				commID: "duplicate@starfleet.space", // Same as existing
				rank:   "Ensign",
				ship:   "USS Enterprise",
				sector: "Alpha-1",
			},
			expectError: datastore.ErrCrewExists,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Create a fresh store for each test
			store := datastore.NewStore()

			// Add initial crew members
			for _, crew := range tc.initialCrew {
				_, err := store.CreateCrew(crew.name, crew.commID, crew.rank, crew.ship, crew.sector)
				require.NoError(t, err, "Failed to add initial crew member")
			}

			// Create the new crew member
			crew, err := store.CreateCrew(tc.newCrew.name, tc.newCrew.commID, tc.newCrew.rank, tc.newCrew.ship, tc.newCrew.sector)

			// Verify error
			if tc.expectError != nil {
				require.Error(t, err)
				require.True(t, errors.Is(err, tc.expectError))
				require.Nil(t, crew)
			} else {
				require.NoError(t, err)
				require.NotNil(t, crew)
				require.Equal(t, tc.newCrew.name, crew.Name)
				require.Equal(t, tc.newCrew.commID, crew.CommID)
				require.Equal(t, tc.newCrew.rank, crew.Rank)
				require.Equal(t, tc.newCrew.ship, crew.Ship)
				require.Equal(t, tc.newCrew.sector, crew.Sector)
				require.NotEmpty(t, crew.ID)
				require.False(t, crew.Enlisted.IsZero())
				require.False(t, crew.Updated.IsZero())
			}
		})
	}
}

func TestGetCrewByID(t *testing.T) {
	// Create a store with a test crew member
	store := datastore.NewStore()

	// Add a test crew member
	crew, err := store.CreateCrew("Test Crew", "test.crew@starfleet.space", "Commander", "USS Test", "Test-1")
	require.NoError(t, err)
	require.NotEmpty(t, crew.ID)

	testCases := []struct {
		name        string
		id          string
		expectError error
	}{
		{
			name:        "Get existing crew member",
			id:          crew.ID,
			expectError: nil,
		},
		{
			name:        "Get non-existing crew member",
			id:          "non-existing-id",
			expectError: datastore.ErrCrewNotFound,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Get the crew member
			result, err := store.GetCrewByID(tc.id)

			// Verify error
			if tc.expectError != nil {
				require.Error(t, err)
				require.True(t, errors.Is(err, tc.expectError))
				require.Nil(t, result)
			} else {
				require.NoError(t, err)
				require.NotNil(t, result)
				require.Equal(t, crew.ID, result.ID)
				require.Equal(t, crew.Name, result.Name)
				require.Equal(t, crew.CommID, result.CommID)
			}
		})
	}
}

func TestUpdateCrew(t *testing.T) {
	// Create a store with test crew members
	store := datastore.NewStore()

	// Add first test crew member
	crew1, err := store.CreateCrew("First Crew", "first.crew@starfleet.space", "Commander", "USS First", "First-1")
	require.NoError(t, err)

	// Add second test crew member
	_, err = store.CreateCrew("Second Crew", "second.crew@starfleet.space", "Ensign", "USS Second", "Second-2")
	require.NoError(t, err)

	testCases := []struct {
		name        string
		id          string
		newName     string
		newCommID   string
		newRank     string
		newShip     string
		newSector   string
		expectError error
	}{
		{
			name:        "Update existing crew member",
			id:          crew1.ID,
			newName:     "Updated First Crew",
			newCommID:   "updated.first@starfleet.space",
			newRank:     "Captain",
			newShip:     "USS Updated",
			newSector:   "Updated-1",
			expectError: nil,
		},
		{
			name:        "Update with duplicate comm_id",
			id:          crew1.ID,
			newName:     "Updated First Crew",
			newCommID:   "second.crew@starfleet.space", // Already used by crew2
			newRank:     "Captain",
			newShip:     "USS Updated",
			newSector:   "Updated-1",
			expectError: datastore.ErrCrewExists,
		},
		{
			name:        "Update non-existing crew member",
			id:          "non-existing-id",
			newName:     "Non-existing Crew",
			newCommID:   "non.existing@starfleet.space",
			newRank:     "Unknown",
			newShip:     "USS Unknown",
			newSector:   "Unknown-0",
			expectError: datastore.ErrCrewNotFound,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Update the crew member
			result, err := store.UpdateCrew(tc.id, tc.newName, tc.newCommID, tc.newRank, tc.newShip, tc.newSector)

			// Verify error
			if tc.expectError != nil {
				require.Error(t, err)
				require.True(t, errors.Is(err, tc.expectError))
				require.Nil(t, result)
			} else {
				require.NoError(t, err)
				require.NotNil(t, result)
				require.Equal(t, tc.id, result.ID)
				require.Equal(t, tc.newName, result.Name)
				require.Equal(t, tc.newCommID, result.CommID)
				require.Equal(t, tc.newRank, result.Rank)
				require.Equal(t, tc.newShip, result.Ship)
				require.Equal(t, tc.newSector, result.Sector)
			}
		})
	}
}

func TestDeleteCrew(t *testing.T) {
	// Create a store with a test crew member
	store := datastore.NewStore()

	// Add a test crew member
	crew, err := store.CreateCrew("Test Crew", "test.crew@starfleet.space", "Commander", "USS Test", "Test-1")
	require.NoError(t, err)

	testCases := []struct {
		name        string
		id          string
		expectError error
	}{
		{
			name:        "Delete existing crew member",
			id:          crew.ID,
			expectError: nil,
		},
		{
			name:        "Delete already deleted crew member",
			id:          crew.ID, // Will be deleted in the first test
			expectError: datastore.ErrCrewNotFound,
		},
		{
			name:        "Delete non-existing crew member",
			id:          "non-existing-id",
			expectError: datastore.ErrCrewNotFound,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Delete the crew member
			err := store.DeleteCrew(tc.id)

			// Verify error
			if tc.expectError != nil {
				require.Error(t, err)
				require.True(t, errors.Is(err, tc.expectError))
			} else {
				require.NoError(t, err)

				// Verify the crew member was actually deleted
				_, err := store.GetCrewByID(tc.id)
				require.Error(t, err)
				require.True(t, errors.Is(err, datastore.ErrCrewNotFound))
			}
		})
	}
}

// Helper struct for test data
type testCrewData struct {
	name   string
	commID string
	rank   string
	ship   string
	sector string
}

func TestGetAllCrew(t *testing.T) {
	// Define test cases
	testCases := []struct {
		name        string
		initialCrew []testCrewData // Pre-populated crew members
		expectCount int            // Expected number of crew members
	}{
		{
			name:        "Empty store returns empty slice",
			initialCrew: []testCrewData{},
			expectCount: 0,
		},
		{
			name: "Store with one crew member returns one member",
			initialCrew: []testCrewData{
				{
					name:   "Test Name",
					commID: "test.email@starfleet.space",
					rank:   "Lieutenant",
					ship:   "USS Test",
					sector: "Test-1",
				},
			},
			expectCount: 1,
		},
		{
			name: "Store with multiple crew members returns all members",
			initialCrew: []testCrewData{
				{
					name:   "Test 1",
					commID: "test1@starfleet.space",
					rank:   "Ensign",
					ship:   "USS Test",
					sector: "Alpha-1",
				},
				{
					name:   "Test 2",
					commID: "test2@starfleet.space",
					rank:   "Commander",
					ship:   "USS Test",
					sector: "Alpha-2",
				},
				{
					name:   "Test 3",
					commID: "test3@starfleet.space",
					rank:   "Captain",
					ship:   "USS Test",
					sector: "Alpha-3",
				},
			},
			expectCount: 3,
		},
	}

	// Run test cases
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Create a fresh store for each test case
			store := datastore.NewStore()

			// Clear initial data
			initialCrew := store.GetAllCrew()
			for _, crew := range initialCrew {
				err := store.DeleteCrew(crew.ID)
				require.NoError(t, err)
			}

			// Add test crew members
			for _, crewData := range tc.initialCrew {
				_, err := store.CreateCrew(
					crewData.name,
					crewData.commID,
					crewData.rank,
					crewData.ship,
					crewData.sector,
				)
				require.NoError(t, err)
			}

			// Execute the function under test
			result := store.GetAllCrew()

			// Verify results
			require.NotNil(t, result)
			require.Len(t, result, tc.expectCount)

			// If expected count > 0, verify each crew member has expected fields
			if tc.expectCount > 0 {
				// Create a map of comm IDs to verify all expected crew members are present
				commIDMap := make(map[string]bool)
				for _, crew := range tc.initialCrew {
					commIDMap[crew.commID] = true
				}

				// Check each returned crew member
				for _, crew := range result {
					require.Contains(t, commIDMap, crew.CommID)
				}
			}
		})
	}
}
