-- name: CreateTransaction :one
INSERT INTO transactions (id, created_at)
VALUES ($1, $2)
RETURNING id, created_at;

-- name: GetTransaction :one
SELECT id, created_at FROM transactions
WHERE id = $1;

-- name: ListTransactions :many
SELECT id, created_at FROM transactions
ORDER BY created_at DESC
LIMIT $1 OFFSET $2;

-- name: CreateLedgerEntry :one
INSERT INTO ledger_entries (id, amount, account_id, transaction_id, description, direction, timestamp)
VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING id, seq, amount, account_id, transaction_id, description, direction, timestamp;

-- name: GetLedgerEntry :one
SELECT id, seq, amount, account_id, transaction_id, description, direction, timestamp
FROM ledger_entries
WHERE id = $1;

-- name: GetLedgerEntriesByTransaction :many
SELECT id, seq, amount, account_id, transaction_id, description, direction, timestamp
FROM ledger_entries
WHERE transaction_id = $1
ORDER BY timestamp ASC;

-- name: GetLedgerEntriesByAccount :many
SELECT id, seq, amount, account_id, transaction_id, description, direction, timestamp
FROM ledger_entries
WHERE account_id = $1
ORDER BY seq ASC;

-- name: GetLedgerEntriesAfter :many
SELECT id, seq, amount, account_id, transaction_id, description, direction, timestamp
FROM ledger_entries
WHERE account_id = $1 AND seq > $2
ORDER BY seq ASC;

-- name: ListLedgerEntries :many
SELECT id, seq, amount, account_id, transaction_id, description, direction, timestamp
FROM ledger_entries
ORDER BY timestamp DESC
LIMIT $1 OFFSET $2;

-- name: UpdateLedgerEntry :one
UPDATE ledger_entries
SET amount = $2, account_id = $3, description = $4, direction = $5, timestamp = $6
WHERE id = $1
RETURNING id, seq, amount, account_id, transaction_id, description, direction, timestamp;

-- name: DeleteLedgerEntry :exec
DELETE FROM ledger_entries
WHERE id = $1;

-- name: GetMaxLedgerEntryForAccount :one
SELECT id, seq, amount, account_id, transaction_id, description, direction, timestamp
FROM ledger_entries
WHERE account_id = $1
ORDER BY seq DESC
LIMIT 1;

-- name: SumLedgerEntriesUpTo :one
SELECT COALESCE(SUM(amount * CASE WHEN direction = 0 THEN 1 ELSE -1 END), 0) AS total
FROM ledger_entries
WHERE account_id = $1 AND seq <= $2;