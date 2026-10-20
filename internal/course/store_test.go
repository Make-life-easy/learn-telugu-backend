package course

import (
	"context"
	"testing"

	"github.com/Make-life-easy/learn-telugu-backend/internal/dbtest"
)

func TestStoreUpdatesInPlaceAndKeepsProgress(t *testing.T) {
	pool := dbtest.New(t)
	ctx := context.Background()

	if err := Store(ctx, pool, validCourse()); err != nil {
		t.Fatalf("first load: %v", err)
	}
	var lessons, words, sentences int
	if err := pool.QueryRow(ctx, `SELECT (SELECT count(*) FROM lessons), (SELECT count(*) FROM words),
		(SELECT count(*) FROM sentences)`).Scan(&lessons, &words, &sentences); err != nil {
		t.Fatal(err)
	}
	if lessons != 2 || words != 5 || sentences != 2 {
		t.Fatalf("got %d lessons, %d words, %d sentences", lessons, words, sentences)
	}

	// A learner has progress on the first word.
	var userID string
	var wordID int64
	if err := pool.QueryRow(ctx, `INSERT INTO users (firebase_uid) VALUES ('u1') RETURNING id::text`).Scan(&userID); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `SELECT id FROM words WHERE position = 1`).Scan(&wordID); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO word_mastery (user_id, word_id, strength, next_review_on)
		VALUES ($1::uuid, $2, 3, '2026-10-20')`, userID, wordID); err != nil {
		t.Fatal(err)
	}

	// The reviewer fixes a meaning and removes the last word; reload.
	c := validCourse()
	c[0].Words[0].English = "mother (amma)"
	c[0].Words = c[0].Words[:4]
	if err := Store(ctx, pool, c); err != nil {
		t.Fatalf("reload: %v", err)
	}

	var english string
	var sameID int64
	if err := pool.QueryRow(ctx, `SELECT id, english FROM words WHERE position = 1`).Scan(&sameID, &english); err != nil {
		t.Fatal(err)
	}
	if sameID != wordID || english != "mother (amma)" {
		t.Fatalf("word not updated in place: id %d->%d, english %q", wordID, sameID, english)
	}
	var strength int
	if err := pool.QueryRow(ctx, `SELECT strength FROM word_mastery WHERE word_id = $1`, wordID).Scan(&strength); err != nil {
		t.Fatalf("mastery lost on reload: %v", err)
	}
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM words`).Scan(&words); err != nil {
		t.Fatal(err)
	}
	if words != 4 {
		t.Fatalf("removed word not deleted: %d words", words)
	}
}

func TestStoreRefusesDrafts(t *testing.T) {
	pool := dbtest.New(t)
	c := validCourse()
	c[1].Status = StatusDraft
	if err := Store(context.Background(), pool, c); err == nil {
		t.Fatal("expected an error storing a draft lesson")
	}
	var n int
	if err := pool.QueryRow(context.Background(), `SELECT count(*) FROM lessons`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatalf("transaction not rolled back: %d lessons stored", n)
	}
}
