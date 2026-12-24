# Temporary MCP sampling tools (likes / visits)

Added 2026-12-14 to fill games with realistic like and visit numbers so the
rankings (Most liked, Popular, Trending) can be tested on staging. **Not a
product feature. Remove once sampling is done.**

## What they do

| Tool | Arguments | Changes |
|---|---|---|
| `sample_list_game_stats` | `limit` (optional, default 100) | Nothing. Lists games with `like_count`, `visit_count`, `views_7d`. |
| `sample_adjust_likes` | `game` (id or slug), `action` (`add`/`remove`), `count` (1-100000) | `games.like_count` (Most liked). No `game_likes` rows. |
| `sample_adjust_visits` | same, plus `spread_hours` (0-720, default 0) | `games.visit_count` (Popular). Adding also inserts `count` rows into `game_events` (`kind='view'`, `viewer_key='mcp-sample'`), spread at random over the last `spread_hours` (Trending = last 7 days). Removing deletes up to `count` of those sample rows. |

Counts never go below 0. They work on any game, not only the MCP account's.

## Remove the sample data (do this first, while the tools still exist)

Sample likes and visits are added straight onto the real counters, so they
cannot be told apart from real ones afterwards. Either:

- call `sample_adjust_likes` / `sample_adjust_visits` with `action: "remove"`
  and the same counts you added, or
- on the database, delete the sample view events (this only clears Trending,
  not the counters):

  ```sql
  DELETE FROM game_events WHERE viewer_key = 'mcp-sample';
  ```

If staging data does not matter, re-seeding the staging DB also works.

## Remove the code

1. Delete these files:
   - `internal/mcp/hopbu/sample.go`
   - `internal/mcp/hopbu/sample_test.go`
   - `cmd/api/mcp_sample.go`
   - `db/queries/sample_stats.sql`
2. `internal/mcp/hopbu/tools.go`:
   - remove the `Sampler Sampler` field (and its comment) from `Deps`;
   - make `Tools` return `baseTools(d)` again (or rename `baseTools` back to
     `Tools` and delete the wrapper).
3. `cmd/api/mcp.go`:
   - remove the `Sampler: mcpSampler{...}` line;
   - drop the `pool *pgxpool.Pool, q *sqlcgen.Queries` parameters of
     `newMCPHandler` and their imports.
4. `cmd/api/main.go`: call `newMCPHandler(cfg, devService, gameService, storageClient)`.
5. Regenerate sqlc and check:

   ```bash
   sqlc generate
   go build ./... && go vet ./... && go test ./...
   ```
6. Remove the three `sample_*` rows from the tools table in
   `docs/mcp-claude-desktop.md`, and delete this file.

**Keep** `db/migrations/00023_grant_delete_game_events.sql`. It is already
applied on staging; goose migrations are never deleted. The `DELETE` grant on
`game_events` is harmless. If you want it gone, add a new migration
`REVOKE DELETE ON game_events FROM app;` instead of editing 00023.

## Deploy

Staging deploys on every push to `develop` (`.github/workflows/deploy.yml`:
test → build image → `goose up` → restart). Push the removal to `develop` the
same way the tools were added.
