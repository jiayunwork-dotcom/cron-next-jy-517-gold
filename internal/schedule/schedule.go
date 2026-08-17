// Package schedule expands cron expressions into run series and answers
// window queries.
package schedule

import (
	"fmt"
	"time"

	"cron-next/internal/cron"
)

// Runs returns the next n matching times strictly after from, in order.
func Runs(spec string, from time.Time, n int) ([]time.Time, error) {
	if n <= 0 {
		return nil, fmt.Errorf("n must be positive, got %d", n)
	}
	expr, err := cron.Parse(spec)
	if err != nil {
		return nil, err
	}
	out := make([]time.Time, 0, n)
	cur := from
	for len(out) < n {
		nxt, err := expr.Next(cur)
		if err != nil {
			return nil, err
		}
		out = append(out, nxt)
		cur = nxt
	}
	return out, nil
}

// OccursWithin reports whether any run of spec falls in [start, end].
func OccursWithin(spec string, start, end time.Time) (bool, error) {
	if end.Before(start) {
		return false, fmt.Errorf("end %v before start %v", end, start)
	}
	expr, err := cron.Parse(spec)
	if err != nil {
		return false, err
	}
	nxt, err := expr.Next(start.Add(-time.Minute))
	if err != nil {
		return false, err
	}
	return !nxt.After(end), nil
}

// Gap returns the duration between the first and second run after from.
func Gap(spec string, from time.Time) (time.Duration, error) {
	runs, err := Runs(spec, from, 2)
	if err != nil {
		return 0, err
	}
	return runs[1].Sub(runs[0]), nil
}
