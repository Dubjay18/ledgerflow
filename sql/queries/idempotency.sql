-- name: InsertIdempotencyKey :exec
INSERT INTO idempotency_keys (key, transaction_id)
VALUES ($1, $2)
ON CONFLICT (key) DO NOTHING;

-- name: GetIdempotencyKey :one
SELECT key, transaction_id, created_at FROM idempotency_keys
WHERE key = $1;

-- name: GetAllIdempotencyKeys :many
SELECT key, transaction_id, created_at FROM idempotency_keys
ORDER BY created_at DESC
LIMIT $1 OFFSET $2;

-- name: GetIdempotencyKeyByTransactionID :one
SELECT key, transaction_id, created_at FROM idempotency_keys
WHERE transaction_id = $1;