package repository

import (
	"context"
	"time"

	"github.com/Dubjay18/ledgerflow/internal/db"
	"github.com/Dubjay18/ledgerflow/pkg/models"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

type transactionRepository struct {
	db db.DBTX
	q  *db.Queries
}

func NewTransactionRepository(dbConn db.DBTX) TransactionRepository {
	return &transactionRepository{
		db: dbConn,
		q:  db.New(),
	}
}

func (r *transactionRepository) Create(ctx context.Context, tx *models.Transaction) error {
	if tx.ID == uuid.Nil {
		tx.ID = uuid.New()
	}
	if tx.CreatedAt.IsZero() {
		tx.CreatedAt = time.Now()
	}

	pgID := pgtype.UUID{Bytes: tx.ID, Valid: true}
	pgCreatedAt := pgtype.Timestamptz{Time: tx.CreatedAt, Valid: true}

	_, err := r.q.CreateTransaction(ctx, r.db, &db.CreateTransactionParams{
		ID:        pgID,
		CreatedAt: pgCreatedAt,
	})
	return err
}

func (r *transactionRepository) GetByID(ctx context.Context, id string) (*models.Transaction, error) {
	uuidID, err := uuid.Parse(id)
	if err != nil {
		return nil, err
	}

	pgID := pgtype.UUID{Bytes: uuidID, Valid: true}

	dbTx, err := r.q.GetTransaction(ctx, r.db, pgID)
	if err != nil {
		return nil, err
	}

	return &models.Transaction{
		ID:        dbTx.ID.Bytes,
		CreatedAt: dbTx.CreatedAt.Time,
	}, nil
}

func (r *transactionRepository) List(ctx context.Context, limit, offset int) ([]*models.Transaction, error) {
	dbTxs, err := r.q.ListTransactions(ctx, r.db, &db.ListTransactionsParams{
		Limit:  int32(limit),
		Offset: int32(offset),
	})
	if err != nil {
		return nil, err
	}

	txs := make([]*models.Transaction, len(dbTxs))
	for i, dbTx := range dbTxs {
		txs[i] = &models.Transaction{
			ID:        dbTx.ID.Bytes,
			CreatedAt: dbTx.CreatedAt.Time,
		}
	}

	return txs, nil
}
