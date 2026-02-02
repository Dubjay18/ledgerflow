package repository

import (
	"context"

	"github.com/Dubjay18/ledgerflow/internal/db"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

type reconciliationResultRepository struct {
	db db.DBTX
	q  *db.Queries
}

// NewReconciliationResultRepository creates a new instance of reconciliation result repository
func NewReconciliationResultRepository(database db.DBTX) ReconciliationResultRepository {
	return &reconciliationResultRepository{
		db: database,
		q:  db.New(),
	}
}

// Create inserts a new reconciliation result into the database
func (r *reconciliationResultRepository) Create(ctx context.Context, result *db.ReconciliationResult) error {
	params := &db.CreateReconciliationResultParams{
		AccountID:       result.AccountID,
		SnapshotBalance: result.SnapshotBalance,
		LedgerBalance:   result.LedgerBalance,
		Difference:      result.Difference,
		AsOfLedgerEntry: result.AsOfLedgerEntry,
	}
	return r.q.CreateReconciliationResult(ctx, r.db, params)
}

// GetByID retrieves a reconciliation result by its ID
func (r *reconciliationResultRepository) GetByID(ctx context.Context, id string) (*db.ReconciliationResult, error) {
	uuidID, err := uuid.Parse(id)
	if err != nil {
		return nil, err
	}
	pgID := pgtype.UUID{Bytes: uuidID, Valid: true}
	return r.q.GetReconciliationResultByID(ctx, r.db, pgID)
}

// GetByAccountID retrieves reconciliation results for a specific account with pagination
func (r *reconciliationResultRepository) GetByAccountID(ctx context.Context, accountID string, limit, offset int) ([]*db.ReconciliationResult, error) {
	uuidID, err := uuid.Parse(accountID)
	if err != nil {
		return nil, err
	}
	pgID := pgtype.UUID{Bytes: uuidID, Valid: true}
	params := &db.GetReconciliationResultsByAccountIDParams{
		AccountID: pgID,
		Limit:     int32(limit),
		Offset:    int32(offset),
	}
	return r.q.GetReconciliationResultsByAccountID(ctx, r.db, params)
}

// List retrieves all reconciliation results with pagination
func (r *reconciliationResultRepository) List(ctx context.Context, limit, offset int) ([]*db.ReconciliationResult, error) {
	params := &db.GetAllReconciliationResultsParams{
		Limit:  int32(limit),
		Offset: int32(offset),
	}
	return r.q.GetAllReconciliationResults(ctx, r.db, params)
}
