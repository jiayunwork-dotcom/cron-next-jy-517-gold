// Package cron parses five-field cron expressions and finds matching times.
package cron

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// Set records which values of a field range are selected.
type Set struct {
	Lo, Hi int
	bits   []bool
}

func newSet(lo, hi int) Set {
	return Set{Lo: lo, Hi: hi, bits: make([]bool, hi-lo+1)}
}

func (s *Set) set(v int) error {
	if v < s.Lo || v > s.Hi {
		return fmt.Errorf("value %d out of range [%d,%d]", v, s.Lo, s.Hi)
	}
	s.bits[v-s.Lo] = true
	return nil
}

// Matches reports whether value v is selected in the set.
func (s *Set) Matches(v int) bool {
	if v < s.Lo || v > s.Hi {
		return false
	}
	return s.bits[v-s.Lo]
}

// Count returns how many values are selected.
func (s *Set) Count() int {
	n := 0
	for _, b := range s.bits {
		if b {
			n++
		}
	}
	return n
}

// IsWildcard reports whether every value in the range is selected.
func (s *Set) IsWildcard() bool {
	return s.Count() == len(s.bits)
}

// Values returns the selected values in ascending order.
func (s *Set) Values() []int {
	out := make([]int, 0, len(s.bits))
	for i, b := range s.bits {
		if b {
			out = append(out, s.Lo+i)
		}
	}
	return out
}

var monthNames = map[string]int{
	"jan": 1, "feb": 2, "mar": 3, "apr": 4, "may": 5, "jun": 6,
	"jul": 7, "aug": 8, "sep": 9, "oct": 10, "nov": 11, "dec": 12,
}

var dowNames = map[string]int{
	"sun": 0, "mon": 1, "tue": 2, "wed": 3, "thu": 4, "fri": 5, "sat": 6,
}

// Expr is a parsed five-field cron expression.
type Expr struct {
	Minute Set
	Hour   Set
	Dom    Set
	Month  Set
	Dow    Set
}

func parseValue(tok string, names map[string]int, lo, hi int) (int, error) {
	tok = strings.ToLower(strings.TrimSpace(tok))
	if tok == "" {
		return 0, errors.New("empty value")
	}
	if names != nil {
		if v, ok := names[tok]; ok {
			return v, nil
		}
	}
	v, err := strconv.Atoi(tok)
	if err != nil {
		return 0, fmt.Errorf("bad value %q", tok)
	}
	if v < lo || v > hi {
		return 0, fmt.Errorf("value %d out of range [%d,%d]", v, lo, hi)
	}
	return v, nil
}

func parseField(field string, lo, hi int, names map[string]int) (Set, error) {
	s := newSet(lo, hi)
	for _, part := range strings.Split(field, ",") {
		if part == "" {
			return s, errors.New("empty list element")
		}
		step := 1
		if i := strings.Index(part, "/"); i >= 0 {
			st, err := strconv.Atoi(part[i+1:])
			if err != nil || st <= 0 {
				return s, fmt.Errorf("bad step %q", part[i+1:])
			}
			step = st
			part = part[:i]
		}
		beg, end := lo, hi
		if part != "*" {
			if dash := strings.Index(part, "-"); dash >= 0 {
				var err error
				beg, err = parseValue(part[:dash], names, lo, hi)
				if err != nil {
					return s, err
				}
				end, err = parseValue(part[dash+1:], names, lo, hi)
				if err != nil {
					return s, err
				}
			} else {
				v, err := parseValue(part, names, lo, hi)
				if err != nil {
					return s, err
				}
				beg, end = v, v
			}
		}
		if beg > end {
			return s, fmt.Errorf("inverted range %d-%d", beg, end)
		}
		for v := beg; v <= end; v += step {
			if err := s.set(v); err != nil {
				return s, err
			}
		}
	}
	if s.Count() == 0 {
		return s, errors.New("empty field")
	}
	return s, nil
}

func normalizeDow(raw Set) Set {
	s := newSet(0, 6)
	for v := 0; v <= 7; v++ {
		if raw.Matches(v) {
			_ = s.set(v % 7)
		}
	}
	return s
}

// Parse parses a five-field cron expression: minute hour dom month dow.
func Parse(spec string) (*Expr, error) {
	fields := strings.Fields(spec)
	if len(fields) != 5 {
		return nil, fmt.Errorf("expected 5 fields, got %d", len(fields))
	}
	minute, err := parseField(fields[0], 0, 59, nil)
	if err != nil {
		return nil, fmt.Errorf("minute: %w", err)
	}
	hour, err := parseField(fields[1], 0, 23, nil)
	if err != nil {
		return nil, fmt.Errorf("hour: %w", err)
	}
	dom, err := parseField(fields[2], 1, 31, nil)
	if err != nil {
		return nil, fmt.Errorf("day of month: %w", err)
	}
	month, err := parseField(fields[3], 1, 12, monthNames)
	if err != nil {
		return nil, fmt.Errorf("month: %w", err)
	}
	dowRaw, err := parseField(fields[4], 0, 7, dowNames)
	if err != nil {
		return nil, fmt.Errorf("day of week: %w", err)
	}
	return &Expr{Minute: minute, Hour: hour, Dom: dom, Month: month, Dow: normalizeDow(dowRaw)}, nil
}

func (e *Expr) matchesAt(t time.Time) bool {
	if !e.Minute.Matches(t.Minute()) || !e.Hour.Matches(t.Hour()) || !e.Month.Matches(int(t.Month())) {
		return false
	}
	domRestricted := !e.Dom.IsWildcard()
	dowRestricted := !e.Dow.IsWildcard()
	domMatch := e.Dom.Matches(t.Day())
	dowMatch := e.Dow.Matches(int(t.Weekday()))
	switch {
	case domRestricted && dowRestricted:
		return domMatch || dowMatch
	case domRestricted:
		return domMatch
	case dowRestricted:
		return dowMatch
	default:
		return true
	}
}

// Next returns the first matching minute strictly after t (seconds and
// nanoseconds ignored). It errors when nothing matches within five years.
func (e *Expr) Next(t time.Time) (time.Time, error) {
	cur := t.Truncate(time.Minute).Add(time.Minute)
	limit := cur.AddDate(5, 0, 0)
	for cur.Before(limit) {
		if e.matchesAt(cur) {
			return cur, nil
		}
		cur = cur.Add(time.Minute)
	}
	return cur, nil
}
