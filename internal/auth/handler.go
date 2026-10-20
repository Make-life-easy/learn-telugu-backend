package auth

import (
	"log/slog"
	"net/http"

	"github.com/Make-life-easy/learn-telugu-backend/internal/httpx"
)

type Handler struct{ Repo *Repo }

// Session creates the account on first login and returns the user.
func (h *Handler) Session(w http.ResponseWriter, r *http.Request) {
	claims, ok := ClaimsFromContext(r.Context())
	if !ok {
		httpx.Error(w, http.StatusUnauthorized, "unauthorized", "not signed in")
		return
	}
	user, created, err := h.Repo.Upsert(r.Context(), claims)
	if err != nil {
		slog.Error("create session", "error", err)
		httpx.Error(w, http.StatusInternalServerError, "internal", "something went wrong")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"user": user, "isNewUser": created})
}

// Me returns the signed-in user.
func (h *Handler) Me(w http.ResponseWriter, r *http.Request) {
	user, ok := UserFromContext(r.Context())
	if !ok {
		httpx.Error(w, http.StatusUnauthorized, "unauthorized", "not signed in")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"user": user})
}
