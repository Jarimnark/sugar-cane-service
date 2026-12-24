-- +goose Up
-- Lets the temporary MCP sampling tools (sample_adjust_visits) take back the
-- view events they inserted. Harmless to keep after those tools are removed.
GRANT DELETE ON game_events TO app;

-- +goose Down
REVOKE DELETE ON game_events FROM app;
