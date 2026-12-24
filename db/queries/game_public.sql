-- name: GetHomeMostLiked :many
SELECT * FROM games WHERE status = 'published' ORDER BY like_count DESC, created_at DESC LIMIT sqlc.arg(row_limit)::int;

-- name: GetHomeNew :many
SELECT * FROM games WHERE status = 'published' ORDER BY created_at DESC LIMIT sqlc.arg(row_limit)::int;

-- name: IncrementVisitCount :exec
UPDATE games SET visit_count = visit_count + 1 WHERE id = $1;

-- name: SuggestGames :many
-- Header search: art, name, developer and first genre for up to 5 matches.
-- words: the query split on spaces and LIKE-escaped; every word must match
-- the name, developer, pitch or a tag. Games whose name has every word come first.
SELECT g.id, g.slug, g.name, g.dev, g.banner_url,
       COALESCE((SELECT ge.name FROM game_genres gg JOIN genres ge ON ge.id = gg.genre_id
                 WHERE gg.game_id = g.id ORDER BY ge.name LIMIT 1), '')::text AS genre
FROM games g
WHERE g.status = 'published'
  AND cardinality(sqlc.arg(words)::text[]) > 0
  AND NOT EXISTS (SELECT 1 FROM unnest(sqlc.arg(words)::text[]) w WHERE NOT (
      g.name ILIKE '%' || w || '%'
      OR COALESCE(g.dev, '') ILIKE '%' || w || '%'
      OR g.pitch ILIKE '%' || w || '%'
      OR EXISTS (SELECT 1 FROM unnest(g.tags) t WHERE t ILIKE '%' || w || '%')))
ORDER BY CASE WHEN EXISTS (SELECT 1 FROM unnest(sqlc.arg(words)::text[]) w
                 WHERE g.name NOT ILIKE '%' || w || '%') THEN 1 ELSE 0 END, g.like_count DESC, g.id
LIMIT 5;

-- name: ListGamesFiltered :many
-- Within one filter the values are OR'd; different filters are AND'ed.
-- words: the search split on spaces and LIKE-escaped by the service; every word must
-- match the name, developer, pitch or a tag (Thai has no spaces, so each word is a
-- substring match). Games whose name has every word are listed first, then the sort.
SELECT sqlc.embed(g), COUNT(*) OVER ()::int AS total
FROM games g
WHERE g.status = 'published'
  AND (cardinality(sqlc.arg(genres)::text[]) = 0 OR EXISTS (
    SELECT 1 FROM game_genres gg JOIN genres ge ON ge.id = gg.genre_id
    WHERE gg.game_id = g.id AND ge.slug = ANY (sqlc.arg(genres)::text[])))
  AND (cardinality(sqlc.arg(platforms)::text[]) = 0 OR EXISTS (
    SELECT 1 FROM game_platforms gp JOIN platforms pl ON pl.id = gp.platform_id
    WHERE gp.game_id = g.id AND pl.slug = ANY (sqlc.arg(platforms)::text[])))
  AND (cardinality(sqlc.arg(play_styles)::text[]) = 0 OR EXISTS (
    SELECT 1 FROM game_play_styles gps JOIN play_styles ps ON ps.id = gps.play_style_id
    WHERE gps.game_id = g.id AND ps.slug = ANY (sqlc.arg(play_styles)::text[])))
  AND (cardinality(sqlc.arg(players)::text[]) = 0 OR g.players = ANY (sqlc.arg(players)::text[]))
  AND (sqlc.arg(tag)::text = '' OR EXISTS (
    SELECT 1 FROM unnest(g.tags) t WHERE lower(t) = lower(sqlc.arg(tag)::text)))
  AND NOT EXISTS (SELECT 1 FROM unnest(sqlc.arg(words)::text[]) w WHERE NOT (
      g.name ILIKE '%' || w || '%'
      OR COALESCE(g.dev, '') ILIKE '%' || w || '%'
      OR g.pitch ILIKE '%' || w || '%'
      OR EXISTS (SELECT 1 FROM unnest(g.tags) t WHERE t ILIKE '%' || w || '%')))
ORDER BY
  CASE WHEN EXISTS (SELECT 1 FROM unnest(sqlc.arg(words)::text[]) w
                 WHERE g.name NOT ILIKE '%' || w || '%') THEN 1 ELSE 0 END,
  CASE WHEN sqlc.arg(sort)::text = 'popular'    THEN g.visit_count END DESC NULLS LAST,
  CASE WHEN sqlc.arg(sort)::text = 'most_liked' THEN g.like_count  END DESC NULLS LAST,
  g.created_at DESC, g.id
LIMIT sqlc.arg(row_limit)::int OFFSET sqlc.arg(row_offset)::int;

-- name: GetRelatedGamesRanked :many
-- Games that share a tag or a genre with this one: most shared tags first,
-- then most shared genres, then likes. Unrelated games are never padded in.
SELECT sqlc.embed(g) FROM games g
CROSS JOIN LATERAL (
  SELECT cardinality(ARRAY(SELECT lower(t) FROM unnest(g.tags) t
                           INTERSECT SELECT lower(t) FROM unnest(sqlc.arg(tags)::text[]) t)) AS shared_tags,
         (SELECT count(*) FROM game_genres a JOIN game_genres b ON b.genre_id = a.genre_id
          WHERE a.game_id = g.id AND b.game_id = sqlc.arg(game_id)::uuid) AS shared_genres
) s
WHERE g.status = 'published' AND g.id <> sqlc.arg(game_id)::uuid
  AND (s.shared_tags > 0 OR s.shared_genres > 0)
ORDER BY s.shared_tags DESC, s.shared_genres DESC, g.like_count DESC, g.id
LIMIT sqlc.arg(row_limit)::int;

-- name: GetRelatedGames :many
SELECT * FROM games
WHERE status = 'published' AND id != $1::uuid AND tags && $2::text[]
ORDER BY like_count DESC LIMIT 6;

-- name: ListPublishedGamesByOwner :many
-- Developer profile: the person's published games, most liked first.
SELECT * FROM games
WHERE owner_id = $1 AND status = 'published'
ORDER BY like_count DESC, created_at DESC, id;
