-- name: ListPlayerCounts :many
SELECT id, name, slug FROM player_counts ORDER BY sort ASC;

-- name: GetPlayerCountBySlug :one
SELECT id, name, slug FROM player_counts WHERE slug = $1;

-- name: CountGamesByPlayers :many
SELECT pc.id, pc.name, pc.slug, COUNT(ga.id)::int AS game_count
FROM player_counts pc
LEFT JOIN games ga ON ga.players = pc.slug AND ga.status = 'published'
GROUP BY pc.id ORDER BY pc.sort;
