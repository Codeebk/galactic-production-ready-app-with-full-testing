package testfactory

import (
	"fmt"
	"my-app/internal/models"
	"sync/atomic"
	"time"
)

// Counter for generating unique test data
var testCounter uint64

// CrewMemberBuilder provides a fluent interface for creating test crew members
// with sensible defaults and the ability to override specific fields.
// This ensures deterministic test data while keeping tests readable.
type CrewMemberBuilder struct {
	name   string
	commID string
	rank   string
	ship   string
	sector string
	clock  models.Clock
}

// NewCrewMemberBuilder creates a new builder with default test values.
// Each call generates unique IDs using an atomic counter to prevent conflicts.
func NewCrewMemberBuilder() *CrewMemberBuilder {
	// Increment counter atomically for thread-safe unique IDs
	count := atomic.AddUint64(&testCounter, 1)

	return &CrewMemberBuilder{
		name:   fmt.Sprintf("Test Crew Member %d", count),
		commID: fmt.Sprintf("test-%d@test.starfleet.space", count),
		rank:   "Ensign",
		ship:   "USS Test",
		sector: "Test-1",
		clock:  models.DefaultClock,
	}
}

// WithName sets the name field
func (b *CrewMemberBuilder) WithName(name string) *CrewMemberBuilder {
	b.name = name
	return b
}

// WithCommID sets the communication ID field
func (b *CrewMemberBuilder) WithCommID(commID string) *CrewMemberBuilder {
	b.commID = commID
	return b
}

// WithRank sets the rank field
func (b *CrewMemberBuilder) WithRank(rank string) *CrewMemberBuilder {
	b.rank = rank
	return b
}

// WithShip sets the ship field
func (b *CrewMemberBuilder) WithShip(ship string) *CrewMemberBuilder {
	b.ship = ship
	return b
}

// WithSector sets the sector field
func (b *CrewMemberBuilder) WithSector(sector string) *CrewMemberBuilder {
	b.sector = sector
	return b
}

// WithClock sets a custom clock for deterministic timestamps
func (b *CrewMemberBuilder) WithClock(clock models.Clock) *CrewMemberBuilder {
	b.clock = clock
	return b
}

// Build creates the crew member with the configured values
func (b *CrewMemberBuilder) Build() *models.CrewMember {
	// Temporarily set the clock for deterministic timestamps
	originalClock := models.DefaultClock
	models.DefaultClock = b.clock
	defer func() { models.DefaultClock = originalClock }()

	return models.NewCrewMember(b.name, b.commID, b.rank, b.ship, b.sector)
}

// QuickCrewMember creates a crew member with minimal configuration.
// Useful for tests that don't care about specific field values.
func QuickCrewMember() *models.CrewMember {
	return NewCrewMemberBuilder().Build()
}

// CrewMemberWithCommID creates a crew member with a specific comm ID.
// Useful for testing uniqueness constraints.
func CrewMemberWithCommID(commID string) *models.CrewMember {
	return NewCrewMemberBuilder().WithCommID(commID).Build()
}

// DeterministicCrewMember creates a crew member with a fixed timestamp.
// Useful for snapshot testing or comparing exact values.
func DeterministicCrewMember(fixedTime time.Time) *models.CrewMember {
	fixedClock := &testClock{fixedTime: fixedTime}
	return NewCrewMemberBuilder().WithClock(fixedClock).Build()
}

// SampleCrewMembers returns a slice of diverse test crew members.
// Useful for populating test stores with realistic data.
func SampleCrewMembers(count int) []*models.CrewMember {
	members := make([]*models.CrewMember, count)

	ranks := []string{"Ensign", "Lieutenant", "Commander", "Captain"}
	ships := []string{"USS Enterprise", "USS Voyager", "USS Discovery", "USS Defiant"}
	sectors := []string{"Alpha-1", "Beta-2", "Gamma-3", "Delta-4"}

	for i := 0; i < count; i++ {
		members[i] = NewCrewMemberBuilder().
			WithRank(ranks[i%len(ranks)]).
			WithShip(ships[i%len(ships)]).
			WithSector(sectors[i%len(sectors)]).
			Build()
	}

	return members
}
