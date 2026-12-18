-- name: DeleteOAuthAccountByUserAndProvider :exec
DELETE FROM oauth_accounts WHERE user_id = $1 AND provider = $2;

-- name: AnonymizeUser :exec
-- Account deletion (PDPA): soft-deletes the row and wipes personal data.
-- The email becomes a unique placeholder so the UNIQUE constraint holds and
-- the real address is free for a brand-new account.
UPDATE users
SET email          = 'deleted+' || id::text || '@invalid',
    display_name   = sqlc.arg(display_name)::text,
    password_hash  = NULL,
    bio            = NULL,
    photo_url      = NULL,
    email_verified = FALSE,
    deleted_at     = NOW(),
    updated_at     = NOW()
WHERE id = sqlc.arg(id);

-- name: DeleteOAuthAccountsByUser :exec
DELETE FROM oauth_accounts WHERE user_id = $1;

-- name: ListOAuthAccountsByUser :many
SELECT * FROM oauth_accounts WHERE user_id = $1 ORDER BY created_at;

-- name: ListUserSessions :many
SELECT * FROM sessions
WHERE user_id = $1 AND expires_at > NOW()
ORDER BY last_used_at DESC;

-- name: DeleteUserSessionsExcept :exec
DELETE FROM sessions WHERE user_id = $1 AND id <> $2;
