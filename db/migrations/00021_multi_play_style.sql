-- +goose Up
-- +goose StatementBegin

-- 1. Join table so a game can carry 1..3 play styles, mirroring game_genres
--    and game_platforms.
CREATE TABLE game_play_styles (
    game_id       UUID NOT NULL REFERENCES games (id)       ON DELETE CASCADE,
    play_style_id UUID NOT NULL REFERENCES play_styles (id) ON DELETE CASCADE,
    PRIMARY KEY (game_id, play_style_id)
);

CREATE INDEX idx_game_play_styles_game ON game_play_styles (game_id);

GRANT SELECT, INSERT, UPDATE, DELETE ON game_play_styles TO app;

-- 2. Backfill from the old single-value column into the join table.
INSERT INTO game_play_styles (game_id, play_style_id)
SELECT g.id, ps.id
FROM games g
JOIN play_styles ps ON ps.slug = g.play_style
WHERE g.play_style IS NOT NULL
ON CONFLICT DO NOTHING;

-- 3. Drop the FK, index, and column. The column was added in 00018.
ALTER TABLE games DROP CONSTRAINT IF EXISTS games_play_style_fk;
DROP INDEX IF EXISTS idx_games_play_style;
ALTER TABLE games DROP COLUMN play_style;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

ALTER TABLE games ADD COLUMN play_style VARCHAR(50);

-- Pick the lowest-sort style per game as the restored singular value.
UPDATE games g SET play_style = sub.slug
FROM (
    SELECT DISTINCT ON (gps.game_id) gps.game_id, ps.slug
    FROM game_play_styles gps
    JOIN play_styles ps ON ps.id = gps.play_style_id
    ORDER BY gps.game_id, ps.sort
) sub
WHERE g.id = sub.game_id;

ALTER TABLE games
    ADD CONSTRAINT games_play_style_fk
    FOREIGN KEY (play_style) REFERENCES play_styles (slug);

CREATE INDEX idx_games_play_style ON games (play_style);

DROP INDEX IF EXISTS idx_game_play_styles_game;
DROP TABLE game_play_styles;

-- +goose StatementEnd
