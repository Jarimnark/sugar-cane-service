-- +goose Up
-- +goose StatementBegin

-- Site feedback from the "send us feedback" form: ideas, and requests to list
-- a game (kind 'listing', which always carries a contact so the team can
-- reply). Guests can send it too, so user_id is optional.
CREATE TABLE feedback (
    id          UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    kind        TEXT        NOT NULL CHECK (kind IN ('idea', 'listing')),
    message     TEXT        NOT NULL,
    contact     TEXT        NOT NULL DEFAULT '',
    page        TEXT        NOT NULL DEFAULT '',
    user_id     UUID        REFERENCES users (id) ON DELETE SET NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_feedback_created_at ON feedback (created_at DESC);

-- UPDATE: account deletion clears user_id.
GRANT SELECT, INSERT, UPDATE ON feedback TO app;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE feedback;
-- +goose StatementEnd
