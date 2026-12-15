-- +goose Up
ALTER TABLE trips ADD COLUMN work_location TEXT NOT NULL DEFAULT '';
ALTER TABLE trips ADD COLUMN three_month_assessment TEXT NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE trips DROP COLUMN three_month_assessment;
ALTER TABLE trips DROP COLUMN work_location;
