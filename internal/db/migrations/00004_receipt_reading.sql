-- +goose Up
ALTER TABLE receipts ADD COLUMN reading_state TEXT NOT NULL DEFAULT '' CHECK (reading_state IN ('', 'pending', 'done', 'failed'));
ALTER TABLE receipts ADD COLUMN suggestion_json TEXT;
CREATE INDEX receipts_reading ON receipts(id) WHERE reading_state = 'pending';

-- +goose Down
DROP INDEX receipts_reading;
ALTER TABLE receipts DROP COLUMN suggestion_json;
ALTER TABLE receipts DROP COLUMN reading_state;
