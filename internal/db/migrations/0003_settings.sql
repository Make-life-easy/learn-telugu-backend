-- Settings saved from the app (PUT /v1/settings).
-- reminders_enabled: the Profile "Push notifications" switch; the reminder job skips users with false.
-- setup_completed_at: set by the first settings save, so the app knows whether to show Setup after a
-- reinstall or on a new phone.

ALTER TABLE users
    ADD COLUMN reminders_enabled  boolean NOT NULL DEFAULT true,
    ADD COLUMN setup_completed_at timestamptz;
