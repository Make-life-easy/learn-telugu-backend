// Package settings saves the learner's settings from the app's Setup and Profile screens.
package settings

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Input is the body of PUT /v1/settings. Every field is required: the app always sends the full set.
type Input struct {
	LanguageMode     string `json:"languageMode"`
	TeluguLevel      string `json:"teluguLevel"`
	ReminderTime     string `json:"reminderTime"` // "HH:MM", 24-hour, in TimeZone
	TimeZone         string `json:"timeZone"`     // IANA name, e.g. "Asia/Kolkata"
	RemindersEnabled *bool  `json:"remindersEnabled"`
}

// FieldError names the field that failed validation, so the app can show which one is wrong.
type FieldError struct {
	Field   string
	Message string
}

func (e *FieldError) Error() string { return e.Field + ": " + e.Message }

var reminderTimeRe = regexp.MustCompile(`^([01]\d|2[0-3]):[0-5]\d$`)

// Validate checks every field and returns the first problem, or nil.
func (in Input) Validate() *FieldError {
	switch in.LanguageMode {
	case "hindi", "english", "mixed":
	default:
		return &FieldError{"languageMode", `must be "hindi", "english" or "mixed"`}
	}
	switch in.TeluguLevel {
	case "zero", "some":
	default:
		return &FieldError{"teluguLevel", `must be "zero" or "some"`}
	}
	if !reminderTimeRe.MatchString(in.ReminderTime) {
		return &FieldError{"reminderTime", `must be "HH:MM" (24-hour)`}
	}
	// LoadLocation accepts "" and "Local", which mean the server's zone, not the learner's.
	if in.TimeZone == "" || in.TimeZone == "Local" {
		return &FieldError{"timeZone", "must be an IANA time zone, e.g. Asia/Kolkata"}
	}
	if _, err := time.LoadLocation(in.TimeZone); err != nil {
		return &FieldError{"timeZone", "unknown time zone " + in.TimeZone}
	}
	if in.RemindersEnabled == nil {
		return &FieldError{"remindersEnabled", "is required"}
	}
	return nil
}

var errNoUser = errors.New("user not found")

type Repo struct{ pool *pgxpool.Pool }

func NewRepo(pool *pgxpool.Pool) *Repo { return &Repo{pool: pool} }

// Save stores validated settings for a user. The first save also marks setup as completed.
func (r *Repo) Save(ctx context.Context, userID string, in Input) error {
	tag, err := r.pool.Exec(ctx, `
		UPDATE users
		SET language_mode = $2, telugu_level = $3, reminder_time = $4::time, time_zone = $5,
		    reminders_enabled = $6, setup_completed_at = COALESCE(setup_completed_at, now()), updated_at = now()
		WHERE id = $1::uuid`,
		userID, in.LanguageMode, in.TeluguLevel, in.ReminderTime, in.TimeZone, *in.RemindersEnabled)
	if err != nil {
		return fmt.Errorf("save settings: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return errNoUser
	}
	return nil
}
