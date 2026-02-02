package repository

import (
	"context"

	"github.com/Dubjay18/ledgerflow/internal/db"
	"github.com/Dubjay18/ledgerflow/pkg/models"
)

type Repository struct {
	TransactionRepo    TransactionRepository
	LedgerEntryRepo    LedgerEntryRepository
	SnapshotRepo       BalanceSnapshotRepository
	IdempotencyRepo    IdempotencyRepository
	ReconciliationRepo ReconciliationResultRepository
	AccountRepo        AccountRepository
}

func NewRepository(database db.DBTX) *Repository {
	return &Repository{
		TransactionRepo:    NewTransactionRepository(database),
		LedgerEntryRepo:    NewLedgerEntryRepository(database),
		SnapshotRepo:       NewBalanceSnapshotRepository(database),
		IdempotencyRepo:    NewIdempotencyRepository(database),
		ReconciliationRepo: NewReconciliationResultRepository(database),
		AccountRepo:        NewAccountRepository(database),
	}
}

// CreateTransactionWithEntries creates a transaction and its associated ledger entries
func (r *Repository) CreateTransactionWithEntries(ctx context.Context, tx *models.Transaction, entries []*models.LedgerEntry) error {
	// In a real application, you'd want to use database transactions here
	// For now, we'll just create them sequentially

	if err := r.TransactionRepo.Create(ctx, tx); err != nil {
		return err
	}

	for _, entry := range entries {
		entry.TransactionID = tx.ID.String()
		if err := r.LedgerEntryRepo.Create(ctx, entry); err != nil {
			return err
		}
	}

	return nil
}

// GetTransactionWithEntries retrieves a transaction and all its ledger entries
func (r *Repository) GetTransactionWithEntries(ctx context.Context, transactionID string) (*models.Transaction, []*models.LedgerEntry, error) {
	tx, err := r.TransactionRepo.GetByID(ctx, transactionID)
	if err != nil {
		return nil, nil, err
	}

	entries, err := r.LedgerEntryRepo.GetByTransactionID(ctx, transactionID)
	if err != nil {
		return nil, nil, err
	}

	return tx, entries, nil
}
