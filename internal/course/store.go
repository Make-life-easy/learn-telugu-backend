package course

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Store writes approved lessons to the database in one transaction.
//
// Items are matched by (lesson, position) and updated in place, so fixing a
// spelling keeps the item id and every learner's word_mastery row. Items
// removed from a file are deleted. Lessons are never deleted, so learner
// progress is never lost by a reload.
func Store(ctx context.Context, pool *pgxpool.Pool, lessons []Lesson) error {
	return pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		for _, l := range lessons {
			if l.Status != StatusApproved {
				return fmt.Errorf("day %d: only approved lessons can be stored, got %q", l.Day, l.Status)
			}
			if err := storeLesson(ctx, tx, l); err != nil {
				return fmt.Errorf("day %d: %w", l.Day, err)
			}
		}
		return nil
	})
}

func storeLesson(ctx context.Context, tx pgx.Tx, l Lesson) error {
	var id int
	err := tx.QueryRow(ctx, `
		INSERT INTO lessons (day, level, title, topic, grammar, status)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (day) DO UPDATE
		SET level = EXCLUDED.level, title = EXCLUDED.title, topic = EXCLUDED.topic,
		    grammar = EXCLUDED.grammar, status = EXCLUDED.status
		RETURNING id`, l.Day, l.Level, l.Title, l.Topic, l.Grammar, l.Status).Scan(&id)
	if err != nil {
		return fmt.Errorf("lesson: %w", err)
	}

	for i, w := range l.Words {
		_, err := tx.Exec(ctx, `
			INSERT INTO words (lesson_id, position, telugu, romanised, hindi, english,
			                   example_telugu, example_romanised, example_hindi, example_english,
			                   distractors, audio_url)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
			ON CONFLICT (lesson_id, position) DO UPDATE
			SET telugu = EXCLUDED.telugu, romanised = EXCLUDED.romanised,
			    hindi = EXCLUDED.hindi, english = EXCLUDED.english,
			    example_telugu = EXCLUDED.example_telugu, example_romanised = EXCLUDED.example_romanised,
			    example_hindi = EXCLUDED.example_hindi, example_english = EXCLUDED.example_english,
			    distractors = EXCLUDED.distractors, audio_url = EXCLUDED.audio_url`,
			id, i+1, w.Telugu, w.Romanised, w.Hindi, w.English,
			w.Example.Telugu, w.Example.Romanised, w.Example.Hindi, w.Example.English,
			w.Distractors, w.AudioURL)
		if err != nil {
			return fmt.Errorf("word %d: %w", i+1, err)
		}
	}
	if _, err := tx.Exec(ctx, `DELETE FROM words WHERE lesson_id = $1 AND position > $2`, id, len(l.Words)); err != nil {
		return fmt.Errorf("trim words: %w", err)
	}

	for i, s := range l.Sentences {
		_, err := tx.Exec(ctx, `
			INSERT INTO sentences (lesson_id, position, telugu, romanised, hindi, english, tokens, blank_word, audio_url)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
			ON CONFLICT (lesson_id, position) DO UPDATE
			SET telugu = EXCLUDED.telugu, romanised = EXCLUDED.romanised,
			    hindi = EXCLUDED.hindi, english = EXCLUDED.english, tokens = EXCLUDED.tokens,
			    blank_word = EXCLUDED.blank_word, audio_url = EXCLUDED.audio_url`,
			id, i+1, s.Telugu, s.Romanised, s.Hindi, s.English, s.Tokens, s.BlankWord, s.AudioURL)
		if err != nil {
			return fmt.Errorf("sentence %d: %w", i+1, err)
		}
	}
	if _, err := tx.Exec(ctx, `DELETE FROM sentences WHERE lesson_id = $1 AND position > $2`, id, len(l.Sentences)); err != nil {
		return fmt.Errorf("trim sentences: %w", err)
	}

	for i, lt := range l.Letters {
		_, err := tx.Exec(ctx, `
			INSERT INTO letters (lesson_id, position, telugu, romanised, hint, audio_url)
			VALUES ($1, $2, $3, $4, $5, $6)
			ON CONFLICT (lesson_id, position) DO UPDATE
			SET telugu = EXCLUDED.telugu, romanised = EXCLUDED.romanised,
			    hint = EXCLUDED.hint, audio_url = EXCLUDED.audio_url`,
			id, i+1, lt.Telugu, lt.Romanised, lt.Hint, lt.AudioURL)
		if err != nil {
			return fmt.Errorf("letter %d: %w", i+1, err)
		}
	}
	if _, err := tx.Exec(ctx, `DELETE FROM letters WHERE lesson_id = $1 AND position > $2`, id, len(l.Letters)); err != nil {
		return fmt.Errorf("trim letters: %w", err)
	}
	return nil
}
