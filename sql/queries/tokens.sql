-- name: CreateRefreshToken :one
INSERT INTO refresh_tokens(
    token,
    created_at,
    updated_at,
    user_id,
    expires_at
 ) VALUES ($1,$2,$3,$4,$5)
RETURNING *;

-- name: RevokeToken :exec
UPDATE refresh_tokens SET revoked_at=$1 WHERE token=$2;

-- name: GetRefreshToken :one
SELECT * from refresh_tokens rt INNER JOIN users u ON rt.user_id = u.id WHERE token=$1;
