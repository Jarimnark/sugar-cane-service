-- +goose Up
-- +goose StatementBegin

-- Timestamped game page views and Play clicks. Feeds 7-day Trending (D33)
-- and, later, owner analytics. visit_count on games stays as the all-time total.
CREATE TABLE game_events (
    id          BIGSERIAL PRIMARY KEY,
    game_id     UUID        NOT NULL REFERENCES games (id) ON DELETE CASCADE,
    kind        TEXT        NOT NULL CHECK (kind IN ('view', 'play')),
    viewer_key  TEXT        NOT NULL,
    user_id     UUID        REFERENCES users (id) ON DELETE SET NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_game_events_dedupe ON game_events (game_id, kind, viewer_key, created_at);
CREATE INDEX idx_game_events_kind_time ON game_events (kind, created_at);

GRANT SELECT, INSERT ON game_events TO app;
GRANT USAGE, SELECT ON SEQUENCE game_events_id_seq TO app;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE game_events;
-- +goose StatementEnd
