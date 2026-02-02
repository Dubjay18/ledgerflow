-- Create transactions table
CREATE TABLE IF NOT EXISTS transactions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Create ledger_entries table
CREATE TABLE IF NOT EXISTS ledger_entries (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    seq BIGSERIAL NOT NULL,
    amount BIGINT NOT NULL,
    account_id UUID NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
    transaction_id UUID NOT NULL REFERENCES transactions(id) ON DELETE CASCADE,
    description TEXT,
    direction INTEGER NOT NULL CHECK (direction IN (0, 1)), -- 0 = CREDIT, 1 = DEBIT
    timestamp TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Create accounts table
CREATE TABLE IF NOT EXISTS accounts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    owner_name TEXT NOT NULL,
    status INTEGER NOT NULL DEFAULT 1 CHECK (status IN (0, 1)), -- 0 = INACTIVE, 1 = ACTIVE
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    closed_at TIMESTAMP WITH TIME ZONE NULL
);

-- Create snapshots table
CREATE TABLE IF NOT EXISTS balance_snapshots (
    account_id UUID PRIMARY KEY,
    balance BIGINT NOT NULL,
    as_of_ledger_entry_id UUID NULL,
    as_of_ledger_entry_seq BIGINT NOT NULL DEFAULT 0,
    updated_at TIMESTAMP NOT NULL
);

-- Create idempotency_keys table
CREATE TABLE IF NOT EXISTS idempotency_keys (
    key TEXT PRIMARY KEY,
    transaction_id UUID NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT NOW()
);

-- Create reconciliation_result table
CREATE TABLE IF NOT EXISTS reconciliation_results (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    account_id UUID NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
    snapshot_balance BIGINT NOT NULL,
    ledger_balance BIGINT NOT NULL,
    difference BIGINT NOT NULL,
    as_of_ledger_entry UUID NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT NOW()
);

-- Create indexes for better performance
CREATE INDEX IF NOT EXISTS idx_ledger_entries_transaction_id ON ledger_entries(transaction_id);
CREATE INDEX IF NOT EXISTS idx_ledger_entries_account_id ON ledger_entries(account_id);
CREATE INDEX IF NOT EXISTS idx_ledger_entries_timestamp ON ledger_entries(timestamp);
CREATE INDEX IF NOT EXISTS idx_ledger_entries_seq ON ledger_entries(seq);
CREATE INDEX IF NOT EXISTS idx_transactions_created_at ON transactions(created_at);
CREATE INDEX IF NOT EXISTS idx_accounts_created_at ON accounts(created_at);
CREATE INDEX IF NOT EXISTS idx_balance_snapshots_updated_at ON balance_snapshots(updated_at);
CREATE INDEX IF NOT EXISTS idx_balance_snapshots_seq ON balance_snapshots(as_of_ledger_entry_seq);
-- Create unique index on idempotency_keys key
CREATE UNIQUE INDEX IF NOT EXISTS idx_idempotency_keys_key ON idempotency_keys(key);
CREATE INDEX IF NOT EXISTS idx_reconciliation_results_account_id ON reconciliation_results(account_id);
CREATE INDEX IF NOT EXISTS idx_reconciliation_results_created_at ON reconciliation_results(created_at);
CREATE INDEX IF NOT EXISTS idx_reconciliation_results_as_of_ledger_entry ON reconciliation_results(as_of_ledger_entry);
-- End of schema file