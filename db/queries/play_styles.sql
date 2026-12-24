-- name: ListPlayStyles :many
SELECT id, name, slug FROM play_styles ORDER BY sort ASC;

-- name: GetPlayStyleBySlug :one
SELECT id, name, slug FROM play_styles WHERE slug = $1;

-- name: CountGamesByPlayStyle :many
SELECT ps.id, ps.name, ps.slug, COUNT(ga.id)::int AS game_count
FROM play_styles ps
LEFT JOIN game_play_styles gps ON gps.play_style_id = ps.id
LEFT JOIN games ga ON ga.id = gps.game_id AND ga.status = 'published'
GROUP BY ps.id ORDER BY ps.sort;
