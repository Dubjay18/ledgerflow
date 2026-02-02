package repository

import (
	"context"

	"github.com/Dubjay18/ledgerflow/internal/db"
	"github.com/Dubjay18/ledgerflow/pkg/models"
	"github.com/google/uuid"
)

type TransactionRepository interface {
	Create(ctx context.Context, tx *models.Transaction) error
	GetByID(ctx context.Context, id string) (*models.Transaction, error)
	List(ctx context.Context, limit, offset int) ([]*models.Transaction, error)
}

type LedgerEntryRepository interface {
	Create(ctx context.Context, entry *models.LedgerEntry) error
	GetByID(ctx context.Context, id string) (*models.LedgerEntry, error)
	GetByTransactionID(ctx context.Context, transactionID string) ([]*models.LedgerEntry, error)
	GetByAccountID(ctx context.Context, accountID string) ([]*models.LedgerEntry, error)
	GetByAccountIDAfter(ctx context.Context, accountID string, seq int64) ([]*models.LedgerEntry, error)
	List(ctx context.Context, limit, offset int) ([]*models.LedgerEntry, error)
	Update(ctx context.Context, entry *models.LedgerEntry) error
	Delete(ctx context.Context, id string) error
	MaxEntryForAccount(ctx context.Context, accountID string) (*models.LedgerEntry, error)
	SumEntriesUpTo(ctx context.Context, accountID string, seq int64) (int64, error)
}

type BalanceSnapshotRepository interface {
	Create(ctx context.Context, snapshot *models.BalanceSnapshot) error
	GetByAccountID(ctx context.Context, accountID string) (*models.BalanceSnapshot, error)
	Update(ctx context.Context, snapshot *models.BalanceSnapshot) error
	Delete(ctx context.Context, accountID string) error
	List(ctx context.Context, limit, offset int) ([]*models.BalanceSnapshot, error)
	Upsert(ctx context.Context, snapshot *models.BalanceSnapshot) error
}

type IdempotencyRepository interface {
	Insert(ctx context.Context, entry *db.IdempotencyKey) error
	GetIdempotencyByTransactionID(ctx context.Context, transactionID string) (*db.IdempotencyKey, error)
	GetIdempotency(ctx context.Context, key string) (*db.IdempotencyKey, error)
}

type ReconciliationResultRepository interface {
	Create(ctx context.Context, result *db.ReconciliationResult) error
	GetByID(ctx context.Context, id string) (*db.ReconciliationResult, error)
	GetByAccountID(ctx context.Context, accountID string, limit, offset int) ([]*db.ReconciliationResult, error)
	List(ctx context.Context, limit, offset int) ([]*db.ReconciliationResult, error)
}

type AccountRepository interface {
	Create(ctx context.Context, account *db.Account) (*db.Account, error)
	GetAccount(ctx context.Context, id uuid.UUID) (*db.Account, error)
	GetByID(ctx context.Context, id string) (*db.Account, error)
	Delete(ctx context.Context, id uuid.UUID) error
	DeleteByID(ctx context.Context, id string) error
	List(ctx context.Context, limit, offset int) ([]*db.Account, error)
}
