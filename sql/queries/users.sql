-- name: CreateUser :one
INSERT
INTO users
    (id, email, hashed_password, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: DeleteAllUsers :exec
DELETE FROM users;

-- name: FindUserByEmail :one
SELECT * FROM users WHERE email=$1;

-- name: FindUserByID :one
SELECT * FROM users WHERE id=$1;

-- name: UpdateUser :exec
UPDATE users SET email=$1, hashed_password=$2 WHERE id=$3;

-- name: UpgradeUser :exec
UPDATE users SET is_chirpy_red=TRUE WHERE id=$1;