package repository

import (
	"context"
	"time"

	"github.com/Dubjay18/ledgerflow/internal/db"
	"github.com/Dubjay18/ledgerflow/pkg/models"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

type balanceSnapshotRepository struct {
	db db.DBTX
	q  *db.Queries
}

func NewBalanceSnapshotRepository(dbConn db.DBTX) BalanceSnapshotRepository {
	return &balanceSnapshotRepository{
		db: dbConn,
		q:  db.New(),
	}
}

func (r *balanceSnapshotRepository) Create(ctx context.Context, snapshot *models.BalanceSnapshot) error {
	if snapshot.UpdatedAt.IsZero() {
		snapshot.UpdatedAt = time.Now()
	}

	pgAccountID := pgtype.UUID{Bytes: snapshot.AccountID, Valid: true}
	pgAsOf := pgtype.UUID{Bytes: snapshot.AsOfLedgerEntryID, Valid: true}
	pgAsOfSeq := snapshot.AsOfLedgerEntrySeq
	pgUpdatedAt := pgtype.Timestamp{Time: snapshot.UpdatedAt, Valid: true}

	return r.q.CreateBalanceSnapshot(ctx, r.db, &db.CreateBalanceSnapshotParams{
		AccountID:          pgAccountID,
		Balance:            snapshot.Balance,
		AsOfLedgerEntryID:  pgAsOf,
		AsOfLedgerEntrySeq: pgAsOfSeq,
		UpdatedAt:          pgUpdatedAt,
	})
}

func (r *balanceSnapshotRepository) GetByAccountID(ctx context.Context, accountID string) (*models.BalanceSnapshot, error) {
	uid, err := uuid.Parse(accountID)
	if err != nil {
		return nil, err
	}
	pgAccountID := pgtype.UUID{Bytes: uid, Valid: true}

	dbSnap, err := r.q.GetBalanceSnapshot(ctx, r.db, pgAccountID)
	if err != nil {
		return nil, err
	}

	return r.convertDBSnapshotToModel(dbSnap), nil
}

func (r *balanceSnapshotRepository) Update(ctx context.Context, snapshot *models.BalanceSnapshot) error {
	if snapshot.UpdatedAt.IsZero() {
		snapshot.UpdatedAt = time.Now()
	}

	pgAccountID := pgtype.UUID{Bytes: snapshot.AccountID, Valid: true}
	pgAsOf := pgtype.UUID{Bytes: snapshot.AsOfLedgerEntryID, Valid: true}
	pgAsOfSeq := snapshot.AsOfLedgerEntrySeq
	pgUpdatedAt := pgtype.Timestamp{Time: snapshot.UpdatedAt, Valid: true}

	return r.q.UpdateBalanceSnapshot(ctx, r.db, &db.UpdateBalanceSnapshotParams{
		AccountID:          pgAccountID,
		Balance:            snapshot.Balance,
		AsOfLedgerEntryID:  pgAsOf,
		AsOfLedgerEntrySeq: pgAsOfSeq,
		UpdatedAt:          pgUpdatedAt,
	})
}

func (r *balanceSnapshotRepository) Delete(ctx context.Context, accountID string) error {
	uid, err := uuid.Parse(accountID)
	if err != nil {
		return err
	}
	pgAccountID := pgtype.UUID{Bytes: uid, Valid: true}

	return r.q.DeleteBalanceSnapshot(ctx, r.db, pgAccountID)
}

func (r *balanceSnapshotRepository) List(ctx context.Context, limit, offset int) ([]*models.BalanceSnapshot, error) {
	dbSnaps, err := r.q.ListBalanceSnapshots(ctx, r.db, &db.ListBalanceSnapshotsParams{
		Limit:  int32(limit),
		Offset: int32(offset),
	})
	if err != nil {
		return nil, err
	}

	snaps := make([]*models.BalanceSnapshot, len(dbSnaps))
	for i, s := range dbSnaps {
		snaps[i] = r.convertDBSnapshotToModel(s)
	}
	return snaps, nil
}

func (r *balanceSnapshotRepository) Upsert(ctx context.Context, snapshot *models.BalanceSnapshot) error {
	if snapshot.UpdatedAt.IsZero() {
		snapshot.UpdatedAt = time.Now()
	}

	pgAccountID := pgtype.UUID{Bytes: snapshot.AccountID, Valid: true}
	pgAsOf := pgtype.UUID{Bytes: snapshot.AsOfLedgerEntryID, Valid: true}
	pgAsOfSeq := snapshot.AsOfLedgerEntrySeq
	pgUpdatedAt := pgtype.Timestamp{Time: snapshot.UpdatedAt, Valid: true}

	return r.q.UpsertBalanceSnapshot(ctx, r.db, &db.UpsertBalanceSnapshotParams{
		AccountID:          pgAccountID,
		Balance:            snapshot.Balance,
		AsOfLedgerEntryID:  pgAsOf,
		AsOfLedgerEntrySeq: pgAsOfSeq,
		UpdatedAt:          pgUpdatedAt,
	})
}

func (r *balanceSnapshotRepository) convertDBSnapshotToModel(dbSnap *db.BalanceSnapshot) *models.BalanceSnapshot {
	return &models.BalanceSnapshot{
		AccountID:          dbSnap.AccountID.Bytes,
		Balance:            dbSnap.Balance,
		AsOfLedgerEntryID:  dbSnap.AsOfLedgerEntryID.Bytes,
		AsOfLedgerEntrySeq: dbSnap.AsOfLedgerEntrySeq,
		UpdatedAt:          dbSnap.UpdatedAt.Time,
	}
}
