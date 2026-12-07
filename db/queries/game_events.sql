-- name: RecordGameEvent :one
-- Inserts the event unless the same viewer already recorded the same kind for
-- this game in the last 30 minutes. Returns no rows when it was a duplicate.
INSERT INTO game_events (game_id, kind, viewer_key, user_id)
SELECT sqlc.arg(game_id)::uuid, sqlc.arg(kind)::text, sqlc.arg(viewer_key)::text, sqlc.narg(user_id)::uuid
WHERE NOT EXISTS (
    SELECT 1 FROM game_events e
    WHERE e.game_id = sqlc.arg(game_id)::uuid
      AND e.kind = sqlc.arg(kind)::text
      AND e.viewer_key = sqlc.arg(viewer_key)::text
      AND e.created_at > now() - interval '30 minutes'
)
RETURNING id;

-- name: GetHomeTrendingRecent :many
-- Published games ranked by views in the last 7 days; games with no recent
-- views fall back to their all-time visit_count so the row is never empty.
SELECT g.* FROM games g
LEFT JOIN (
    SELECT game_id, count(*) AS views
    FROM game_events
    WHERE kind = 'view' AND created_at > now() - interval '7 days'
    GROUP BY game_id
) r ON r.game_id = g.id
WHERE g.status = 'published'
ORDER BY COALESCE(r.views, 0) DESC, g.visit_count DESC, g.created_at DESC
LIMIT sqlc.arg(row_limit)::int;
