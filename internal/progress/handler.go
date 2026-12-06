package progress

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/Make-life-easy/learn-telugu-backend/internal/auth"
	"github.com/Make-life-easy/learn-telugu-backend/internal/httpx"
	"github.com/Make-life-easy/learn-telugu-backend/internal/streak"
)

type Handler struct {
	Repo *Repo
	Now  func() time.Time // time.Now unless a test overrides it
}

// Get returns the signed-in learner's progress. Optional ?month=YYYY-MM picks the calendar month.
func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	user, ok := auth.UserFromContext(r.Context())
	if !ok {
		httpx.Error(w, http.StatusUnauthorized, "unauthorized", "not signed in")
		return
	}

	loc, err := time.LoadLocation(user.TimeZone)
	if err != nil {
		loc = time.UTC
	}
	now := time.Now
	if h.Now != nil {
		now = h.Now
	}
	today := streak.LocalDate(now(), loc)

	month, err := ParseMonth(r.URL.Query().Get("month"), today)
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid_month", `month must be "YYYY-MM"`)
		return
	}

	s, err := h.Repo.Summary(r.Context(), user.ID, user.LanguageMode, today, month)
	if err != nil {
		slog.Error("progress", "error", err)
		httpx.Error(w, http.StatusInternalServerError, "internal", "something went wrong")
		return
	}
	httpx.JSON(w, http.StatusOK, s)
}
