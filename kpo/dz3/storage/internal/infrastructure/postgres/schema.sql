-- Схема сервиса хранения: только метаданные файлов, само содержимое лежит на диске.
CREATE TABLE IF NOT EXISTS artifacts (
    id        TEXT PRIMARY KEY,
    name      TEXT        NOT NULL,
    size      BIGINT      NOT NULL CHECK (size >= 0),
    sha256    CHAR(64)    NOT NULL,
    stored_at TIMESTAMPTZ NOT NULL
);
