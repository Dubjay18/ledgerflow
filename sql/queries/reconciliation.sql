-- name: CreateReconciliationResult :exec
INSERT INTO reconciliation_results (account_id, snapshot_balance, ledger_balance, difference, as_of_ledger_entry)
VALUES ($1, $2, $3, $4, $5);

-- name: GetReconciliationResultByID :one
SELECT id, account_id, snapshot_balance, ledger_balance, difference, as_of_ledger_entry, created_at FROM reconciliation_results
WHERE id = $1;

-- name: GetReconciliationResultsByAccountID :many
SELECT id, account_id, snapshot_balance, ledger_balance, difference, as_of_ledger_entry, created_at FROM reconciliation_results
WHERE account_id = $1
ORDER BY created_at DESC
LIMIT $2 OFFSET $3;

-- name: GetAllReconciliationResults :many
SELECT id, account_id, snapshot_balance, ledger_balance, difference, as_of_ledger_entry, created_at
FROM reconciliation_results
ORDER BY created_at DESC
LIMIT $1 OFFSET $2;