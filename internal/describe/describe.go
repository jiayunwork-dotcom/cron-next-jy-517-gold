// Package describe renders cron expressions as plain English summaries.
package describe

import (
	"fmt"
	"strconv"
	"strings"

	"cron-next/internal/cron"
)

var monthWords = map[int]string{
	1: "January", 2: "February", 3: "March", 4: "April", 5: "May", 6: "June",
	7: "July", 8: "August", 9: "September", 10: "October", 11: "November", 12: "December",
}

var dowWords = map[int]string{
	0: "Sunday", 1: "Monday", 2: "Tuesday", 3: "Wednesday",
	4: "Thursday", 5: "Friday", 6: "Saturday",
}

func joinValues(vals []int, words map[int]string) string {
	parts := make([]string, 0, len(vals))
	for _, v := range vals {
		if words != nil {
			parts = append(parts, words[v])
		} else {
			parts = append(parts, strconv.Itoa(v))
		}
	}
	if len(parts) <= 1 {
		if len(parts) == 0 {
			return ""
		}
		return parts[0]
	}
	return strings.Join(parts[:len(parts)-1], ", ") + " and " + parts[len(parts)-1]
}

// Describe returns a human readable summary of a five-field cron spec.
func Describe(spec string) (string, error) {
	e, err := cron.Parse(spec)
	if err != nil {
		return "", err
	}

	if e.Minute.IsWildcard() && e.Hour.IsWildcard() && e.Dom.IsWildcard() &&
		e.Month.IsWildcard() && e.Dow.IsWildcard() {
		return "Every minute", nil
	}

	parts := []string{"Runs"}

	// Time part.
	switch {
	case e.Hour.IsWildcard() && e.Minute.IsWildcard():
		// every minute; nothing to add.
	case e.Hour.IsWildcard():
		parts = append(parts, fmt.Sprintf("at minute %s past every hour", joinValues(e.Minute.Values(), nil)))
	case e.Minute.IsWildcard():
		parts = append(parts, fmt.Sprintf("at minute 0 of hour(s) %s", joinValues(e.Hour.Values(), nil)))
	default:
		var times []string
		for _, h := range e.Hour.Values() {
			for _, m := range e.Minute.Values() {
				times = append(times, fmt.Sprintf("%02d:%02d", h, m))
			}
		}
		parts = append(parts, "at "+joinStrings(times))
	}

	// Day part.
	domRestricted := !e.Dom.IsWildcard()
	dowRestricted := !e.Dow.IsWildcard()
	switch {
	case domRestricted && dowRestricted:
		parts = append(parts, fmt.Sprintf("on day %s of the month or on %s",
			joinValues(e.Dom.Values(), nil), joinValues(e.Dow.Values(), dowWords)))
	case domRestricted:
		parts = append(parts, fmt.Sprintf("on day %s of the month", joinValues(e.Dom.Values(), nil)))
	case dowRestricted:
		parts = append(parts, fmt.Sprintf("on %s", joinValues(e.Dow.Values(), dowWords)))
	default:
		parts = append(parts, "every day")
	}

	// Month part.
	if !e.Month.IsWildcard() {
		parts = append(parts, fmt.Sprintf("in %s", joinValues(e.Month.Values(), monthWords)))
	}

	return strings.Join(parts, " "), nil
}

func joinStrings(items []string) string {
	if len(items) == 0 {
		return ""
	}
	if len(items) == 1 {
		return items[0]
	}
	return strings.Join(items[:len(items)-1], ", ") + " and " + items[len(items)-1]
}
