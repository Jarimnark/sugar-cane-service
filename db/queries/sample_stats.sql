-- TEMPORARY: queries for the MCP sampling tools (internal/mcp/hopbu/sample.go).
-- Remove this file with those tools once sampling is done.

-- name: SampleGetGameStats :one
-- One game by id or slug with its counters and 7-day views.
SELECT g.id, g.slug, g.name, g.status, g.like_count, g.visit_count,
       (SELECT count(*) FROM game_events e
         WHERE e.game_id = g.id AND e.kind = 'view' AND e.created_at > now() - interval '7 days')::int AS views_7d,
       (SELECT count(*) FROM game_events e
         WHERE e.game_id = g.id AND e.kind = 'view' AND e.viewer_key = 'mcp-sample')::int AS sample_views
FROM games g
WHERE g.id::text = sqlc.arg(ref)::text OR g.slug = sqlc.arg(ref)::text
LIMIT 1;

-- name: SampleListGameStats :many
SELECT g.id, g.slug, g.name, g.status, g.like_count, g.visit_count,
       COALESCE(r.views, 0)::int AS views_7d
FROM games g
LEFT JOIN (
    SELECT game_id, count(*) AS views FROM game_events
    WHERE kind = 'view' AND created_at > now() - interval '7 days'
    GROUP BY game_id
) r ON r.game_id = g.id
ORDER BY g.status DESC, g.like_count DESC, g.name
LIMIT sqlc.arg(row_limit)::int;

-- name: SampleAdjustLikeCount :exec
UPDATE games SET like_count = GREATEST(like_count + sqlc.arg(delta)::int, 0) WHERE id = sqlc.arg(id);

-- name: SampleAdjustVisitCount :exec
UPDATE games SET visit_count = GREATEST(visit_count + sqlc.arg(delta)::int, 0) WHERE id = sqlc.arg(id);

-- name: SampleInsertViewEvents :execrows
-- n view events tagged viewer_key 'mcp-sample', spread at random over the
-- last spread_hours (0 = all now). They count toward 7-day Trending.
INSERT INTO game_events (game_id, kind, viewer_key, created_at)
SELECT sqlc.arg(game_id)::uuid, 'view', 'mcp-sample',
       now() - random() * make_interval(hours => sqlc.arg(spread_hours)::int)
FROM generate_series(1, sqlc.arg(n)::int);

-- name: SampleDeleteViewEvents :execrows
-- Deletes up to n of the newest sample view events of a game.
DELETE FROM game_events WHERE id IN (
    SELECT e.id FROM game_events e
    WHERE e.game_id = sqlc.arg(game_id)::uuid AND e.kind = 'view' AND e.viewer_key = 'mcp-sample'
    ORDER BY e.created_at DESC
    LIMIT sqlc.arg(n)::int
);
