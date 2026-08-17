package cron

import (
	"testing"
	"time"
)

func TestParseValidFields(t *testing.T) {
	e, err := Parse("*/15 0-20/2 1 jan-mar,7 0")
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if got := e.Minute.Values(); len(got) != 4 || got[0] != 0 || got[3] != 45 {
		t.Errorf("minute values = %v, want [0 15 30 45]", got)
	}
	if !e.Hour.Matches(0) || !e.Hour.Matches(20) || e.Hour.Matches(21) || e.Hour.Matches(3) {
		t.Errorf("hour set wrong: %v", e.Hour.Values())
	}
	if !e.Dom.Matches(1) || e.Dom.Matches(2) {
		t.Errorf("dom set wrong: %v", e.Dom.Values())
	}
	if !e.Month.Matches(1) || !e.Month.Matches(3) || !e.Month.Matches(7) || e.Month.Matches(4) {
		t.Errorf("month set wrong: %v", e.Month.Values())
	}
	if !e.Dow.Matches(0) || e.Dow.Matches(1) || e.Dow.Matches(7) {
		t.Errorf("dow set wrong: %v", e.Dow.Values())
	}
}

func TestParseInvalidSpecs(t *testing.T) {
	bad := []string{
		"",
		"* * * *",
		"* * * * * *",
		"60 * * * *",
		"* 24 * * *",
		"* * 0 * *",
		"* * 32 * *",
		"* * * 13 *",
		"* * * * 8",
		"a * * * *",
		"*/0 * * * *",
		"5-1 * * * *",
		"* * * * fri-tue",
		"1,,2 * * * *",
		"* * 1-31/0 * *",
	}
	for _, spec := range bad {
		if _, err := Parse(spec); err == nil {
			t.Errorf("Parse(%q) expected error, got nil", spec)
		}
	}
}

func TestNextMinuteStep(t *testing.T) {
	e, err := Parse("*/15 * * * *")
	if err != nil {
		t.Fatal(err)
	}
	got, err := e.Next(time.Date(2026, 8, 17, 10, 7, 30, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	want := time.Date(2026, 8, 17, 10, 15, 0, 0, time.UTC)
	if !got.Equal(want) {
		t.Errorf("Next = %v, want %v", got, want)
	}
}

func TestNextWeekdayDaily(t *testing.T) {
	e, err := Parse("0 9 * * 1-5")
	if err != nil {
		t.Fatal(err)
	}
	// 2026-08-14 is a Friday, 10:00 already past 09:00.
	got, err := e.Next(time.Date(2026, 8, 14, 10, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	want := time.Date(2026, 8, 17, 9, 0, 0, 0, time.UTC) // next Monday
	if !got.Equal(want) {
		t.Errorf("Next = %v, want %v", got, want)
	}
}

func TestNextMonthBoundary(t *testing.T) {
	e, err := Parse("0 0 1 * *")
	if err != nil {
		t.Fatal(err)
	}
	got, err := e.Next(time.Date(2026, 1, 31, 23, 59, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	want := time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC)
	if !got.Equal(want) {
		t.Errorf("Next = %v, want %v", got, want)
	}
}

func TestNextDomDowEither(t *testing.T) {
	// Both restricted: matches dom==13 OR Friday.
	e, err := Parse("0 12 13 * 5")
	if err != nil {
		t.Fatal(err)
	}
	// Both restricted: matches dom==13 OR Friday. From Friday 2026-08-14 at
	// 13:00 (after that day's noon run) the next match is Friday 8/21 12:00,
	// well before the 13th of September.
	got, err := e.Next(time.Date(2026, 8, 14, 13, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	want := time.Date(2026, 8, 21, 12, 0, 0, 0, time.UTC)
	if !got.Equal(want) {
		t.Errorf("Next = %v, want %v", got, want)
	}
}

func TestNextNoMatch(t *testing.T) {
	// February 30th never exists.
	if _, err := Parse("0 0 30 2 *"); err != nil {
		t.Fatalf("Parse: %v", err)
	}
	e, _ := Parse("0 0 30 2 *")
	if _, err := e.Next(time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)); err == nil {
		t.Error("expected error for impossible date")
	}
}

func TestNextExactBoundaryExclusive(t *testing.T) {
	e, err := Parse("5 * * * *")
	if err != nil {
		t.Fatal(err)
	}
	got, err := e.Next(time.Date(2026, 8, 17, 10, 5, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	if !got.Equal(time.Date(2026, 8, 17, 11, 5, 0, 0, time.UTC)) {
		t.Errorf("Next must be strictly after t, got %v", got)
	}
}
