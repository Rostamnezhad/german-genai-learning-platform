CREATE TABLE IF NOT EXISTS words (
    id INTEGER PRIMARY KEY,
    german TEXT NOT NULL,
    english TEXT NOT NULL,
    parts TEXT NOT NULL CHECK (
        CASE WHEN json_valid(parts) THEN json_type(parts) = 'object' ELSE 0 END
    )
);

CREATE UNIQUE INDEX IF NOT EXISTS words_seed_identity ON words (
    german, english, json_extract(parts, '$.level'), json_extract(parts, '$.part_of_speech')
);

CREATE TABLE IF NOT EXISTS groups (
    id INTEGER PRIMARY KEY,
    name TEXT NOT NULL UNIQUE
);

CREATE TABLE IF NOT EXISTS words_groups (
    word_id INTEGER NOT NULL REFERENCES words(id),
    group_id INTEGER NOT NULL REFERENCES groups(id),
    PRIMARY KEY (word_id, group_id)
);

CREATE TABLE IF NOT EXISTS study_sessions (
    id INTEGER PRIMARY KEY,
    created_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now'))
);

CREATE TABLE IF NOT EXISTS study_activities (
    id INTEGER PRIMARY KEY,
    study_session_id INTEGER NOT NULL UNIQUE REFERENCES study_sessions(id),
    group_id INTEGER NOT NULL REFERENCES groups(id),
    activity_key TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS word_review_items (
    id INTEGER PRIMARY KEY,
    study_session_id INTEGER NOT NULL REFERENCES study_sessions(id),
    word_id INTEGER NOT NULL REFERENCES words(id),
    correct INTEGER NOT NULL CHECK (correct IN (0, 1)),
    created_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now'))
);

CREATE INDEX IF NOT EXISTS word_reviews_by_session ON word_review_items (study_session_id);
