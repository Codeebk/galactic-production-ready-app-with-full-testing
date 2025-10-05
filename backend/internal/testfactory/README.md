# Test Factory Package

This package provides utilities for creating deterministic test data and managing test stores.

## Quick Start

```go
import "my-app/internal/testfactory"

// Create a crew member with defaults
member := testfactory.QuickCrewMember()

// Create a test store with specific data
members := testfactory.SampleCrewMembers(5)
store, _ := testfactory.StoreWithCrew(members)
```

## 📦 What's Inside

### 1. Crew Member Factory (fluent builder)

Create test crew members with automatic unique IDs:

```go
// Simple: Just give me a valid crew member
member := testfactory.QuickCrewMember()
// Result: test-1@test.starfleet.space with auto-generated name

// Specific: I need a particular comm ID
member := testfactory.CrewMemberWithCommID("specific@example.com")

// Custom: I want full control
member := testfactory.NewCrewMemberBuilder().
    WithName("Captain Kirk").
    WithRank("Captain").
    WithShip("USS Enterprise").
    WithSector("Alpha-1").
    Build()
```

### 2. Store Helpers

Manage test store state easily:

```go
// Empty store (no seed data)
store := testfactory.EmptyStore()

// Store with exactly one member
store := testfactory.SingleMemberStore()

// Store with specific crew
members := testfactory.SampleCrewMembers(10)
store, err := testfactory.StoreWithCrew(members)

// Clear existing store (idempotent)
testfactory.ClearStore(store)
testfactory.ClearStore(store) // Safe to call multiple times
```

### 3. Deterministic Testing

Control timestamps for reproducible tests:

```go
func TestSomething(t *testing.T) {
    // Fix the clock for this test
    fixedTime := time.Date(2025, 10, 4, 12, 0, 0, 0, time.UTC)
    restore := testfactory.WithFixedClock(fixedTime)
    defer restore() // Restore real clock when done
    
    // All crew members created now have fixedTime timestamps
    member := testfactory.QuickCrewMember()
    assert.Equal(t, fixedTime, member.Enlisted)
}
```

## 🎯 Why Use This Package?

### ✅ Unique IDs Automatically
No more test failures from duplicate comm IDs! Each call to the builder increments an atomic counter:

```go
member1 := testfactory.QuickCrewMember() // test-1@test.starfleet.space
member2 := testfactory.QuickCrewMember() // test-2@test.starfleet.space
member3 := testfactory.QuickCrewMember() // test-3@test.starfleet.space
```

### ✅ Readable Tests
Fluent API makes tests self-documenting:

```go
// ❌ Hard to read
m := models.NewCrewMember("Test", "test@space.com", "Ensign", "USS Test", "A-1")

// ✅ Clear intent
member := testfactory.NewCrewMemberBuilder().
    WithName("Test").
    WithRank("Ensign").
    Build()
```

### ✅ Test Isolation
Each test gets an independent store:

```go
func TestCreate(t *testing.T) {
    store := testfactory.EmptyStore() // Fresh store, no interference
    // ... your test
}

func TestUpdate(t *testing.T) {
    store := testfactory.SingleMemberStore() // Independent from TestCreate
    // ... your test
}
```

### ✅ Deterministic Results
Same inputs = same outputs, every time:

```go
// Without fixed clock: timestamps vary ❌
member1 := models.NewCrewMember(...)
member2 := models.NewCrewMember(...)
// member1.Enlisted != member2.Enlisted

// With fixed clock: timestamps identical ✅
fixedTime := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
restore := testfactory.WithFixedClock(fixedTime)
defer restore()

member1 := testfactory.QuickCrewMember()
member2 := testfactory.QuickCrewMember()
// member1.Enlisted == member2.Enlisted == fixedTime
```

## 📚 Complete API Reference

### Factory Functions

| Function | Purpose | Example |
|----------|---------|---------|
| `QuickCrewMember()` | Create with auto-generated fields | `member := testfactory.QuickCrewMember()` |
| `CrewMemberWithCommID(id)` | Create with specific comm ID | `member := testfactory.CrewMemberWithCommID("test@example.com")` |
| `DeterministicCrewMember(time)` | Create with fixed timestamp | `member := testfactory.DeterministicCrewMember(fixedTime)` |
| `SampleCrewMembers(count)` | Create diverse set of members | `members := testfactory.SampleCrewMembers(10)` |

### Builder Methods

