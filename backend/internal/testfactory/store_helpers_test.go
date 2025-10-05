package testfactory_test

import (
	"my-app/internal/models"
	"my-app/internal/testfactory"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestStoreHelpers(t *testing.T) {
	t.Run("EmptyStore creates store with 0 members", func(t *testing.T) {
		store := testfactory.EmptyStore()
		require.NotNil(t, store)

		// Should be empty
		crew := store.GetAllCrew()
		require.Len(t, crew, 0)
	})

	t.Run("SingleMemberStore creates store with 1 member", func(t *testing.T) {
		store := testfactory.SingleMemberStore()
		require.NotNil(t, store)

		// Should have exactly 1 crew member
		crew := store.GetAllCrew()
		require.Len(t, crew, 1)
	})

	t.Run("ClearStore removes all crew members", func(t *testing.T) {
		store := testfactory.SingleMemberStore()

		// Add some crew
		members := testfactory.SampleCrewMembers(5)
		err := testfactory.PopulateStore(store, members)
		require.NoError(t, err)

		// Should have 6 (1 from minimal + 5 added)
		crew := store.GetAllCrew()
		require.Len(t, crew, 6)

		// Clear the store
		testfactory.ClearStore(store)

		// Should be empty
		crew = store.GetAllCrew()
		require.Len(t, crew, 0)
	})

	t.Run("ClearStore is idempotent", func(t *testing.T) {
		store := testfactory.SingleMemberStore()

		// Clear multiple times
		testfactory.ClearStore(store)
		testfactory.ClearStore(store)
		testfactory.ClearStore(store)

		// Should still be empty
		crew := store.GetAllCrew()
		require.Len(t, crew, 0)
	})

	t.Run("PopulateStore adds crew members", func(t *testing.T) {
		store := testfactory.SingleMemberStore()
		testfactory.ClearStore(store) // Start empty

		members := testfactory.SampleCrewMembers(3)
		err := testfactory.PopulateStore(store, members)
		require.NoError(t, err)

		crew := store.GetAllCrew()
		require.Len(t, crew, 3)
	})

	t.Run("StoreWithCrew creates store with exact crew", func(t *testing.T) {
		members := testfactory.SampleCrewMembers(4)
		store, err := testfactory.StoreWithCrew(members)
		require.NoError(t, err)
		require.NotNil(t, store)

		crew := store.GetAllCrew()
		require.Len(t, crew, 4)
	})

	t.Run("StoreWithCrew creates independent stores", func(t *testing.T) {
		members := testfactory.SampleCrewMembers(2)

		store1, err1 := testfactory.StoreWithCrew(members)
		require.NoError(t, err1)

		store2, err2 := testfactory.StoreWithCrew(members)
		require.NoError(t, err2)

		// Both should have 2 crew
		require.Len(t, store1.GetAllCrew(), 2)
		require.Len(t, store2.GetAllCrew(), 2)

		// Modifying one shouldn't affect the other
		testfactory.ClearStore(store1)
		require.Len(t, store1.GetAllCrew(), 0)
		require.Len(t, store2.GetAllCrew(), 2)
	})
}

func TestStoreIsolation(t *testing.T) {
	t.Run("each test gets independent store", func(t *testing.T) {
		// Test 1
		store1 := testfactory.SingleMemberStore()
		testfactory.ClearStore(store1)
		require.Len(t, store1.GetAllCrew(), 0)

		// Test 2 (simulated in same test)
		store2 := testfactory.SingleMemberStore()
		testfactory.ClearStore(store2)
		require.Len(t, store2.GetAllCrew(), 0)

		// Add to store1
		member := testfactory.QuickCrewMember()
		members := []*models.CrewMember{member}
		err := testfactory.PopulateStore(store1, members)
		require.NoError(t, err)

		// store2 should still be empty
		require.Len(t, store1.GetAllCrew(), 1)
		require.Len(t, store2.GetAllCrew(), 0)
	})
}
