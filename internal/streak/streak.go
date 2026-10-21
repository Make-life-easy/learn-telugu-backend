// Package streak holds the daily streak rules. It is pure: no database, no
// clock. Callers pass the user's local date, from LocalDate.
//
// Rules (PRD, owner decisions):
//   - A day counts only when pre-test, lesson and post-test are all done
//     (the caller checks that before calling Complete).
//   - One free skip, ever. It covers exactly one missed day between two
//     completed days and keeps the streak.
//   - Two or more missed days in a row reset the streak to 0. The free skip
//     is not spent in that case, because it could not save the streak.
//   - After any missed day, the next session adds one extra test.
package streak

import "time"

// State is what the streaks table stores per user.
type State struct {
	Current           int
	Longest           int
	FreeSkipAvailable bool
	LastActiveOn      *time.Time // last completed local date; nil before day 1
}

// New is the state of a user who has not completed any day yet.
func New() State { return State{FreeSkipAvailable: true} }

// LocalDate is the user's calendar date at instant now, as a UTC-midnight
// time so that dates compare and subtract cleanly.
func LocalDate(now time.Time, loc *time.Location) time.Time {
	y, m, d := now.In(loc).Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

// missedDays is the number of whole days between the last completed day and
// today, not counting either. Negative or zero means nothing was missed.
func missedDays(s State, today time.Time) int {
	if s.LastActiveOn == nil {
		return 0
	}
	return daysBetween(*s.LastActiveOn, today) - 1
}

func daysBetween(a, b time.Time) int {
	return int(b.Sub(a).Hours() / 24)
}

// Status is the streak as the app should show it on a given day, before the
// learner completes that day.
type Status struct {
	Current        int  // streak to display today
	CompletedToday bool // today's three steps are already done
	NeedsExtraTest bool // a day was missed since the last completed day
	SkipWillBeUsed bool // completing today will spend the free skip
}

// View returns the streak to show on today without changing state.
func View(s State, today time.Time) Status {
	if s.LastActiveOn != nil && !today.After(*s.LastActiveOn) {
		return Status{Current: s.Current, CompletedToday: true}
	}
	switch missed := missedDays(s, today); {
	case missed <= 0:
		return Status{Current: s.Current}
	case missed == 1 && s.FreeSkipAvailable:
		return Status{Current: s.Current, NeedsExtraTest: true, SkipWillBeUsed: true}
	default:
		return Status{Current: 0, NeedsExtraTest: true}
	}
}

// Complete applies a finished day. Completing the same day twice, or a date
// before the last completed one (time zone change), changes nothing.
func Complete(s State, today time.Time) State {
	if s.LastActiveOn != nil && !today.After(*s.LastActiveOn) {
		return s
	}
	switch missed := missedDays(s, today); {
	case missed <= 0:
		s.Current++
	case missed == 1 && s.FreeSkipAvailable:
		s.FreeSkipAvailable = false
		s.Current++
	default:
		s.Current = 1
	}
	if s.Current > s.Longest {
		s.Longest = s.Current
	}
	d := today
	s.LastActiveOn = &d
	return s
}
