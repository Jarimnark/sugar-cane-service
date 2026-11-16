-- +goose Up
-- +goose StatementBegin

-- One-time sync of games.dev with the owner's current display_name. Any game
-- whose dev got snapshotted from a previous display_name (e.g. the full Google
-- OAuth name before the user renamed themselves) is overwritten here.
--
-- Going forward, SettingService.UpdateMe cascades display_name changes into
-- games.dev so this stays consistent without requiring another migration.
UPDATE games g
SET dev = u.display_name
FROM users u
WHERE u.id = g.owner_id
  AND (g.dev IS NULL OR g.dev IS DISTINCT FROM u.display_name);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

-- No down path: we cannot reconstruct the pre-backfill values.

-- +goose StatementEnd
