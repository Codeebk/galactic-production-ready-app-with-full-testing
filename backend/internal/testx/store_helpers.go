package testx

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

// MinimalStore creates a store with exactly one crew member.
// Useful for simple tests that just need "some data" to exist.
func MinimalStore() *datastore.Store {
	store := datastore.NewStore()
	ClearStore(store)
	member := QuickCrewMember()
	_ = PopulateStore(store, []*models.CrewMember{member})
	return store
}
