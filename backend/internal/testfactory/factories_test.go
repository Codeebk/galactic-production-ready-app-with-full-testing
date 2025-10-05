package testfactory_test

import (
	"my-app/internal/testfactory"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestCrewMemberBuilder(t *testing.T) {
	t.Run("creates crew member with defaults", func(t *testing.T) {
		member := testfactory.NewCrewMemberBuilder().Build()

		require.NotNil(t, member)
		require.NotEmpty(t, member.ID)
		require.NotEmpty(t, member.Name)
		require.NotEmpty(t, member.CommID)
		require.Contains(t, member.CommID, "@test.starfleet.space")
		require.Equal(t, "Ensign", member.Rank)
		require.Equal(t, "USS Test", member.Ship)
		require.Equal(t, "Test-1", member.Sector)
	})

	t.Run("creates unique crew members", func(t *testing.T) {
		member1 := testfactory.NewCrewMemberBuilder().Build()
		member2 := testfactory.NewCrewMemberBuilder().Build()

		require.NotEqual(t, member1.ID, member2.ID, "IDs should be unique")
		require.NotEqual(t, member1.CommID, member2.CommID, "Comm IDs should be unique")
	})

	t.Run("allows customization with fluent API", func(t *testing.T) {
		member := testfactory.NewCrewMemberBuilder().
			WithName("Custom Name").
			WithCommID("custom@starfleet.space").
			WithRank("Captain").
			WithShip("USS Custom").
			WithSector("Custom-1").
			Build()

		require.Equal(t, "Custom Name", member.Name)
		require.Equal(t, "custom@starfleet.space", member.CommID)
		require.Equal(t, "Captain", member.Rank)
		require.Equal(t, "USS Custom", member.Ship)
		require.Equal(t, "Custom-1", member.Sector)
	})

	t.Run("creates deterministic crew member with fixed clock", func(t *testing.T) {
		fixedTime := time.Date(2025, 1, 1, 12, 0, 0, 0, time.UTC)

		member1 := testfactory.DeterministicCrewMember(fixedTime)
		member2 := testfactory.DeterministicCrewMember(fixedTime)

		// Same timestamp
		require.Equal(t, fixedTime, member1.Enlisted)
		require.Equal(t, fixedTime, member1.Updated)
		require.Equal(t, fixedTime, member2.Enlisted)
		require.Equal(t, fixedTime, member2.Updated)

		// But different IDs (still unique)
		require.NotEqual(t, member1.ID, member2.ID)
	})
}

func TestQuickHelpers(t *testing.T) {
	t.Run("QuickCrewMember creates valid member", func(t *testing.T) {
		member := testfactory.QuickCrewMember()

		require.NotNil(t, member)
		require.NotEmpty(t, member.ID)
		require.NotEmpty(t, member.CommID)
	})

	t.Run("CrewMemberWithCommID uses provided comm ID", func(t *testing.T) {
		commID := "specific@starfleet.space"
		member := testfactory.CrewMemberWithCommID(commID)

		require.Equal(t, commID, member.CommID)
		require.NotEmpty(t, member.ID)
	})

	t.Run("SampleCrewMembers creates requested count", func(t *testing.T) {
		members := testfactory.SampleCrewMembers(5)

		require.Len(t, members, 5)

		// Verify all have unique IDs
		ids := make(map[string]bool)
		for _, member := range members {
			require.NotEmpty(t, member.ID)
			require.False(t, ids[member.ID], "ID should be unique")
			ids[member.ID] = true
		}
	})

	t.Run("SampleCrewMembers has diverse data", func(t *testing.T) {
		members := testfactory.SampleCrewMembers(10)

		// Should have variety in ranks and ships
		ranks := make(map[string]bool)
		ships := make(map[string]bool)

		for _, member := range members {
			ranks[member.Rank] = true
			ships[member.Ship] = true
		}

		require.Greater(t, len(ranks), 1, "Should have multiple ranks")
		require.Greater(t, len(ships), 1, "Should have multiple ships")
	})
}

func TestDeterministicTesting(t *testing.T) {
	t.Run("WithFixedClock makes timestamps deterministic", func(t *testing.T) {
		fixedTime := time.Date(2025, 1, 1, 12, 0, 0, 0, time.UTC)
		restore := testfactory.WithFixedClock(fixedTime)
		defer restore()

		member := testfactory.QuickCrewMember()

		require.Equal(t, fixedTime, member.Enlisted)
		require.Equal(t, fixedTime, member.Updated)
	})

	t.Run("clock is restored after WithFixedClock", func(t *testing.T) {
		fixedTime := time.Date(2025, 1, 1, 12, 0, 0, 0, time.UTC)

		// Create member before fixed clock
		before := testfactory.QuickCrewMember()

		// Use fixed clock
		func() {
			restore := testfactory.WithFixedClock(fixedTime)
			defer restore()

			during := testfactory.QuickCrewMember()
			require.Equal(t, fixedTime, during.Enlisted)
		}()

		// Create member after fixed clock is restored
		after := testfactory.QuickCrewMember()

		// Before and after should have real timestamps (not fixed)
		require.NotEqual(t, fixedTime, before.Enlisted)
		require.NotEqual(t, fixedTime, after.Enlisted)
	})
}
