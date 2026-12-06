// Package server builds the HTTP router.
package server

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Make-life-easy/learn-telugu-backend/internal/auth"
	"github.com/Make-life-easy/learn-telugu-backend/internal/httpx"
	"github.com/Make-life-easy/learn-telugu-backend/internal/progress"
	"github.com/Make-life-easy/learn-telugu-backend/internal/settings"
)

type Deps struct {
	Pool     *pgxpool.Pool
	Verifier auth.Verifier
}

func New(d Deps) http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.RequestID, middleware.RealIP, requestLogger, middleware.Recoverer, middleware.Timeout(30*time.Second))

	r.Get("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		httpx.JSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	r.Get("/readyz", func(w http.ResponseWriter, req *http.Request) {
		ctx, cancel := context.WithTimeout(req.Context(), 2*time.Second)
		defer cancel()
		if err := d.Pool.Ping(ctx); err != nil {
			httpx.Error(w, http.StatusServiceUnavailable, "not_ready", "database unavailable")
			return
		}
		httpx.JSON(w, http.StatusOK, map[string]string{"status": "ready"})
	})

	repo := auth.NewRepo(d.Pool)
	ah := &auth.Handler{Repo: repo}
	sh := &settings.Handler{Repo: settings.NewRepo(d.Pool), Users: repo}
	ph := &progress.Handler{Repo: progress.NewRepo(d.Pool)}

	r.Route("/v1", func(r chi.Router) {
		r.Use(auth.Verify(d.Verifier))
		r.Post("/auth/session", ah.Session)

		r.Group(func(r chi.Router) {
			r.Use(auth.RequireUser(repo))
			r.Get("/me", ah.Me)
			r.Put("/settings", sh.Put)
			r.Get("/progress", ph.Get)
		})
	})
	return r
}

func requestLogger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)
		next.ServeHTTP(ww, r)
		slog.Info("request",
			"method", r.Method,
			"path", r.URL.Path,
			"status", ww.Status(),
			"duration_ms", time.Since(start).Milliseconds(),
			"request_id", middleware.GetReqID(r.Context()),
		)
	})
}
