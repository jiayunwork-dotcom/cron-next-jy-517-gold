package schedule

import (
	"testing"
	"time"
)

func TestRunsSequence(t *testing.T) {
	runs, err := Runs("*/20 * * * *", time.Date(2026, 8, 17, 9, 5, 0, 0, time.UTC), 3)
	if err != nil {
		t.Fatal(err)
	}
	want := []time.Time{
		time.Date(2026, 8, 17, 9, 20, 0, 0, time.UTC),
		time.Date(2026, 8, 17, 9, 40, 0, 0, time.UTC),
		time.Date(2026, 8, 17, 10, 0, 0, 0, time.UTC),
	}
	if len(runs) != 3 {
		t.Fatalf("got %d runs, want 3", len(runs))
	}
	for i := range want {
		if !runs[i].Equal(want[i]) {
			t.Errorf("run[%d] = %v, want %v", i, runs[i], want[i])
		}
	}
}

func TestRunsRejectsBadInput(t *testing.T) {
	from := time.Date(2026, 8, 17, 0, 0, 0, 0, time.UTC)
	if _, err := Runs("* * * *", from, 3); err == nil {
		t.Error("expected error for malformed spec")
	}
	if _, err := Runs("* * * * *", from, 0); err == nil {
		t.Error("expected error for n=0")
	}
	if _, err := Runs("* * * * *", from, -2); err == nil {
		t.Error("expected error for negative n")
	}
}

func TestOccursWithin(t *testing.T) {
	start := time.Date(2026, 8, 17, 0, 0, 0, 0, time.UTC)
	end := time.Date(2026, 8, 17, 23, 59, 0, 0, time.UTC)

	hit, err := OccursWithin("0 9 * * 1", start, end) // Monday
	if err != nil {
		t.Fatal(err)
	}
	if !hit {
		t.Error("expected a run on Monday 2026-08-17")
	}

	miss, err := OccursWithin("0 9 * * 6", start, end) // Saturday
	if err != nil {
		t.Fatal(err)
	}
	if miss {
		t.Error("no Saturday run expected inside window")
	}
	if _, err := OccursWithin("* * * * *", end, start); err == nil {
		t.Error("expected error when end before start")
	}
}

func TestGap(t *testing.T) {
	g, err := Gap("0 */6 * * *", time.Date(2026, 8, 17, 1, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	if g != 6*time.Hour {
		t.Errorf("Gap = %v, want 6h", g)
	}
}