| Method | Purpose |
|--------|---------|
| `NewCrewMemberBuilder()` | Start building a crew member |
| `.WithName(name)` | Set the name |
| `.WithCommID(id)` | Set the comm ID |
| `.WithRank(rank)` | Set the rank |
| `.WithShip(ship)` | Set the ship |
| `.WithSector(sector)` | Set the sector |
| `.WithClock(clock)` | Set custom clock for timestamps |
| `.Build()` | Create the crew member |

### Store Helpers

| Function | Purpose | Returns Error? |
|----------|---------|----------------|
| `EmptyStore()` | Create store with 0 members | No |
| `SingleMemberStore()` | Create store with 1 member | No |
| `StoreWithCrew(members)` | Create store with specific members | Yes |
| `ClearStore(store)` | Remove all members (idempotent) | No |
| `PopulateStore(store, members)` | Add members to store | Yes |

### Clock Helpers

| Function | Purpose |
|----------|---------|
| `WithFixedClock(time)` | Fix time for deterministic tests, returns restore function |

## 💡 Best Practices

### DO ✅

- Use `QuickCrewMember()` when you don't care about specific values
- Use the builder when you need specific fields
- Use `WithFixedClock()` when testing time-sensitive logic
- Create fresh stores for each test (isolation)
- Defer the clock restore: `defer restore()`

### DON'T ❌

- Don't hardcode test data inline
- Don't reuse stores between unrelated tests
- Don't assert exact timestamps without fixing the clock
- Don't ignore errors from `StoreWithCrew()` or `PopulateStore()`

## 🔧 Examples

### Example 1: Simple Test with Quick Data

```go
func TestGetAllCrew(t *testing.T) {
    // Setup: Create store with some data
    members := testfactory.SampleCrewMembers(3)
    store, err := testfactory.StoreWithCrew(members)
    require.NoError(t, err)
    
    // Test: Get all crew
    result := store.GetAllCrew()
    
    // Assert: Should have exactly 3
    assert.Len(t, result, 3)
}
```

### Example 2: Test with Specific Data

```go
func TestDuplicateCommID(t *testing.T) {
    store := testfactory.EmptyStore()
    
    // Create first crew member
    member1 := testfactory.CrewMemberWithCommID("kirk@enterprise.com")
    _, err := store.CreateCrew(member1.Name, member1.CommID, member1.Rank, member1.Ship, member1.Sector)
    require.NoError(t, err)
    
    // Try to create duplicate
    member2 := testfactory.CrewMemberWithCommID("kirk@enterprise.com")
    _, err = store.CreateCrew(member2.Name, member2.CommID, member2.Rank, member2.Ship, member2.Sector)
    
    // Assert: Should fail
    assert.Error(t, err)
    assert.Contains(t, err.Error(), "already exists")
}
```

### Example 3: Deterministic Timestamp Testing

```go
func TestEnlistedDate(t *testing.T) {
    // Fix the clock
    fixedTime := time.Date(2025, 10, 4, 14, 30, 0, 0, time.UTC)
    restore := testfactory.WithFixedClock(fixedTime)
    defer restore()
    
    // Create member
    member := testfactory.QuickCrewMember()
    
    // Assert exact timestamp
    assert.Equal(t, fixedTime, member.Enlisted)
    assert.Equal(t, fixedTime, member.Updated)
}
```

## 🤔 FAQ

**Q: Why use factories instead of creating crew members directly?**  
A: Factories ensure unique IDs automatically, make tests more readable, and provide consistency across the test suite.

**Q: When should I use `QuickCrewMember()` vs the builder?**  
A: Use `QuickCrewMember()` when you don't care about specific values (most tests). Use the builder when you need to test specific field combinations.

**Q: Do I need to call `ClearStore()` before each test?**  
A: No! Create a fresh store for each test using `EmptyStore()`, `SingleMemberStore()`, or `StoreWithCrew()`. These helpers ensure isolation.

**Q: Why isn't the atomic counter reset between tests?**  
A: The counter ensures uniqueness within a test run. IDs like `test-47@...` are fine - what matters is they're unique. If you need specific IDs, use the builder with `WithCommID()`.

**Q: Can I use this with parallel tests (`t.Parallel()`)?**  
A: Yes! The atomic counter is thread-safe. Each test gets unique IDs even when running in parallel.

## 🔗 Related

- See `internal/handlers/testx/` for HTTP test helpers (different package!)
- See `tests/e2e/` for E2E test examples
- See `AI_NOTES.md` Section 5 for design decisions
