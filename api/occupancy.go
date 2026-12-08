package api

import (
	"sync"
	"time"
)

// occupancyState tracks the current bathroom state. Every handler shares the
// same instance, so all reads and writes go through the mutex.
type occupancyState struct {
	mu              sync.RWMutex
	occupied        bool
	occupiedStartAt *time.Time
}

// Snapshot returns a consistent view of the current state. The returned start
// time is a copy, so callers cannot mutate the shared value.
func (s *occupancyState) Snapshot() (bool, *time.Time) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var startAt *time.Time
	if s.occupiedStartAt != nil {
		start := *s.occupiedStartAt
		startAt = &start
	}

	return s.occupied, startAt
}

// SetOccupied marks the bathroom occupied and records the start of the visit.
// It returns the recorded start time.
func (s *occupancyState) SetOccupied(at time.Time) time.Time {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.occupied = true
	start := at
	s.occupiedStartAt = &start

	return start
}

// SetUnoccupied marks the bathroom unoccupied and returns the start time of
// the visit that just ended, or nil if no visit was in progress.
func (s *occupancyState) SetUnoccupied() *time.Time {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.occupied = false
	start := s.occupiedStartAt
	s.occupiedStartAt = nil

	return start
}
