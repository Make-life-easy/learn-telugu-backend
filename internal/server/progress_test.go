package server

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Make-life-easy/learn-telugu-backend/internal/auth"
	"github.com/Make-life-easy/learn-telugu-backend/internal/dbtest"
	"github.com/Make-life-easy/learn-telugu-backend/internal/progress"
	"github.com/Make-life-easy/learn-telugu-backend/internal/streak"
)

func getProgress(t *testing.T, h http.Handler, query string) (int, progress.Summary) {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, "/v1/progress"+query, nil)
	req.Header.Set("Authorization", "Bearer dev:asha")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	var s progress.Summary
	_ = json.Unmarshal(rec.Body.Bytes(), &s)
	return rec.Code, s
}

// kolkataToday is the default user's local date (users.time_zone defaults to Asia/Kolkata).
func kolkataToday(t *testing.T) time.Time {
	loc, err := time.LoadLocation("Asia/Kolkata")
	if err != nil {
		t.Fatal(err)
	}
	return streak.LocalDate(time.Now(), loc)
}

func TestProgressNewUserIsEmpty(t *testing.T) {
	h := New(Deps{Pool: dbtest.New(t), Verifier: auth.DevVerifier{}})
	call(t, h, http.MethodPost, "/v1/auth/session", "")

	code, s := getProgress(t, h, "")
	today := kolkataToday(t)
	if code != http.StatusOK {
		t.Fatalf("code %d", code)
	}
	if s.CurrentDay != 1 || s.Level != 1 || s.WordsLearned != 0 || s.AverageScore != nil || s.Streak.Current != 0 {
		t.Fatalf("want zero state, got %+v", s)
	}
	if len(s.CompletedDays) != 0 || len(s.WordsToRevise) != 0 {
		t.Fatalf("want empty lists, got %+v", s)
	}
	if s.Today != today.Format("2006-01-02") || s.Month != today.Format("2006-01") {
		t.Fatalf("today/month: %s %s", s.Today, s.Month)
	}
}

func TestProgressSummarisesLearnerData(t *testing.T) {
	pool := dbtest.New(t)
	h := New(Deps{Pool: pool, Verifier: auth.DevVerifier{}})
	call(t, h, http.MethodPost, "/v1/auth/session", "")
	ctx := context.Background()
	today := kolkataToday(t)
	yesterday := today.AddDate(0, 0, -1)

	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := pool.Exec(ctx, sql, args...); err != nil {
			t.Fatalf("%s: %v", sql, err)
		}
	}
	var userID string
	if err := pool.QueryRow(ctx, `SELECT id::text FROM users WHERE firebase_uid = 'dev-asha'`).Scan(&userID); err != nil {
		t.Fatal(err)
	}
	exec(`INSERT INTO lessons (id, day, level, title, status) VALUES (1, 1, 1, 'Family', 'approved'), (2, 2, 1, 'Food', 'approved')`)
	exec(`INSERT INTO words (id, lesson_id, position, telugu, romanised, hindi, english) VALUES
		(11, 1, 1, 'అమ్మ', 'amma', 'माँ', 'mother'),
		(12, 1, 2, 'నాన్న', 'naanna', 'पिता', 'father'),
		(13, 1, 3, 'అక్క', 'akka', 'बड़ी बहन', 'elder sister'),
		(21, 2, 1, 'నీళ్లు', 'neellu', 'पानी', 'water'),
		(22, 2, 2, 'అన్నం', 'annam', 'चावल', 'rice')`)
	exec(`INSERT INTO lesson_progress (user_id, lesson_id, status, completed_on) VALUES ($1::uuid, 1, 'completed', $2)`, userID, today)
	exec(`INSERT INTO attempts (user_id, lesson_id, kind, score, total, local_date) VALUES
		($1::uuid, 1, 'post', 8, 10, $2), ($1::uuid, 1, 'post', 9, 10, $2), ($1::uuid, 1, 'pre', 1, 10, $2)`, userID, today)
	exec(`INSERT INTO word_mastery (user_id, word_id, strength, mistakes, next_review_on) VALUES
		($1::uuid, 11, 1, 1, $2), ($1::uuid, 12, 0, 3, $2), ($1::uuid, 13, 2, 0, $2)`, userID, today)
	exec(`UPDATE streaks SET current = 4, longest = 6, last_active_on = $2 WHERE user_id = $1::uuid`, userID, yesterday)

	code, s := getProgress(t, h, "")
	if code != http.StatusOK {
		t.Fatalf("code %d", code)
	}
	if s.CurrentDay != 2 || s.Level != 1 || s.WordsLearned != 3 {
		t.Errorf("day/level/words: %d %d %d", s.CurrentDay, s.Level, s.WordsLearned)
	}
	if s.AverageScore == nil || *s.AverageScore != 85 {
		t.Errorf("average score: want 85 (post-tests only), got %v", s.AverageScore)
	}
	if s.Streak != (progress.Streak{Current: 4, Longest: 6, CompletedToday: false}) {
		t.Errorf("streak: %+v", s.Streak)
	}
	if len(s.CompletedDays) != 1 || s.CompletedDays[0] != today.Format("2006-01-02") {
		t.Errorf("completed days: %v", s.CompletedDays)
	}
	if len(s.WordsToRevise) != 2 || s.WordsToRevise[0].Telugu != "నాన్న" || s.WordsToRevise[0].Mistakes != 3 ||
		s.WordsToRevise[1].Meaning != "mother" {
		t.Errorf("words to revise (most mistakes first, English meaning): %+v", s.WordsToRevise)
	}

	exec(`UPDATE users SET language_mode = 'hindi' WHERE id = $1::uuid`, userID)
	if _, s := getProgress(t, h, ""); s.WordsToRevise[1].Meaning != "माँ" {
		t.Errorf("Hindi mode should show Hindi meanings: %+v", s.WordsToRevise)
	}
}

func TestProgressMonthParameter(t *testing.T) {
	pool := dbtest.New(t)
	h := New(Deps{Pool: pool, Verifier: auth.DevVerifier{}})
	call(t, h, http.MethodPost, "/v1/auth/session", "")

	if code, s := getProgress(t, h, "?month=1999-01"); code != http.StatusOK || s.Month != "1999-01" || len(s.CompletedDays) != 0 {
		t.Fatalf("past month: code %d, %+v", code, s)
	}
	if code, _ := getProgress(t, h, "?month=2026-13"); code != http.StatusBadRequest {
		t.Fatalf("invalid month: want 400, got %d", code)
	}
}
