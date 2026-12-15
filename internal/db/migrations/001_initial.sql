-- +goose Up

CREATE TABLE users (
    id             INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id        TEXT      NOT NULL UNIQUE,
    display_name   TEXT      NOT NULL,
    created_at     TIMESTAMP NOT NULL,
    is_active      BOOLEAN   NOT NULL CHECK (is_active IN (0, 1))
);

CREATE TABLE sessions (
    id            INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id       INTEGER   NOT NULL REFERENCES users(id),
    session_token TEXT      NOT NULL UNIQUE,
    created_at    TIMESTAMP NOT NULL,
    expires_at    TIMESTAMP NOT NULL
);

CREATE INDEX idx_sessions_session_token ON sessions (session_token);
CREATE INDEX idx_sessions_user_id ON sessions (user_id);

CREATE TABLE games (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    game_id     TEXT      NOT NULL UNIQUE,
    game_type   TEXT      NOT NULL,
    status      TEXT      NOT NULL CHECK (status IN ('open', 'finished')),
    created_by  INTEGER   NOT NULL REFERENCES users(id),
    created_at  TIMESTAMP NOT NULL,
    updated_at  TIMESTAMP NOT NULL,
    finished_at TIMESTAMP,
    settings    JSON
);

CREATE TABLE positions (
    id       INTEGER PRIMARY KEY AUTOINCREMENT,
    game_id  INTEGER NOT NULL REFERENCES games(id),
    user_id  INTEGER NOT NULL REFERENCES users(id),
    position INTEGER NOT NULL,
    UNIQUE (game_id, position)
);

CREATE TABLE game_events (
    id              INTEGER PRIMARY KEY AUTOINCREMENT,
    game_id         INTEGER   NOT NULL REFERENCES games(id),
    position        INTEGER,
    sequence_number INTEGER   NOT NULL,
    payload         JSON,
    new_state       JSON      NOT NULL,
    game_status     TEXT      NOT NULL CHECK (game_status IN ('open', 'finished')),
    created_at      TIMESTAMP NOT NULL
);

CREATE UNIQUE INDEX idx_game_events_sequence ON game_events (game_id, sequence_number);

-- +goose Down

DROP INDEX idx_game_events_sequence;
DROP INDEX idx_sessions_session_token;
DROP INDEX idx_sessions_user_id;
DROP TABLE game_events;
DROP TABLE positions;
DROP TABLE games;
DROP TABLE sessions;
DROP TABLE users;
