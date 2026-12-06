# learn-telugu-backend

Go backend for the Telugu learning app (one service, PostgreSQL). Design: ADR-001; changes since then: [docs/decisions.md](docs/decisions.md).

## What is here

- Config from environment variables, with startup checks.
- PostgreSQL pool and an embedded migrator (`internal/db/migrations/*.sql`, applied once, in order).
- Schema: users, lessons, words, sentences, letters, lesson_progress, attempts, answers, word_mastery, streaks, devices, tutor_usage.
- Sign-in: Firebase ID token check (Google sign-in) or a dev mode for local testing.
- Endpoints: `GET /healthz`, `GET /readyz`, `POST /v1/auth/session`, `GET /v1/me`, `PUT /v1/settings`, `GET /v1/progress`.
- Settings: `PUT /v1/settings` saves language mode, Telugu level, reminder time, time zone and the reminders switch (all required). The first save marks setup as completed; the user JSON returns `remindersEnabled` and `setupCompleted`.
- Progress: `GET /v1/progress[?month=YYYY-MM]` returns current day and level, streak, words learned, average post-test score, the month's completed days and up to 5 words to revise. Values stay at zero until lessons and attempts are recorded.
- Course loader: `cmd/loadcourse` validates the lesson files in `content/` and loads approved lessons. Format: [content/README.md](content/README.md).
- Streak rules: `internal/streak` (pure, table-tested).

## Run locally

```
cp .env.example .env
docker compose up -d db     # PostgreSQL on localhost:5432
make run                    # loads .env, then go run ./cmd/api
```

Try it (dev mode accepts the token `dev:<name>`):

```
curl localhost:8080/healthz
curl -X POST localhost:8080/v1/auth/session -H "Authorization: Bearer dev:asha"
curl localhost:8080/v1/me -H "Authorization: Bearer dev:asha"
curl -X PUT localhost:8080/v1/settings -H "Authorization: Bearer dev:asha" \
  -d '{"languageMode":"mixed","teluguLevel":"zero","reminderTime":"20:00","timeZone":"Asia/Kolkata","remindersEnabled":true}'
```

Everything in Docker: `docker compose up -d --build`.

## Course content

```
make course-check   # validate all lesson files, no database
make course-load    # validate, migrate, load approved lessons (needs DATABASE_URL)
```

## Production settings

`APP_ENV=production`, `AUTH_MODE=firebase`, `FIREBASE_PROJECT_ID=<your Firebase project id>`, `DATABASE_URL=<managed PostgreSQL url>`. Dev mode is refused when `APP_ENV=production`.

## Tests

```
go test ./...                                   # unit tests
TEST_DATABASE_URL=postgres://telugu:telugu@localhost:5432/telugu?sslmode=disable go test ./...
```

With `TEST_DATABASE_URL` set, integration tests also run; each uses its own schema and drops it afterwards. CI runs both, plus `course-check`.

## Next steps

Test selection and `GET /v1/today`, attempts and lesson complete, devices, AI tutor, push reminders.
