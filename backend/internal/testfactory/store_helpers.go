package testfactory

import (
	"my-app/internal/datastore"
	"my-app/internal/models"
)

// ClearStore removes all crew members from a store.
// Useful for resetting test state between test cases.
func ClearStore(store *datastore.Store) {
	// Get all crew and delete them one by one
	allCrew := store.GetAllCrew()
	for _, crew := range allCrew {
		_ = store.DeleteCrew(crew.ID) // Ignore errors, crew might already be deleted
	}
}

// PopulateStore adds crew members to a store.
// Useful for setting up test scenarios with specific data.
func PopulateStore(store *datastore.Store, members []*models.CrewMember) error {
	for _, member := range members {
		_, err := store.CreateCrew(member.Name, member.CommID, member.Rank, member.Ship, member.Sector)
		if err != nil {
			return err
		}
	}
	return nil
}

// StoreWithCrew creates a fresh store populated with the given crew members.
// This is idempotent - calling it multiple times creates independent stores.
func StoreWithCrew(members []*models.CrewMember) (*datastore.Store, error) {
	store := datastore.NewStore()
	ClearStore(store) // Remove seed data
	err := PopulateStore(store, members)
	if err != nil {
		return nil, err
	}
	return store, nil
}

// EmptyStore creates a store with no crew members (removes seed data).
// Useful for tests that need a clean slate or will add their own data.
func EmptyStore() *datastore.Store {
	store := datastore.NewStore()
	ClearStore(store)
	return store
}

// SingleMemberStore creates a store with exactly one crew member.
// Useful for simple tests that just need "some data" to exist.
// Returns nil if crew creation fails (should never happen in practice).
func SingleMemberStore() *datastore.Store {
	store := datastore.NewStore()
	ClearStore(store)
	member := QuickCrewMember()
	err := PopulateStore(store, []*models.CrewMember{member})
	if err != nil {
		// This should never happen with test data, but handle it gracefully
		panic("testfactory: failed to create SingleMemberStore: " + err.Error())
	}
	return store
}
