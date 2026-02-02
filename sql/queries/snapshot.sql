-- name: CreateBalanceSnapshot :exec
INSERT INTO balance_snapshots (account_id, balance, as_of_ledger_entry_id, as_of_ledger_entry_seq, updated_at)
VALUES ($1, $2, $3, $4, $5);

-- name: GetBalanceSnapshot :one
SELECT account_id, balance, as_of_ledger_entry_id, as_of_ledger_entry_seq, updated_at FROM balance_snapshots
WHERE account_id = $1
FOR UPDATE;

-- name: UpdateBalanceSnapshot :exec
UPDATE balance_snapshots
SET balance = $2, as_of_ledger_entry_id = $3, as_of_ledger_entry_seq = $4, updated_at = $5
WHERE account_id = $1;

-- name: DeleteBalanceSnapshot :exec
DELETE FROM balance_snapshots
WHERE account_id = $1;

-- name: ListBalanceSnapshots :many
SELECT account_id, balance, as_of_ledger_entry_id, as_of_ledger_entry_seq, updated_at FROM balance_snapshots
ORDER BY updated_at DESC
LIMIT $1 OFFSET $2;

-- name: UpsertBalanceSnapshot :exec
INSERT INTO balance_snapshots (account_id, balance, as_of_ledger_entry_id, as_of_ledger_entry_seq, updated_at)
VALUES ($1, $2, $3, $4, $5)
ON CONFLICT (account_id) DO UPDATE SET
    balance = EXCLUDED.balance,
    as_of_ledger_entry_id = EXCLUDED.as_of_ledger_entry_id,
    as_of_ledger_entry_seq = EXCLUDED.as_of_ledger_entry_seq,
    updated_at = EXCLUDED.updated_at;
    