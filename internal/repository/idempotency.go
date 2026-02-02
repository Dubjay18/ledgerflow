package repository

import (
	"context"

	"github.com/Dubjay18/ledgerflow/internal/db"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

type idempotencyRepository struct {
	db db.DBTX
	q  *db.Queries
}

func NewIdempotencyRepository(dbConn db.DBTX) IdempotencyRepository {
	return &idempotencyRepository{
		db: dbConn,
		q:  db.New(),
	}
}

func (r *idempotencyRepository) Insert(ctx context.Context, entry *db.IdempotencyKey) error {
	params := &db.InsertIdempotencyKeyParams{
		Key:           entry.Key,
		TransactionID: entry.TransactionID,
	}
	return r.q.InsertIdempotencyKey(ctx, r.db, params)
}

func (r *idempotencyRepository) GetIdempotencyByTransactionID(ctx context.Context, transactionID string) (*db.IdempotencyKey, error) {
	uuidID, err := uuid.Parse(transactionID)
	if err != nil {
		return nil, err
	}

	pgID := pgtype.UUID{Bytes: uuidID, Valid: true}

	return r.q.GetIdempotencyKeyByTransactionID(ctx, r.db, pgID)
}

func (r *idempotencyRepository) GetIdempotency(ctx context.Context, key string) (*db.IdempotencyKey, error) {
	return r.q.GetIdempotencyKey(ctx, r.db, key)
}
