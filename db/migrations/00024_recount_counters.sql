-- +goose Up
-- Data fix before production (plan 3.6). Safe to run again.

-- 1. The removed MCP sample tools tagged their view events 'mcp-sample' and
--    added the same number to visit_count: take both back. Sample visits that
--    were removed through the tool left no events, so those cannot be undone.
WITH s AS (
    SELECT game_id, count(*)::int AS n
    FROM game_events
    WHERE kind = 'view' AND viewer_key = 'mcp-sample'
    GROUP BY game_id
)
UPDATE games g SET visit_count = GREATEST(g.visit_count - s.n, 0)
FROM s WHERE g.id = s.game_id;

DELETE FROM game_events WHERE viewer_key = 'mcp-sample';

-- 2. Like counts become the real number of likes (fixes sample likes and any
--    drift from older code).
UPDATE games g SET like_count = c.n
FROM (
    SELECT g2.id, count(l.game_id)::int AS n
    FROM games g2 LEFT JOIN game_likes l ON l.game_id = g2.id
    GROUP BY g2.id
) c
WHERE g.id = c.id AND g.like_count <> c.n;

UPDATE game_comments gc SET like_count = c.n
FROM (
    SELECT gc2.id, count(l.comment_id)::int AS n
    FROM game_comments gc2 LEFT JOIN comment_likes l ON l.comment_id = gc2.id
    GROUP BY gc2.id
) c
WHERE gc.id = c.id AND gc.like_count <> c.n;

-- +goose Down
-- Data fix only; nothing to undo.
SELECT 1;
