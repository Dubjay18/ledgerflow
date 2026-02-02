package repository

import (
	"context"
	"time"

	"github.com/Dubjay18/ledgerflow/internal/db"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

type accountRepository struct {
	db db.DBTX
	q  *db.Queries
}

func NewAccountRepository(dbConn db.DBTX) AccountRepository {
	return &accountRepository{
		db: dbConn,
		q:  db.New(),
	}
}

func (r *accountRepository) Create(ctx context.Context, account *db.Account) (*db.Account, error) {
	if account.ID.Bytes == uuid.Nil {
		account.ID = pgtype.UUID{Bytes: uuid.New(), Valid: true}
	}
	if !account.CreatedAt.Valid {
		account.CreatedAt = pgtype.Timestamptz{Time: time.Now(), Valid: true}
	}

	return r.q.CreateAccount(ctx, r.db, &db.CreateAccountParams{
		ID:        account.ID,
		OwnerName: account.OwnerName,
		Status:    account.Status,
		CreatedAt: account.CreatedAt,
		ClosedAt:  account.ClosedAt,
	})
}

func (r *accountRepository) GetAccount(ctx context.Context, id uuid.UUID) (*db.Account, error) {
	pgID := pgtype.UUID{Bytes: id, Valid: true}
	return r.q.GetAccount(ctx, r.db, pgID)
}

// GetByID retrieves an account by ID (string format)
func (r *accountRepository) GetByID(ctx context.Context, id string) (*db.Account, error) {
	uuidID, err := uuid.Parse(id)
	if err != nil {
		return nil, err
	}

	return r.GetAccount(ctx, uuidID)
}

func (r *accountRepository) Delete(ctx context.Context, id uuid.UUID) error {
	pgID := pgtype.UUID{Bytes: id, Valid: true}
	return r.q.DeleteAccount(ctx, r.db, pgID)
}

// DeleteByID removes an account by ID (string format)
func (r *accountRepository) DeleteByID(ctx context.Context, id string) error {
	uuidID, err := uuid.Parse(id)
	if err != nil {
		return err
	}

	return r.Delete(ctx, uuidID)
}

func (r *accountRepository) List(ctx context.Context, limit, offset int) ([]*db.Account, error) {
	return r.q.ListAccounts(ctx, r.db, &db.ListAccountsParams{
		Limit:  int32(limit),
		Offset: int32(offset),
	})
}
