package api

import (
	"sync"
	"testing"
	"time"
)

func TestOccupancyStateTransitions(t *testing.T) {
	var state occupancyState

	occupied, startTime := state.Snapshot()
	if occupied || startTime != nil {
		t.Fatalf("expected initial state to be unoccupied with no start time, got occupied=%t startTime=%v", occupied, startTime)
	}

	start := time.Now()
	if got := state.SetOccupied(start); !got.Equal(start) {
		t.Fatalf("expected SetOccupied to return %v, got %v", start, got)
	}

	occupied, startTime = state.Snapshot()
	if !occupied || startTime == nil || !startTime.Equal(start) {
		t.Fatalf("expected occupied state with start %v, got occupied=%t startTime=%v", start, occupied, startTime)
	}

	if got := state.SetUnoccupied(); got == nil || !got.Equal(start) {
		t.Fatalf("expected SetUnoccupied to return %v, got %v", start, got)
	}

	occupied, startTime = state.Snapshot()
	if occupied || startTime != nil {
		t.Fatalf("expected unoccupied state with no start time, got occupied=%t startTime=%v", occupied, startTime)
	}

	if got := state.SetUnoccupied(); got != nil {
		t.Fatalf("expected second SetUnoccupied to return nil, got %v", got)
	}
}

func TestOccupancyStateSnapshotIsIndependent(t *testing.T) {
	var state occupancyState

	state.SetOccupied(time.Now())
	_, startTime := state.Snapshot()
	if startTime == nil {
		t.Fatal("expected a start time")
	}

	// Mutating the returned value must not affect the stored state.
	*startTime = startTime.Add(time.Hour)

	_, stored := state.Snapshot()
	if stored == nil || stored.Equal(*startTime) {
		t.Fatal("snapshot returned a pointer aliasing the stored start time")
	}
}

func TestOccupancyStateConcurrentAccess(t *testing.T) {
	var state occupancyState
	var wg sync.WaitGroup

	for i := 0; i < 100; i++ {
		wg.Add(3)
		go func() {
			defer wg.Done()
			state.SetOccupied(time.Now())
		}()
		go func() {
			defer wg.Done()
			state.SetUnoccupied()
		}()
		go func() {
			defer wg.Done()
			state.Snapshot()
		}()
	}

	wg.Wait()
}
