-- name: CreateAccount :one
INSERT INTO accounts (id, owner_name, status, created_at, closed_at)
VALUES ($1, $2, $3, $4, $5)
RETURNING id, owner_name, status, created_at, closed_at;

-- name: GetAccount :one
SELECT id, owner_name, status, created_at, closed_at FROM accounts
WHERE id = $1;

-- name: ListAccounts :many
SELECT id, owner_name, status, created_at, closed_at FROM accounts
ORDER BY created_at DESC
LIMIT $1 OFFSET $2;

-- name: DeleteAccount :exec
DELETE FROM accounts
WHERE id = $1;

