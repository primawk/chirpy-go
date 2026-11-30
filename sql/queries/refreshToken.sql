-- name: GetUserFromRefreshToken :one
SELECT
    *
FROM
    refresh_tokens
WHERE
    token = $1;

-- name: PostRevokeToken :exec
UPDATE 
    refresh_tokens 
SET 
    revoked_at = $1, updated_at = $1 
WHERE 
    token = $2;
