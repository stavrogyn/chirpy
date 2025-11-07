-- name: CreateUser :one

INSERT INTO users (id, created_at, updated_at, email, hashed_password)
VALUES (
  $1, $2, $3, $4, $5
)
RETURNING *;

-- name: DeleteAllUsers :exec
DELETE FROM users;

-- name: GetUserByEmail :one
SELECT id, created_at, updated_at, email, hashed_password, is_chirpy_red FROM users
WHERE email = $1;

-- name: UpdateUserByID :one
UPDATE users SET email = $1, hashed_password = $2, updated_at = $3 WHERE id = $4 RETURNING *;

-- name: GetUserByID :one
SELECT id, created_at, updated_at, email, hashed_password, is_chirpy_red FROM users
WHERE id = $1;

-- name: UpdateUserIsChirpyRedByID :exec
UPDATE users SET is_chirpy_red = $1 WHERE id = $2;
