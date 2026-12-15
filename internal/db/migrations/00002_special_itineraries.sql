-- +goose Up
ALTER TABLE trips ADD COLUMN crosses_date_line INTEGER NOT NULL DEFAULT 0;
ALTER TABLE trip_days ADD COLUMN day_type TEXT NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE trip_days DROP COLUMN day_type;
ALTER TABLE trips DROP COLUMN crosses_date_line;
