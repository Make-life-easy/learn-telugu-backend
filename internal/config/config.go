// Package config loads and validates settings from environment variables.
package config

import (
	"errors"
	"os"
	"strings"
)

type Config struct {
	Env               string
	Port              string
	DatabaseURL       string
	AuthMode          string // "firebase" or "dev"
	FirebaseProjectID string
	RunMigrations     bool
}

func Load() (Config, error) {
	c := Config{
		Env:               get("APP_ENV", "development"),
		Port:              get("PORT", "8080"),
		DatabaseURL:       strings.TrimSpace(os.Getenv("DATABASE_URL")),
		AuthMode:          get("AUTH_MODE", "firebase"),
		FirebaseProjectID: strings.TrimSpace(os.Getenv("FIREBASE_PROJECT_ID")),
		RunMigrations:     get("RUN_MIGRATIONS", "true") != "false",
	}
	return c, c.validate()
}

func (c Config) validate() error {
	var errs []error
	if c.DatabaseURL == "" {
		errs = append(errs, errors.New("DATABASE_URL is required"))
	}
	switch c.AuthMode {
	case "firebase":
		if c.FirebaseProjectID == "" {
			errs = append(errs, errors.New("FIREBASE_PROJECT_ID is required when AUTH_MODE=firebase"))
		}
	case "dev":
		if c.Env == "production" {
			errs = append(errs, errors.New("AUTH_MODE=dev is not allowed when APP_ENV=production"))
		}
	default:
		errs = append(errs, errors.New("AUTH_MODE must be \"firebase\" or \"dev\""))
	}
	return errors.Join(errs...)
}

func get(key, def string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return def
}
