package main

import (
	"bytes"
	"io"
	"strings"
	"testing"
	"time"
)

func testLimiter(rate, burst int) (*Limiter, *time.Time) {
	current := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	lim := NewLimiter(rate, burst)
	lim.now = func() time.Time { return current }
	return lim, &current
}

func TestBurstCapacity(t *testing.T) {
	lim, _ := testLimiter(1, 2)
	if !lim.Allow("a") {
		t.Fatal("first request should pass")
	}
	if !lim.Allow("a") {
		t.Fatal("second request should pass")
	}
	if lim.Allow("a") {
		t.Fatal("third request should be rejected")
	}
	snap := lim.Snapshot()
	if snap.Allowed != 2 || snap.Rejected != 1 {
		t.Fatalf("unexpected totals: %+v", snap)
	}
}

func TestRefill(t *testing.T) {
	lim, current := testLimiter(2, 2)
	if !lim.Allow("a") || !lim.Allow("a") {
		t.Fatal("initial burst should pass")
	}
	if lim.Allow("a") {
		t.Fatal("bucket should be empty")
	}
	*current = (*current).Add(500 * time.Millisecond)
	if !lim.Allow("a") {
		t.Fatal("refill should permit one request")
	}
	snap := lim.Snapshot()
	if snap.Keys["a"].Allowed != 3 || snap.Keys["a"].Rejected != 1 {
		t.Fatalf("unexpected key totals: %+v", snap.Keys["a"])
	}
}

func TestIndependentKeys(t *testing.T) {
	lim, _ := testLimiter(1, 1)
	if !lim.Allow("a") {
		t.Fatal("key a should pass")
	}
	if !lim.Allow("b") {
		t.Fatal("key b should pass")
	}
	if lim.Allow("a") {
		t.Fatal("key a should be empty")
	}
	snap := lim.Snapshot()
	if len(snap.Keys) != 2 {
		t.Fatalf("expected two keys, got %d", len(snap.Keys))
	}
}

func TestRunJSON(t *testing.T) {
	var out bytes.Buffer
	input := strings.NewReader("a\na\nb\n")
	err := run([]string{"--rate", "1", "--burst", "1", "--json"}, input, &out, io.Discard)
	if err != nil {
		t.Fatalf("run returned error: %v", err)
	}
	if !strings.Contains(out.String(), `"rejected": 1`) {
		t.Fatalf("missing rejected count in output: %s", out.String())
	}
}

func TestParseConfigRejectsZero(t *testing.T) {
	if _, err := parseConfig([]string{"--rate", "0", "--burst", "1"}, io.Discard); err == nil {
		t.Fatal("zero rate should be rejected")
	}
}
