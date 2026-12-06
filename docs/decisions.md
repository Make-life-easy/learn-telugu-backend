# Decisions since ADR-001

ADR-001 is the base design. This file records later decisions and deviations, newest first.

| Date | Decision | Why |
|---|---|---|
| 2026-12-07 | `GET /v1/progress`: words learned = words in completed lessons; average score = post-tests only (sum of scores / sum of totals); words to revise = up to 5 with mistakes, most first; current day = completed lessons + 1. | Post-tests show what was learned; pre-tests would lower the number unfairly. One call serves both the Progress tab and the Profile badges. |
| 2026-12-07 | Levels are shown as numbers only ("Level 1"); no level names yet. | Only level 1's name existed in the design; names can be added later without an API change. |
| 2026-12-06 | `PUT /v1/settings` takes the full set (language, level, reminder time, time zone, reminders switch); every field is required. | The app always holds all values; a full replace is simpler than partial updates and can't leave half-set data. |
| 2026-12-06 | `users.setup_completed_at` is set by the first settings save and returned as `setupCompleted`. | The app shows Setup only when it is false, so a reinstall or a second phone skips it. `isNewUser` was wrong for a user who quit during Setup. |
| 2026-12-06 | `users.reminders_enabled` (default true) backs the app's Push notifications switch. | The reminder job must skip users who turned reminders off. |
| 2026-12-06 | Voice speed is not stored on the server. | It only sets the phone's text-to-speech rate; nothing on the server uses it. |
| 2026-10-20 | Lesson files are YAML, one file per lesson under `content/` (format in `content/README.md`). | Easy for a Telugu reviewer to edit by hand; strict parsing catches field typos. |
| 2026-10-20 | Reloading content updates words, sentences and letters in place by position; lessons are never deleted. | Keeps item ids, so learners' word_mastery survives spelling fixes. |
| 2026-10-20 | One free skip per user, ever. It saves the streak only for exactly one missed day. Two or more missed days reset the streak without spending the skip. | Owner decision on the free skip; not spending the skip when it cannot help is fairer. |
| 2026-10-20 | The extra test after a missed day is derived from `streaks.last_active_on`; `streaks.extra_test_lesson_id` was dropped. | One source of truth; no stored flag to get out of sync. |
| 2026-10-20 | Attempts carry a client-generated id (unique per user). | A retry on a weak network must not record a test twice. |
| 2026-10-20 | Go 1.25 (was 1.23). | 1.23 is out of support. |
| 2026-10-13 | Queries with pgx directly (sqlc later); built-in migration runner (goose later). | First commit written without a toolchain; small and dependency-free. |
