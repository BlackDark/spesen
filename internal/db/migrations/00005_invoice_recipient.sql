-- +goose Up
ALTER TABLE expenses ADD COLUMN recipient TEXT NOT NULL DEFAULT '' CHECK (recipient IN ('', 'employer', 'other'));

-- +goose Down
ALTER TABLE expenses DROP COLUMN recipient;
