package auth

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrNotFound = errors.New("not found")

// User is the app account linked to a Firebase user.
type User struct {
	ID           string `json:"id"`
	Email        string `json:"email"`
	DisplayName  string `json:"displayName"`
	LanguageMode string `json:"languageMode"`
	ReminderTime string `json:"reminderTime"`
	TimeZone     string `json:"timeZone"`
	TeluguLevel  string `json:"teluguLevel"`
	// RemindersEnabled is the app's "Push notifications" switch.
	RemindersEnabled bool `json:"remindersEnabled"`
	// SetupCompleted is true once the app has saved settings (the Setup screen) at least once.
	SetupCompleted bool      `json:"setupCompleted"`
	CreatedAt      time.Time `json:"createdAt"`
	FirebaseUID    string    `json:"-"`
}

type Repo struct{ pool *pgxpool.Pool }

func NewRepo(pool *pgxpool.Pool) *Repo { return &Repo{pool: pool} }

const userCols = `id::text, firebase_uid, COALESCE(email, ''), COALESCE(display_name, ''),
	language_mode, to_char(reminder_time, 'HH24:MI'), time_zone, telugu_level,
	reminders_enabled, setup_completed_at IS NOT NULL, created_at`

// scanTargets lists the destinations for userCols, in order.
func scanTargets(u *User) []any {
	return []any{&u.ID, &u.FirebaseUID, &u.Email, &u.DisplayName, &u.LanguageMode,
		&u.ReminderTime, &u.TimeZone, &u.TeluguLevel, &u.RemindersEnabled, &u.SetupCompleted, &u.CreatedAt}
}

// Upsert creates the user on first login and refreshes email and name later.
// It also makes sure the user has a streak row. The bool is true for a new user.
func (r *Repo) Upsert(ctx context.Context, c Claims) (User, bool, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return User{}, false, fmt.Errorf("begin: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck // no-op after commit

	var u User
	var created bool
	err = tx.QueryRow(ctx, `
		INSERT INTO users (firebase_uid, email, display_name)
		VALUES ($1, NULLIF($2, ''), NULLIF($3, ''))
		ON CONFLICT (firebase_uid) DO UPDATE
		SET email = COALESCE(EXCLUDED.email, users.email),
		    display_name = COALESCE(users.display_name, EXCLUDED.display_name),
		    updated_at = now()
		RETURNING `+userCols+`, (xmax = 0)`, c.UID, c.Email, c.Name).
		Scan(append(scanTargets(&u), &created)...)
	if err != nil {
		return User{}, false, fmt.Errorf("upsert user: %w", err)
	}
	if _, err := tx.Exec(ctx, `INSERT INTO streaks (user_id) VALUES ($1::uuid) ON CONFLICT DO NOTHING`, u.ID); err != nil {
		return User{}, false, fmt.Errorf("create streak: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return User{}, false, fmt.Errorf("commit: %w", err)
	}
	return u, created, nil
}

func (r *Repo) GetByFirebaseUID(ctx context.Context, uid string) (User, error) {
	var u User
	err := r.pool.QueryRow(ctx, `SELECT `+userCols+` FROM users WHERE firebase_uid = $1`, uid).
		Scan(scanTargets(&u)...)
	if errors.Is(err, pgx.ErrNoRows) {
		return User{}, ErrNotFound
	}
	if err != nil {
		return User{}, fmt.Errorf("get user: %w", err)
	}
	return u, nil
}
