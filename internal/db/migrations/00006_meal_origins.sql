-- +goose Up
ALTER TABLE trip_days ADD COLUMN lunch_origin TEXT NOT NULL DEFAULT '';
ALTER TABLE trip_days ADD COLUMN dinner_origin TEXT NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE trip_days DROP COLUMN dinner_origin;
ALTER TABLE trip_days DROP COLUMN lunch_origin;
