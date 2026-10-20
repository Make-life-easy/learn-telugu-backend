package streak

import (
	"testing"
	"time"
)

func day(n int) time.Time { return time.Date(2026, 10, 1, 0, 0, 0, 0, time.UTC).AddDate(0, 0, n-1) }

func last(n int) *time.Time { d := day(n); return &d }

func TestComplete(t *testing.T) {
	tests := []struct {
		name  string
		start State
		today time.Time
		want  State
	}{
		{
			name:  "first day ever",
			start: New(),
			today: day(1),
			want:  State{Current: 1, Longest: 1, FreeSkipAvailable: true, LastActiveOn: last(1)},
		},
		{
			name:  "next day continues",
			start: State{Current: 3, Longest: 3, FreeSkipAvailable: true, LastActiveOn: last(3)},
			today: day(4),
			want:  State{Current: 4, Longest: 4, FreeSkipAvailable: true, LastActiveOn: last(4)},
		},
		{
			name:  "same day twice is a no-op",
			start: State{Current: 3, Longest: 5, FreeSkipAvailable: true, LastActiveOn: last(3)},
			today: day(3),
			want:  State{Current: 3, Longest: 5, FreeSkipAvailable: true, LastActiveOn: last(3)},
		},
		{
			name:  "earlier date after time zone change is a no-op",
			start: State{Current: 3, Longest: 3, FreeSkipAvailable: true, LastActiveOn: last(3)},
			today: day(2),
			want:  State{Current: 3, Longest: 3, FreeSkipAvailable: true, LastActiveOn: last(3)},
		},
		{
			name:  "one missed day uses the free skip and keeps the streak",
			start: State{Current: 3, Longest: 3, FreeSkipAvailable: true, LastActiveOn: last(3)},
			today: day(5),
			want:  State{Current: 4, Longest: 4, FreeSkipAvailable: false, LastActiveOn: last(5)},
		},
		{
			name:  "one missed day after the free skip is used resets",
			start: State{Current: 6, Longest: 6, FreeSkipAvailable: false, LastActiveOn: last(10)},
			today: day(12),
			want:  State{Current: 1, Longest: 6, FreeSkipAvailable: false, LastActiveOn: last(12)},
		},
		{
			name:  "two missed days reset and keep the unused free skip",
			start: State{Current: 6, Longest: 6, FreeSkipAvailable: true, LastActiveOn: last(10)},
			today: day(13),
			want:  State{Current: 1, Longest: 6, FreeSkipAvailable: true, LastActiveOn: last(13)},
		},
		{
			name:  "long break resets",
			start: State{Current: 20, Longest: 20, FreeSkipAvailable: false, LastActiveOn: last(20)},
			today: day(60),
			want:  State{Current: 1, Longest: 20, FreeSkipAvailable: false, LastActiveOn: last(60)},
		},
		{
			name:  "longest is kept when current is lower",
			start: State{Current: 2, Longest: 9, FreeSkipAvailable: false, LastActiveOn: last(30)},
			today: day(31),
			want:  State{Current: 3, Longest: 9, FreeSkipAvailable: false, LastActiveOn: last(31)},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assertState(t, Complete(tt.start, tt.today), tt.want)
		})
	}
}

func TestView(t *testing.T) {
	tests := []struct {
		name  string
		start State
		today time.Time
		want  Status
	}{
		{name: "new user", start: New(), today: day(1), want: Status{}},
		{
			name:  "completed today",
			start: State{Current: 4, FreeSkipAvailable: true, LastActiveOn: last(4)},
			today: day(4),
			want:  Status{Current: 4, CompletedToday: true},
		},
		{
			name:  "due today, nothing missed",
			start: State{Current: 4, FreeSkipAvailable: true, LastActiveOn: last(4)},
			today: day(5),
			want:  Status{Current: 4},
		},
		{
			name:  "one missed day with free skip: streak shown, extra test",
			start: State{Current: 4, FreeSkipAvailable: true, LastActiveOn: last(4)},
			today: day(6),
			want:  Status{Current: 4, NeedsExtraTest: true, SkipWillBeUsed: true},
		},
		{
			name:  "one missed day, skip used: streak broken, extra test",
			start: State{Current: 4, FreeSkipAvailable: false, LastActiveOn: last(4)},
			today: day(6),
			want:  Status{Current: 0, NeedsExtraTest: true},
		},
		{
			name:  "two missed days: streak broken, extra test",
			start: State{Current: 4, FreeSkipAvailable: true, LastActiveOn: last(4)},
			today: day(7),
			want:  Status{Current: 0, NeedsExtraTest: true},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := View(tt.start, tt.today); got != tt.want {
				t.Fatalf("got %+v, want %+v", got, tt.want)
			}
		})
	}
}

// View and Complete must agree: what View promises is what Complete does.
func TestViewMatchesComplete(t *testing.T) {
	for _, skip := range []bool{true, false} {
		for gap := 1; gap <= 5; gap++ {
			s := State{Current: 5, Longest: 5, FreeSkipAvailable: skip, LastActiveOn: last(10)}
			today := day(10 + gap)
			v, next := View(s, today), Complete(s, today)
			if next.Current != v.Current+1 {
				t.Errorf("skip=%v gap=%d: view %d then complete %d", skip, gap, v.Current, next.Current)
			}
			if v.SkipWillBeUsed != (s.FreeSkipAvailable && !next.FreeSkipAvailable) {
				t.Errorf("skip=%v gap=%d: SkipWillBeUsed=%v but skip went %v->%v",
					skip, gap, v.SkipWillBeUsed, s.FreeSkipAvailable, next.FreeSkipAvailable)
			}
		}
	}
}

func TestLocalDate(t *testing.T) {
	kolkata, err := time.LoadLocation("Asia/Kolkata")
	if err != nil {
		t.Fatal(err)
	}
	// 20:00 UTC is 01:30 next day in India.
	now := time.Date(2026, 10, 19, 20, 0, 0, 0, time.UTC)
	if got, want := LocalDate(now, kolkata), time.Date(2026, 10, 20, 0, 0, 0, 0, time.UTC); !got.Equal(want) {
		t.Fatalf("Kolkata: got %v, want %v", got, want)
	}
	if got, want := LocalDate(now, time.UTC), time.Date(2026, 10, 19, 0, 0, 0, 0, time.UTC); !got.Equal(want) {
		t.Fatalf("UTC: got %v, want %v", got, want)
	}
}

func assertState(t *testing.T, got, want State) {
	t.Helper()
	sameDate := (got.LastActiveOn == nil) == (want.LastActiveOn == nil) &&
		(got.LastActiveOn == nil || got.LastActiveOn.Equal(*want.LastActiveOn))
	if got.Current != want.Current || got.Longest != want.Longest ||
		got.FreeSkipAvailable != want.FreeSkipAvailable || !sameDate {
		t.Fatalf("got %+v (last %v), want %+v (last %v)", got, got.LastActiveOn, want, want.LastActiveOn)
	}
}
