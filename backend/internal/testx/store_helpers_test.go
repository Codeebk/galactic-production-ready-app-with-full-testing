package testx_test

import (
	"my-app/internal/models"
	"my-app/internal/testx"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestStoreHelpers(t *testing.T) {
	t.Run("MinimalStore creates empty store", func(t *testing.T) {
		store := testx.MinimalStore()
		require.NotNil(t, store)

		// Should have exactly 1 crew member
		crew := store.GetAllCrew()
		require.Len(t, crew, 1)
	})

	t.Run("ClearStore removes all crew members", func(t *testing.T) {
		store := testx.MinimalStore()

		// Add some crew
		members := testx.SampleCrewMembers(5)
		err := testx.PopulateStore(store, members)
		require.NoError(t, err)

		// Should have 6 (1 from minimal + 5 added)
		crew := store.GetAllCrew()
		require.Len(t, crew, 6)

		// Clear the store
		testx.ClearStore(store)

		// Should be empty
		crew = store.GetAllCrew()
		require.Len(t, crew, 0)
	})

	t.Run("ClearStore is idempotent", func(t *testing.T) {
		store := testx.MinimalStore()

		// Clear multiple times
		testx.ClearStore(store)
		testx.ClearStore(store)
		testx.ClearStore(store)

		// Should still be empty
		crew := store.GetAllCrew()
		require.Len(t, crew, 0)
	})

	t.Run("PopulateStore adds crew members", func(t *testing.T) {
		store := testx.MinimalStore()
		testx.ClearStore(store) // Start empty

		members := testx.SampleCrewMembers(3)
		err := testx.PopulateStore(store, members)
		require.NoError(t, err)

		crew := store.GetAllCrew()
		require.Len(t, crew, 3)
	})

	t.Run("StoreWithCrew creates store with exact crew", func(t *testing.T) {
		members := testx.SampleCrewMembers(4)
		store, err := testx.StoreWithCrew(members)
		require.NoError(t, err)
		require.NotNil(t, store)

		crew := store.GetAllCrew()
		require.Len(t, crew, 4)
	})

	t.Run("StoreWithCrew creates independent stores", func(t *testing.T) {
		members := testx.SampleCrewMembers(2)

		store1, err1 := testx.StoreWithCrew(members)
		require.NoError(t, err1)

		store2, err2 := testx.StoreWithCrew(members)
		require.NoError(t, err2)

		// Both should have 2 crew
		require.Len(t, store1.GetAllCrew(), 2)
		require.Len(t, store2.GetAllCrew(), 2)

		// Modifying one shouldn't affect the other
		testx.ClearStore(store1)
		require.Len(t, store1.GetAllCrew(), 0)
		require.Len(t, store2.GetAllCrew(), 2)
	})
}

func TestStoreIsolation(t *testing.T) {
	t.Run("each test gets independent store", func(t *testing.T) {
		// Test 1
		store1 := testx.MinimalStore()
		testx.ClearStore(store1)
		require.Len(t, store1.GetAllCrew(), 0)

		// Test 2 (simulated in same test)
		store2 := testx.MinimalStore()
		testx.ClearStore(store2)
		require.Len(t, store2.GetAllCrew(), 0)

		// Add to store1
		member := testx.QuickCrewMember()
		members := []*models.CrewMember{member}
		err := testx.PopulateStore(store1, members)
		require.NoError(t, err)

		// store2 should still be empty
		require.Len(t, store1.GetAllCrew(), 1)
		require.Len(t, store2.GetAllCrew(), 0)
	})
}
