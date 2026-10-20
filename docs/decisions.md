# Decisions since ADR-001

ADR-001 is the base design. This file records later decisions and deviations, newest first.

| Date | Decision | Why |
|---|---|---|
| 2026-10-20 | Lesson files are YAML, one file per lesson under `content/` (format in `content/README.md`). | Easy for a Telugu reviewer to edit by hand; strict parsing catches field typos. |
| 2026-10-20 | Reloading content updates words, sentences and letters in place by position; lessons are never deleted. | Keeps item ids, so learners' word_mastery survives spelling fixes. |
| 2026-10-20 | One free skip per user, ever. It saves the streak only for exactly one missed day. Two or more missed days reset the streak without spending the skip. | Owner decision on the free skip; not spending the skip when it cannot help is fairer. |
| 2026-10-20 | The extra test after a missed day is derived from `streaks.last_active_on`; `streaks.extra_test_lesson_id` was dropped. | One source of truth; no stored flag to get out of sync. |
| 2026-10-20 | Attempts carry a client-generated id (unique per user). | A retry on a weak network must not record a test twice. |
| 2026-10-20 | Go 1.25 (was 1.23). | 1.23 is out of support. |
| 2026-10-13 | Queries with pgx directly (sqlc later); built-in migration runner (goose later). | First commit written without a toolchain; small and dependency-free. |
