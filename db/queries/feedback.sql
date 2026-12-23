-- name: InsertFeedback :one
INSERT INTO feedback (kind, message, contact, page, user_id)
VALUES (sqlc.arg(kind), sqlc.arg(message), sqlc.arg(contact), sqlc.arg(page), sqlc.narg(user_id))
RETURNING id;

-- name: ListFeedback :many
-- Newest first. An empty kind lists every kind.
SELECT id, kind, message, contact, page, (user_id IS NOT NULL)::boolean AS from_member, created_at
FROM feedback
WHERE sqlc.arg(kind)::text = '' OR kind = sqlc.arg(kind)::text
ORDER BY created_at DESC
LIMIT sqlc.arg(row_limit)::int;

-- name: DetachFeedbackFromUser :exec
-- Account deletion: keep the feedback but forget who sent it.
UPDATE feedback SET user_id = NULL WHERE user_id = $1;
