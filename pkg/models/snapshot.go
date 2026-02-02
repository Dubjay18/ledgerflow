package models

import (
	"time"

	"github.com/google/uuid"
)

type BalanceSnapshot struct {
	AccountID          uuid.UUID
	Balance            int64
	AsOfLedgerEntryID  uuid.UUID
	AsOfLedgerEntrySeq int64
	UpdatedAt          time.Time
}
