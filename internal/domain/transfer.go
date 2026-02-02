package domain

import (
	"time"

	"github.com/google/uuid"
)

// TransferStatus represents the status of a transfer
type TransferStatus string

const (
	TransferStatusPending   TransferStatus = "pending"
	TransferStatusCompleted TransferStatus = "completed"
	TransferStatusFailed    TransferStatus = "failed"
)

// Direction represents the direction of a ledger entry
type Direction int

const (
	CREDIT Direction = iota
	DEBIT
)

// String returns the string representation of the direction
func (d Direction) String() string {
	switch d {
	case CREDIT:
		return "credit"
	case DEBIT:
		return "debit"
	default:
		return "unknown"
	}
}

// Multiplier returns 1 for CREDIT (adds to balance) and -1 for DEBIT (subtracts from balance)
func (d Direction) Multiplier() int64 {
	if d == CREDIT {
		return 1
	}
	return -1
}

// Transaction represents a financial transaction
type Transaction struct {
	ID        uuid.UUID
	CreatedAt time.Time
}

// LedgerEntry represents a single entry in the ledger
type LedgerEntry struct {
	ID            uuid.UUID
	Seq           int64
	Amount        int64
	AccountID     uuid.UUID
	TransactionID string
	Description   string
	Direction     Direction
	Timestamp     time.Time
}

// BalanceSnapshot represents a point-in-time balance for an account
type BalanceSnapshot struct {
	AccountID          uuid.UUID
	Balance            int64
	AsOfLedgerEntryID  uuid.UUID
	AsOfLedgerEntrySeq int64
	UpdatedAt          time.Time
}

// TransferRequest contains the data needed to perform a transfer
type TransferRequest struct {
	FromAccountID  string
	ToAccountID    string
	Amount         int64
	Description    string
	IdempotencyKey string
}

// Validate validates the transfer request
func (r *TransferRequest) Validate() error {
	ve := NewValidationError()

	if r.FromAccountID == "" {
		ve.Add("from_account_id", "from account ID is required")
	}
	if r.ToAccountID == "" {
		ve.Add("to_account_id", "to account ID is required")
	}
	if r.FromAccountID != "" && r.FromAccountID == r.ToAccountID {
		ve.Add("to_account_id", "cannot transfer to the same account")
	}
	if r.Amount <= 0 {
		ve.Add("amount", "amount must be positive")
	}
	if r.IdempotencyKey == "" {
		ve.Add("idempotency_key", "idempotency key is required")
	}

	if ve.HasErrors() {
		return ve
	}
	return nil
}

type TransferResult struct {
	TransactionID uuid.UUID
	FromAccountID uuid.UUID
	ToAccountID   uuid.UUID
	Amount        int64
	Description   string
	CreatedAt     time.Time
}

type ReconciliationResult struct {
	AccountID       uuid.UUID
	SnapshotBalance int64
	LedgerBalance   int64
	AsOfLedgerEntry uuid.UUID
	Difference      int64
}

func (r *ReconciliationResult) HasDiscrepancy() bool {
	return r.Difference != 0
}
