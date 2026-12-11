package main

import (
	"testing"
	"time"
)

func TestRefillDoesNotExceedBurst(t *testing.T) {
	now := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	lim := NewLimiter(10, 2)
	lim.now = func() time.Time { return now }
	if !lim.Allow("k") || !lim.Allow("k") {
		t.Fatal("initial burst should pass")
	}
	if lim.Allow("k") {
		t.Fatal("bucket should be empty")
	}
	now = now.Add(10 * time.Second)
	if !lim.Allow("k") || !lim.Allow("k") {
		t.Fatal("refill should stop at burst")
	}
	if lim.Allow("k") {
		t.Fatal("refill must not exceed burst")
	}
	snap := lim.Snapshot()
	if snap.Keys["k"].Allowed != 4 || snap.Keys["k"].Rejected != 2 {
		t.Fatalf("unexpected totals: %+v", snap.Keys["k"])
	}
}
