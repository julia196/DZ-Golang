-- +goose Up
ALTER TABLE movies
    ADD COLUMN IF NOT EXISTS genre            TEXT,
    ADD COLUMN IF NOT EXISTS duration_minutes INTEGER,
    ADD COLUMN IF NOT EXISTS wikidata_id      TEXT,
    ADD COLUMN IF NOT EXISTS poster_image_url TEXT,
    ADD COLUMN IF NOT EXISTS ratings          NUMERIC(3,1);

-- +goose Down
ALTER TABLE movies
    DROP COLUMN IF EXISTS genre,
    DROP COLUMN IF EXISTS duration_minutes,
    DROP COLUMN IF EXISTS wikidata_id,
    DROP COLUMN IF EXISTS poster_image_url,
    DROP COLUMN IF EXISTS ratings;