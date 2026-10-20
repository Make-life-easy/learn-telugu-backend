-- Core schema for the Telugu learning app (see ADR-001).

CREATE TABLE users (
    id            uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    firebase_uid  text NOT NULL UNIQUE,
    email         text,
    display_name  text,
    language_mode text NOT NULL DEFAULT 'mixed' CHECK (language_mode IN ('hindi', 'english', 'mixed')),
    reminder_time time NOT NULL DEFAULT '20:00',
    time_zone     text NOT NULL DEFAULT 'Asia/Kolkata',
    telugu_level  text NOT NULL DEFAULT 'zero' CHECK (telugu_level IN ('zero', 'some')),
    created_at    timestamptz NOT NULL DEFAULT now(),
    updated_at    timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE lessons (
    id     serial PRIMARY KEY,
    day    int NOT NULL UNIQUE CHECK (day BETWEEN 1 AND 120),
    level  int NOT NULL CHECK (level BETWEEN 1 AND 4),
    title  text NOT NULL,
    topic  text NOT NULL DEFAULT '',
    status text NOT NULL DEFAULT 'draft' CHECK (status IN ('draft', 'reviewed', 'approved'))
);

CREATE TABLE words (
    id                bigserial PRIMARY KEY,
    lesson_id         int NOT NULL REFERENCES lessons (id) ON DELETE CASCADE,
    position          int NOT NULL,
    telugu            text NOT NULL,
    romanised         text NOT NULL,
    hindi             text NOT NULL,
    english           text NOT NULL,
    example_telugu    text NOT NULL DEFAULT '',
    example_romanised text NOT NULL DEFAULT '',
    example_english   text NOT NULL DEFAULT '',
    UNIQUE (lesson_id, position)
);

CREATE TABLE sentences (
    id         bigserial PRIMARY KEY,
    lesson_id  int NOT NULL REFERENCES lessons (id) ON DELETE CASCADE,
    position   int NOT NULL,
    telugu     text NOT NULL,
    romanised  text NOT NULL,
    hindi      text NOT NULL,
    english    text NOT NULL,
    tokens     text[] NOT NULL DEFAULT '{}',
    blank_word text NOT NULL DEFAULT '',
    UNIQUE (lesson_id, position)
);

CREATE TABLE lesson_progress (
    user_id      uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    lesson_id    int NOT NULL REFERENCES lessons (id) ON DELETE CASCADE,
    status       text NOT NULL DEFAULT 'started' CHECK (status IN ('started', 'completed', 'missed')),
    completed_on date,
    PRIMARY KEY (user_id, lesson_id)
);

CREATE TABLE attempts (
    id         bigserial PRIMARY KEY,
    user_id    uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    lesson_id  int REFERENCES lessons (id) ON DELETE SET NULL,
    kind       text NOT NULL CHECK (kind IN ('pre', 'post', 'extra')),
    score      int NOT NULL CHECK (score >= 0),
    total      int NOT NULL CHECK (total > 0),
    local_date date NOT NULL,
    taken_at   timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX attempts_user_time_idx ON attempts (user_id, taken_at DESC);

CREATE TABLE answers (
    id        bigserial PRIMARY KEY,
    attempt_id bigint NOT NULL REFERENCES attempts (id) ON DELETE CASCADE,
    item_type text NOT NULL CHECK (item_type IN ('word', 'sentence')),
    item_id   bigint NOT NULL,
    quiz_type text NOT NULL,
    correct   boolean NOT NULL
);
CREATE INDEX answers_attempt_idx ON answers (attempt_id);

CREATE TABLE word_mastery (
    user_id        uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    word_id        bigint NOT NULL REFERENCES words (id) ON DELETE CASCADE,
    strength       int NOT NULL DEFAULT 0,
    mistakes       int NOT NULL DEFAULT 0,
    next_review_on date NOT NULL DEFAULT CURRENT_DATE,
    PRIMARY KEY (user_id, word_id)
);
CREATE INDEX word_mastery_review_idx ON word_mastery (user_id, next_review_on);

CREATE TABLE streaks (
    user_id                  uuid PRIMARY KEY REFERENCES users (id) ON DELETE CASCADE,
    current                  int NOT NULL DEFAULT 0,
    longest                  int NOT NULL DEFAULT 0,
    free_skip_available      boolean NOT NULL DEFAULT true,
    last_active_on           date,
    extra_test_lesson_id     int REFERENCES lessons (id) ON DELETE SET NULL
);

CREATE TABLE devices (
    id         bigserial PRIMARY KEY,
    user_id    uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    fcm_token  text NOT NULL UNIQUE,
    platform   text NOT NULL DEFAULT 'android',
    updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX devices_user_idx ON devices (user_id);

CREATE TABLE tutor_usage (
    user_id    uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    usage_date date NOT NULL,
    messages   int NOT NULL DEFAULT 0,
    tokens     int NOT NULL DEFAULT 0,
    PRIMARY KEY (user_id, usage_date)
);
