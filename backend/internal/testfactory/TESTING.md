# Test Factory Package

Test data builders and helpers for deterministic, isolated Go tests.

## Quick Start

```go
import "my-app/internal/testfactory"

// Create crew member with defaults + unique ID
member := testfactory.QuickCrewMember()

// Create crew member with specific comm_id
member := testfactory.CrewMemberWithCommID("kirk@starfleet.space")

// Build custom crew member
member := testfactory.NewCrewMemberBuilder().
    WithName("Captain Kirk").
    WithRank("Captain").
    WithShip("USS Enterprise").
    Build()

// Create test stores
store := testfactory.EmptyStore()
store := testfactory.SingleMemberStore()
store, _ := testfactory.StoreWithCrew([]models.CrewMember{member1, member2})
```

## Key Components

### CrewMemberBuilder (Builder Pattern)
- **Fluent API** for building test crew members
- **Automatic unique IDs** via counter (test-1@, test-2@, etc.)
- **Deterministic timestamps** when using WithFixedClock()
- **Customizable fields** via With* methods

### Store Helpers
- `EmptyStore()` - Clean store with no members
- `SingleMemberStore()` - Store with one crew member
- `StoreWithCrew(members)` - Store pre-populated with specific crew
- `ClearStore(store)` - Remove all members from store
- `PopulateStore(store, count)` - Add N random members to store

### Test Isolation Utilities
- `WithFixedClock(t, fixedTime, testFunc)` - Run test with frozen time
- `QuickCrewMember()` - Get valid crew member instantly
- `SampleCrewMembers(count)` - Generate N diverse crew members

## Why Use This?

✅ **Deterministic** - Same input = same output (no random UUIDs in tests)  
✅ **Isolated** - Each test gets fresh data, no leakage between tests  
✅ **DRY** - Build crew members without repetitive setup code  
✅ **Readable** - `QuickCrewMember()` is clearer than copying 5 lines everywhere  
✅ **Fast** - Pre-built helpers = faster test writing

## Examples

### Test with Unique Crew Members
```go
func TestSomething(t *testing.T) {
    // Each test run gets unique comm_ids (test-1@, test-2@)
    member1 := testfactory.QuickCrewMember()
    member2 := testfactory.QuickCrewMember()
    // No collisions, tests can run in parallel
}
```

### Test with Deterministic Time
```go
func TestTimestamps(t *testing.T) {
    fixedTime := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
    
    testfactory.WithFixedClock(t, fixedTime, func() {
        member := testfactory.QuickCrewMember()
        assert.Equal(t, fixedTime, member.CreatedAt)
    })
}
```

### Test with Pre-Populated Store
```go
func TestListCrew(t *testing.T) {
    members := testfactory.SampleCrewMembers(5)
    store, _ := testfactory.StoreWithCrew(members)
    
    result := store.GetAllCrew()
    assert.Len(t, result, 5)
}
```

## HTTP Test Helpers

- `MakeJSONRequest(method, url, body)` - Create HTTP request with JSON body
- `AssertJSONResponse(t, recorder, expectedStatus, target)` - Validate JSON response

See `/docs/adr/0001-test-strategy-and-systems-thinking.md` for the overall test strategy and philosophy.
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
