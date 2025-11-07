-- name: CreateChirp :one

INSERT INTO chirps (id, created_at, updated_at, body, user_id)
VALUES (
  $1, $2, $3, $4, $5
)
RETURNING *;

-- name: GetAllChirps :many
SELECT id, created_at, updated_at, body, user_id from chirps
ORDER BY 
    CASE WHEN sqlc.arg(sort_asc)::boolean THEN created_at END ASC,
    CASE WHEN NOT sqlc.arg(sort_asc)::boolean THEN created_at END DESC;

-- name: GetChirp :one
SELECT id, created_at, updated_at, body, user_id from chirps
WHERE id = $1;

-- name: DeleteChirpByID :exec
DELETE FROM chirps WHERE id = $1;

-- name: GetAllChirpsByAuthorID :many
SELECT id, created_at, updated_at, body, user_id from chirps
WHERE user_id = $1
ORDER BY 
    CASE WHEN sqlc.arg(sort_asc)::boolean THEN created_at END ASC,
    CASE WHEN NOT sqlc.arg(sort_asc)::boolean THEN created_at END DESC;
