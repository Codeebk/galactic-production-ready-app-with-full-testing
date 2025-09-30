package models

import "time"

// Clock provides a way to get the current time, allowing for test mocking
type Clock interface {
	Now() time.Time
}

// RealClock uses the system time for operations requiring current time
type RealClock struct{}

// Now returns the current time from the system clock
func (r *RealClock) Now() time.Time {
	return time.Now()
}

// DefaultClock is the application's default clock implementation
var DefaultClock Clock = &RealClock{}