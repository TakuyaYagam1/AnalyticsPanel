-- +goose Up
CREATE TABLE IF NOT EXISTS videos (
    id bigserial PRIMARY KEY,
    title text NOT NULL,
    author_id bigint NOT NULL DEFAULT 1,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_videos_author_id ON videos(author_id);

CREATE TABLE IF NOT EXISTS video_statistics (
    video_id bigint PRIMARY KEY REFERENCES videos(id) ON DELETE CASCADE,
    views_total integer NOT NULL CHECK (views_total >= 0),
    likes_total integer NOT NULL CHECK (likes_total >= 0),
    views_by_day integer[] NOT NULL CHECK (cardinality(views_by_day) = 7),
    updated_at timestamptz NOT NULL DEFAULT now()
);

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION set_updated_at()
RETURNS trigger
LANGUAGE plpgsql
AS $$
BEGIN
    NEW.updated_at = now();
    RETURN NEW;
END;
$$;
-- +goose StatementEnd

CREATE TRIGGER videos_set_updated_at
BEFORE UPDATE ON videos
FOR EACH ROW
EXECUTE FUNCTION set_updated_at();

CREATE TRIGGER video_statistics_set_updated_at
BEFORE UPDATE ON video_statistics
FOR EACH ROW
EXECUTE FUNCTION set_updated_at();

-- +goose Down
DROP TRIGGER IF EXISTS video_statistics_set_updated_at ON video_statistics;
DROP TRIGGER IF EXISTS videos_set_updated_at ON videos;
DROP FUNCTION IF EXISTS set_updated_at();
DROP TABLE IF EXISTS video_statistics;
DROP INDEX IF EXISTS idx_videos_author_id;
DROP TABLE IF EXISTS videos;
