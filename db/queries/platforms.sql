-- name: ListPlatforms :many
SELECT * FROM platforms ORDER BY name;

-- name: CountGamesByPlatform :many
SELECT p.id, p.name, p.slug, COUNT(ga.id)::int AS game_count
FROM platforms p
LEFT JOIN game_platforms gp ON gp.platform_id = p.id
LEFT JOIN games ga ON ga.id = gp.game_id AND ga.status = 'published'
GROUP BY p.id ORDER BY game_count DESC, p.name;
