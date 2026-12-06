-- Схема сервиса проверки: одна строка — одна сдача вместе с отчётом (агрегат целиком).
-- Проверки отчёта лежат в JSONB: они читаются и пишутся только вместе со сдачей.
CREATE TABLE IF NOT EXISTS submissions (
    id            TEXT PRIMARY KEY,
    student_id    TEXT        NOT NULL,
    assignment_id TEXT        NOT NULL,
    attempt       INTEGER     NOT NULL CHECK (attempt >= 1),
    artifact_id   TEXT        NOT NULL,
    file_name     TEXT        NOT NULL,
    file_size     BIGINT      NOT NULL CHECK (file_size >= 0),
    file_sha256   CHAR(64)    NOT NULL,
    submitted_at  TIMESTAMPTZ NOT NULL,
    language      TEXT        NOT NULL,
    status        TEXT        NOT NULL CHECK (status IN ('passed', 'failed')),
    checks        JSONB       NOT NULL,
    UNIQUE (student_id, assignment_id, attempt)
);

CREATE INDEX IF NOT EXISTS submissions_assignment_idx ON submissions (assignment_id, submitted_at);
