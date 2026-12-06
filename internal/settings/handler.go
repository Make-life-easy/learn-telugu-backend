package settings

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/Make-life-easy/learn-telugu-backend/internal/auth"
	"github.com/Make-life-easy/learn-telugu-backend/internal/httpx"
)

const maxBodyBytes = 16 << 10

type Handler struct {
	Repo  *Repo
	Users *auth.Repo
}

// Put saves the signed-in user's settings and returns the updated user.
func (h *Handler) Put(w http.ResponseWriter, r *http.Request) {
	user, ok := auth.UserFromContext(r.Context())
	if !ok {
		httpx.Error(w, http.StatusUnauthorized, "unauthorized", "not signed in")
		return
	}

	var in Input
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBodyBytes))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&in); err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid_body", "body must be a settings JSON object")
		return
	}
	if fe := in.Validate(); fe != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid_settings", fe.Error())
		return
	}

	if err := h.Repo.Save(r.Context(), user.ID, in); err != nil {
		slog.Error("save settings", "error", err)
		httpx.Error(w, http.StatusInternalServerError, "internal", "something went wrong")
		return
	}
	updated, err := h.Users.GetByFirebaseUID(r.Context(), user.FirebaseUID)
	if err != nil {
		slog.Error("reload user", "error", err)
		httpx.Error(w, http.StatusInternalServerError, "internal", "something went wrong")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"user": updated})
}
