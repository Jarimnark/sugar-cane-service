-- name: CreateGame :one
INSERT INTO games (owner_id, slug, name, dev, pitch, description, bg, players, tags, video_links, screenshots, banner_url, link_web, link_android, link_ios)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15)
RETURNING *;

-- name: GetGameByID :one
SELECT * FROM games WHERE id = $1;

-- name: GetGameBySlug :one
SELECT * FROM games WHERE slug = $1;

-- name: ListPublishedGames :many
SELECT * FROM games WHERE status = 'published' ORDER BY created_at DESC;

-- name: ListGamesByOwner :many
-- My games: newest edit first.
SELECT * FROM games WHERE owner_id = $1 ORDER BY updated_at DESC, id;

-- name: ListOwnerGameGenres :many
SELECT gg.game_id, ge.id, ge.name, ge.slug FROM game_genres gg
JOIN genres ge ON ge.id = gg.genre_id
JOIN games g ON g.id = gg.game_id
WHERE g.owner_id = $1
ORDER BY ge.name;

-- name: UnpublishGamesByOwner :exec
-- Delete account: the person's games leave the shelf but stay restorable by support.
UPDATE games SET status = 'drafted', updated_at = NOW()
WHERE owner_id = $1 AND status = 'published';

-- name: UnpublishGame :one
UPDATE games SET status = 'drafted', updated_at = NOW()
WHERE id = $1 AND owner_id = $2
RETURNING *;

-- name: UpdateGame :one
UPDATE games
SET name         = $2,
    pitch        = $3,
    description  = $4,
    link_web     = $5,
    link_android = $6,
    link_ios     = $7,
    bg           = $8,
    players      = $9,
    tags         = $10,
    video_links  = $11,
    screenshots  = $12,
    banner_url   = $13,
    dev          = $14,
    updated_at   = NOW()
WHERE id = $1 AND owner_id = $15
RETURNING *;

-- name: PublishGame :one
UPDATE games SET status = 'published', updated_at = NOW()
WHERE id = $1 AND owner_id = $2
RETURNING *;

-- name: DeleteGame :execrows
DELETE FROM games WHERE id = $1 AND owner_id = $2;

-- name: UpdateGamesDevForOwner :exec
UPDATE games SET dev = $2, updated_at = NOW()
WHERE owner_id = $1;

-- name: DeleteGameGenres :exec
DELETE FROM game_genres WHERE game_id = $1;

-- name: InsertGameGenres :exec
INSERT INTO game_genres (game_id, genre_id)
SELECT $1, unnest($2::uuid[]);

-- name: DeleteGamePlatforms :exec
DELETE FROM game_platforms WHERE game_id = $1;

-- name: InsertGamePlatforms :exec
INSERT INTO game_platforms (game_id, platform_id)
SELECT $1, unnest($2::uuid[]);

-- name: GetGameGenres :many
SELECT g.id, g.name, g.slug FROM genres g
JOIN game_genres gg ON gg.genre_id = g.id
WHERE gg.game_id = $1;

-- name: GetGamePlatforms :many
SELECT p.id, p.name, p.slug FROM platforms p
JOIN game_platforms gp ON gp.platform_id = p.id
WHERE gp.game_id = $1;

-- name: DeleteGamePlayStyles :exec
DELETE FROM game_play_styles WHERE game_id = $1;

-- name: InsertGamePlayStyles :exec
INSERT INTO game_play_styles (game_id, play_style_id)
SELECT $1, unnest($2::uuid[]);

-- name: GetGamePlayStyles :many
SELECT ps.id, ps.name, ps.slug FROM play_styles ps
JOIN game_play_styles gps ON gps.play_style_id = ps.id
WHERE gps.game_id = $1
ORDER BY ps.sort;
