-- name: InsertSavedGame :exec
INSERT INTO saved_games (user_id, game_id) VALUES ($1, $2) ON CONFLICT DO NOTHING;

-- name: DeleteSavedGame :exec
DELETE FROM saved_games WHERE user_id = $1 AND game_id = $2;

-- name: ListSavedGamesPage :many
-- My list: newest save first. Games unpublished since saving are left out.
SELECT sqlc.embed(g), sg.saved_at,
       EXISTS (SELECT 1 FROM game_likes l WHERE l.game_id = g.id AND l.user_id = sg.user_id) AS liked,
       COUNT(*) OVER ()::int AS total
FROM saved_games sg
JOIN games g ON g.id = sg.game_id
WHERE sg.user_id = sqlc.arg(user_id) AND g.status = 'published'
ORDER BY sg.saved_at DESC, g.id
LIMIT sqlc.arg(row_limit)::int OFFSET sqlc.arg(row_offset)::int;
