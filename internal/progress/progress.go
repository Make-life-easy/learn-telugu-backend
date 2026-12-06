// Package progress builds the learner's progress summary for the app's Progress tab and Profile badges.
package progress

import (
	"context"
	"errors"
	"fmt"
	"math"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Make-life-easy/learn-telugu-backend/internal/course"
	"github.com/Make-life-easy/learn-telugu-backend/internal/streak"
)

// MaxWordsToRevise caps the "Words to revise" list (ADR-001: up to 5 weak words).
const MaxWordsToRevise = 5

const dateLayout = "2006-01-02"
const monthLayout = "2006-01"

type Streak struct {
	Current        int  `json:"current"` // what to show today: 0 once the streak is broken
	Longest        int  `json:"longest"`
	CompletedToday bool `json:"completedToday"`
}

type WordToRevise struct {
	WordID    int64  `json:"wordId"`
	Telugu    string `json:"telugu"`
	Romanised string `json:"romanised"`
	Meaning   string `json:"meaning"` // Hindi in Hindi mode, otherwise English
	Mistakes  int    `json:"mistakes"`
}

// Summary is the body of GET /v1/progress.
type Summary struct {
	CurrentDay    int            `json:"currentDay"` // the lesson day the learner is on: completed + 1
	Level         int            `json:"level"`
	Today         string         `json:"today"` // the learner's local date, YYYY-MM-DD
	Streak        Streak         `json:"streak"`
	WordsLearned  int            `json:"wordsLearned"`  // words in completed lessons
	AverageScore  *int           `json:"averageScore"`  // percent over post-tests; null before the first one
	Month         string         `json:"month"`         // YYYY-MM the calendar shows
	CompletedDays []string       `json:"completedDays"` // dates in Month with a completed lesson
	WordsToRevise []WordToRevise `json:"wordsToRevise"`
}

// ParseMonth reads "YYYY-MM". Empty means the month that contains today.
func ParseMonth(s string, today time.Time) (time.Time, error) {
	if s == "" {
		return time.Date(today.Year(), today.Month(), 1, 0, 0, 0, 0, time.UTC), nil
	}
	return time.Parse(monthLayout, s)
}

type Repo struct{ pool *pgxpool.Pool }

func NewRepo(pool *pgxpool.Pool) *Repo { return &Repo{pool: pool} }

// Summary reads everything for one learner. today must be the learner's local date (streak.LocalDate).
func (r *Repo) Summary(ctx context.Context, userID, languageMode string, today, month time.Time) (Summary, error) {
	s := Summary{
		Today:         today.Format(dateLayout),
		Month:         month.Format(monthLayout),
		CompletedDays: []string{},
		WordsToRevise: []WordToRevise{},
	}

	var completed int
	err := r.pool.QueryRow(ctx, `
		SELECT
		  (SELECT count(*) FROM lesson_progress WHERE user_id = $1::uuid AND status = 'completed'),
		  (SELECT count(*) FROM words w JOIN lesson_progress lp ON lp.lesson_id = w.lesson_id
		     WHERE lp.user_id = $1::uuid AND lp.status = 'completed')`, userID).
		Scan(&completed, &s.WordsLearned)
	if err != nil {
		return Summary{}, fmt.Errorf("counts: %w", err)
	}
	s.CurrentDay = min(completed+1, course.Days)
	s.Level = course.LevelForDay(s.CurrentDay)

	var score, total *int64
	if err := r.pool.QueryRow(ctx, `
		SELECT sum(score), sum(total) FROM attempts WHERE user_id = $1::uuid AND kind = 'post'`, userID).
		Scan(&score, &total); err != nil {
		return Summary{}, fmt.Errorf("average score: %w", err)
	}
	if score != nil && total != nil && *total > 0 {
		avg := int(math.Round(100 * float64(*score) / float64(*total)))
		s.AverageScore = &avg
	}

	st, err := r.streakState(ctx, userID)
	if err != nil {
		return Summary{}, err
	}
	view := streak.View(st, today)
	s.Streak = Streak{Current: view.Current, Longest: st.Longest, CompletedToday: view.CompletedToday}

	if s.CompletedDays, err = r.completedDays(ctx, userID, month); err != nil {
		return Summary{}, err
	}
	if s.WordsToRevise, err = r.wordsToRevise(ctx, userID, languageMode); err != nil {
		return Summary{}, err
	}
	return s, nil
}

func (r *Repo) streakState(ctx context.Context, userID string) (streak.State, error) {
	st := streak.New()
	var last *time.Time
	err := r.pool.QueryRow(ctx, `
		SELECT current, longest, free_skip_available, last_active_on FROM streaks WHERE user_id = $1::uuid`, userID).
		Scan(&st.Current, &st.Longest, &st.FreeSkipAvailable, &last)
	if errors.Is(err, pgx.ErrNoRows) {
		return st, nil
	}
	if err != nil {
		return streak.State{}, fmt.Errorf("streak: %w", err)
	}
	if last != nil {
		d := time.Date(last.Year(), last.Month(), last.Day(), 0, 0, 0, 0, time.UTC)
		st.LastActiveOn = &d
	}
	return st, nil
}

func (r *Repo) completedDays(ctx context.Context, userID string, month time.Time) ([]string, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT DISTINCT completed_on FROM lesson_progress
		WHERE user_id = $1::uuid AND status = 'completed' AND completed_on >= $2 AND completed_on < $3
		ORDER BY completed_on`, userID, month, month.AddDate(0, 1, 0))
	if err != nil {
		return nil, fmt.Errorf("completed days: %w", err)
	}
	days, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (string, error) {
		var d time.Time
		err := row.Scan(&d)
		return d.Format(dateLayout), err
	})
	if err != nil {
		return nil, fmt.Errorf("completed days: %w", err)
	}
	return days, nil
}

func (r *Repo) wordsToRevise(ctx context.Context, userID, languageMode string) ([]WordToRevise, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT w.id, w.telugu, w.romanised, CASE WHEN $2 = 'hindi' THEN w.hindi ELSE w.english END, wm.mistakes
		FROM word_mastery wm JOIN words w ON w.id = wm.word_id
		WHERE wm.user_id = $1::uuid AND wm.mistakes > 0
		ORDER BY wm.mistakes DESC, w.id
		LIMIT $3`, userID, languageMode, MaxWordsToRevise)
	if err != nil {
		return nil, fmt.Errorf("words to revise: %w", err)
	}
	words, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (WordToRevise, error) {
		var w WordToRevise
		err := row.Scan(&w.WordID, &w.Telugu, &w.Romanised, &w.Meaning, &w.Mistakes)
		return w, err
	})
	if err != nil {
		return nil, fmt.Errorf("words to revise: %w", err)
	}
	return words, nil
}
