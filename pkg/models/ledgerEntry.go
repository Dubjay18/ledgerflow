package models

import (
	"time"

	"github.com/google/uuid"
)

type DIRECTION = int

const (
	CREDIT DIRECTION = iota
	DEBIT
)

type LedgerEntry struct {
	ID            uuid.UUID `json:"id"`
	Amount        int64     `json:"amount"`
	Seq           int64     `json:"seq"`
	TransactionID string    `json:"transaction_id"`
	Description   string    `json:"description"`
	Direction     DIRECTION `json:"direction"`
	AccountID     uuid.UUID `json:"account_id"`
	Timestamp     time.Time `json:"timestamp"`
}
