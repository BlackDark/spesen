-- +goose Up
CREATE TABLE import_log (
    id          INTEGER PRIMARY KEY,
    user_id     INTEGER NOT NULL REFERENCES users(id),
    at          TEXT NOT NULL,
    source      TEXT NOT NULL CHECK (source IN ('upload', 'folder', 'reader')),
    outcome     TEXT NOT NULL CHECK (outcome IN ('imported', 'duplicate', 'rejected', 'read', 'read_failed')),
    filename    TEXT NOT NULL,
    receipt_id  INTEGER REFERENCES receipts(id) ON DELETE SET NULL,
    reason_json TEXT,
    reader      TEXT NOT NULL DEFAULT '',
    duration_ms INTEGER NOT NULL DEFAULT 0
);
CREATE INDEX import_log_user ON import_log(user_id, at);
CREATE INDEX import_log_receipt ON import_log(receipt_id);

-- +goose Down
DROP TABLE import_log;
