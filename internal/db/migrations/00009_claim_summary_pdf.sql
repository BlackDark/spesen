-- +goose Up
-- The summary PDF without receipt pages, for document-reading tools such as
-- DATEV. Versions submitted before it existed have none ('').
ALTER TABLE claim_versions ADD COLUMN summary_key TEXT NOT NULL DEFAULT '';
ALTER TABLE claim_versions ADD COLUMN summary_sha256 TEXT NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE claim_versions DROP COLUMN summary_sha256;
ALTER TABLE claim_versions DROP COLUMN summary_key;
