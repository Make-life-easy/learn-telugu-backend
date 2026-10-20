# learn-telugu-backend

Go backend for the Telugu learning app (one service, PostgreSQL). Design: ADR-001.

## What is in this first commit

- Config from environment variables, with startup checks.
- PostgreSQL pool and an embedded migrator (`internal/db/migrations/*.sql`, applied once, in order).
- Full v1 schema: users, lessons, words, sentences, lesson_progress, attempts, answers, word_mastery, streaks, devices, tutor_usage.
- Sign-in: Firebase ID token check (Google sign-in) or a dev mode for local testing.
- Endpoints: `GET /healthz`, `GET /readyz`, `POST /v1/auth/session`, `GET /v1/me`.

Differences from ADR-001, for now: queries are written with pgx directly (sqlc comes later), and migrations use a small built-in runner (goose can replace it later).

## Run locally

```
cp .env.example .env
go mod tidy                 # first time only: creates go.sum, commit it
docker compose up -d db     # PostgreSQL on localhost:5432
export $(grep -v '^#' .env | xargs)
go run ./cmd/api
```

Try it (dev mode accepts the token `dev:<name>`):

```
curl localhost:8080/healthz
curl -X POST localhost:8080/v1/auth/session -H "Authorization: Bearer dev:asha"
curl localhost:8080/v1/me -H "Authorization: Bearer dev:asha"
```

Everything in Docker: `go mod tidy` once, then `docker compose up -d --build`.

## Production settings

`APP_ENV=production`, `AUTH_MODE=firebase`, `FIREBASE_PROJECT_ID=<your Firebase project id>`, `DATABASE_URL=<managed PostgreSQL url>`. Dev mode is refused when `APP_ENV=production`.

## Tests

`go test ./...` (config rules and dev token checks).

## Next steps

Course loader, `/v1/today`, attempts, lesson complete, progress and streak rules, AI tutor, push reminders.
