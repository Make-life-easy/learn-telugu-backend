-- Content fields from ADR-001 that 0001 missed, letters for the letter
-- recognition quiz, and idempotent attempt submission.

ALTER TABLE lessons
    ADD COLUMN grammar text NOT NULL DEFAULT '';

-- distractors: 3 wrong options (Telugu words taught in the same level, on or
-- before this day). Meanings for options come from those words.
ALTER TABLE words
    ADD COLUMN example_hindi text NOT NULL DEFAULT '',
    ADD COLUMN audio_url     text NOT NULL DEFAULT '',
    ADD COLUMN distractors   text[] NOT NULL DEFAULT '{}';

ALTER TABLE sentences
    ADD COLUMN audio_url text NOT NULL DEFAULT '';

CREATE TABLE letters (
    id        bigserial PRIMARY KEY,
    lesson_id int NOT NULL REFERENCES lessons (id) ON DELETE CASCADE,
    position  int NOT NULL,
    telugu    text NOT NULL,
    romanised text NOT NULL,
    hint      text NOT NULL DEFAULT '',
    audio_url text NOT NULL DEFAULT '',
    UNIQUE (lesson_id, position)
);

ALTER TABLE answers DROP CONSTRAINT answers_item_type_check;
ALTER TABLE answers ADD CONSTRAINT answers_item_type_check
    CHECK (item_type IN ('word', 'sentence', 'letter'));

-- The app sends a client-generated id per attempt, so a retry on a weak
-- network does not record the test twice.
ALTER TABLE attempts ADD COLUMN client_attempt_id uuid;
CREATE UNIQUE INDEX attempts_client_id_idx ON attempts (user_id, client_attempt_id)
    WHERE client_attempt_id IS NOT NULL;

-- The review date is always set by the app in the user's time zone; the
-- server's CURRENT_DATE would be wrong around midnight.
ALTER TABLE word_mastery ALTER COLUMN next_review_on DROP DEFAULT;

-- The extra test is derived from streaks.last_active_on (see internal/streak),
-- so this column is not needed.
ALTER TABLE streaks DROP COLUMN extra_test_lesson_id;
