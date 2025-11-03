-- name: CreateRefreshToken :one

INSERT INTO refresh_tokens (id, created_at, updated_at, token, user_id, expires_at, revoked_at)
VALUES (
  $1, $2, $3, $4, $5, $6, $7
)
RETURNING *;

-- name: GetRefreshTokenByToken :one
SELECT id, created_at, updated_at, token, user_id, expires_at, revoked_at FROM refresh_tokens WHERE token = $1;

-- name: GetUserFromRefreshToken :one
SELECT user_id FROM refresh_tokens WHERE token = $1;

-- name: UpdateRefreshToken :one
UPDATE refresh_tokens SET revoked_at = $1, updated_at = $2 WHERE token = $3 RETURNING *;
