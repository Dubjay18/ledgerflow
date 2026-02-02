package repository

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/Dubjay18/ledgerflow/internal/db"
	"github.com/Dubjay18/ledgerflow/pkg/models"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

type ledgerEntryRepository struct {
	db db.DBTX
	q  *db.Queries
}

func NewLedgerEntryRepository(dbConn db.DBTX) LedgerEntryRepository {
	return &ledgerEntryRepository{
		db: dbConn,
		q:  db.New(),
	}
}

func (r *ledgerEntryRepository) Create(ctx context.Context, entry *models.LedgerEntry) error {
	if entry.ID == uuid.Nil {
		entry.ID = uuid.New()
	}
	if entry.Timestamp.IsZero() {
		entry.Timestamp = time.Now()
	}

	pgID := pgtype.UUID{Bytes: entry.ID, Valid: true}
	pgTransactionID := pgtype.UUID{Bytes: uuid.MustParse(entry.TransactionID), Valid: true}
	pgDescription := pgtype.Text{String: entry.Description, Valid: entry.Description != ""}

	created, err := r.q.CreateLedgerEntry(ctx, r.db, &db.CreateLedgerEntryParams{
		ID:            pgID,
		Amount:        entry.Amount,
		TransactionID: pgTransactionID,
		Description:   pgDescription,
		Direction:     int32(entry.Direction),
		Timestamp:     pgtype.Timestamptz{Time: entry.Timestamp, Valid: true},
	})
	if err != nil {
		return err
	}

	// propagate DB-assigned seq back into model
	if created != nil {
		entry.Seq = created.Seq
	}

	return nil
}

func (r *ledgerEntryRepository) GetByID(ctx context.Context, id string) (*models.LedgerEntry, error) {
	uuidID, err := uuid.Parse(id)
	if err != nil {
		return nil, err
	}

	pgID := pgtype.UUID{Bytes: uuidID, Valid: true}

	dbEntry, err := r.q.GetLedgerEntry(ctx, r.db, pgID)
	if err != nil {
		return nil, err
	}

	return r.convertDBEntryToModel(dbEntry), nil
}

func (r *ledgerEntryRepository) GetByTransactionID(ctx context.Context, transactionID string) ([]*models.LedgerEntry, error) {
	uuidTxID, err := uuid.Parse(transactionID)
	if err != nil {
		return nil, err
	}

	pgTxID := pgtype.UUID{Bytes: uuidTxID, Valid: true}

	dbEntries, err := r.q.GetLedgerEntriesByTransaction(ctx, r.db, pgTxID)
	if err != nil {
		return nil, err
	}

	entries := make([]*models.LedgerEntry, len(dbEntries))
	for i, dbEntry := range dbEntries {
		entries[i] = r.convertDBEntryToModel(dbEntry)
	}

	return entries, nil
}

func (r *ledgerEntryRepository) List(ctx context.Context, limit, offset int) ([]*models.LedgerEntry, error) {
	dbEntries, err := r.q.ListLedgerEntries(ctx, r.db, &db.ListLedgerEntriesParams{
		Limit:  int32(limit),
		Offset: int32(offset),
	})
	if err != nil {
		return nil, err
	}

	entries := make([]*models.LedgerEntry, len(dbEntries))
	for i, dbEntry := range dbEntries {
		entries[i] = r.convertDBEntryToModel(dbEntry)
	}

	return entries, nil
}

func (r *ledgerEntryRepository) Update(ctx context.Context, entry *models.LedgerEntry) error {
	pgID := pgtype.UUID{Bytes: entry.ID, Valid: true}
	pgDescription := pgtype.Text{String: entry.Description, Valid: entry.Description != ""}

	_, err := r.q.UpdateLedgerEntry(ctx, r.db, &db.UpdateLedgerEntryParams{
		ID:          pgID,
		Amount:      entry.Amount,
		Description: pgDescription,
		Direction:   int32(entry.Direction),
		Timestamp:   pgtype.Timestamptz{Time: entry.Timestamp, Valid: true},
	})
	return err
}

func (r *ledgerEntryRepository) Delete(ctx context.Context, id string) error {
	uuidID, err := uuid.Parse(id)
	if err != nil {
		return err
	}

	pgID := pgtype.UUID{Bytes: uuidID, Valid: true}

	return r.q.DeleteLedgerEntry(ctx, r.db, pgID)
}

func (r *ledgerEntryRepository) convertDBEntryToModel(dbEntry *db.LedgerEntry) *models.LedgerEntry {
	description := ""
	if dbEntry.Description.Valid {
		description = dbEntry.Description.String
	}

	return &models.LedgerEntry{
		ID:            dbEntry.ID.Bytes,
		Seq:           dbEntry.Seq,
		Amount:        dbEntry.Amount,
		TransactionID: uuid.UUID(dbEntry.TransactionID.Bytes).String(),
		Description:   description,
		Direction:     models.DIRECTION(dbEntry.Direction),
		Timestamp:     dbEntry.Timestamp.Time,
	}
}

func (r *ledgerEntryRepository) GetByAccountID(ctx context.Context, accountID string) ([]*models.LedgerEntry, error) {
	uuidTxID, err := uuid.Parse(accountID)
	if err != nil {
		return nil, err
	}

	pgTxID := pgtype.UUID{Bytes: uuidTxID, Valid: true}

	dbEntries, err := r.q.GetLedgerEntriesByAccount(ctx, r.db, pgTxID)
	if err != nil {
		return nil, err
	}

	entries := make([]*models.LedgerEntry, len(dbEntries))
	for i, dbEntry := range dbEntries {
		entries[i] = r.convertDBEntryToModel(dbEntry)
	}

	return entries, nil
}

func (r *ledgerEntryRepository) GetByAccountIDAfter(ctx context.Context, accountID string, seq int64) ([]*models.LedgerEntry, error) {
	uuidTxID, err := uuid.Parse(accountID)
	if err != nil {
		return nil, err
	}

	pgTxID := pgtype.UUID{Bytes: uuidTxID, Valid: true}

	dbEntries, err := r.q.GetLedgerEntriesAfter(ctx, r.db, &db.GetLedgerEntriesAfterParams{
		AccountID: pgTxID,
		Seq:       seq,
	})
	if err != nil {
		return nil, err
	}

	entries := make([]*models.LedgerEntry, len(dbEntries))
	for i, dbEntry := range dbEntries {
		entries[i] = r.convertDBEntryToModel(dbEntry)
	}

	return entries, nil
}

func (r *ledgerEntryRepository) MaxEntryForAccount(ctx context.Context, accountID string) (*models.LedgerEntry, error) {
	uuidAccountID, err := uuid.Parse(accountID)
	if err != nil {
		return nil, err
	}

	pgAccountID := pgtype.UUID{Bytes: uuidAccountID, Valid: true}

	dbEntry, err := r.q.GetMaxLedgerEntryForAccount(ctx, r.db, pgAccountID)
	if err != nil {
		return nil, err
	}

	return r.convertDBEntryToModel(dbEntry), nil
}
func (r *ledgerEntryRepository) SumEntriesUpTo(ctx context.Context, accountID string, seq int64) (int64, error) {
	uuidAccountID, err := uuid.Parse(accountID)
	if err != nil {
		return 0, err
	}

	pgAccountID := pgtype.UUID{Bytes: uuidAccountID, Valid: true}

	sum, err := r.q.SumLedgerEntriesUpTo(ctx, r.db, &db.SumLedgerEntriesUpToParams{
		AccountID: pgAccountID,
		Seq:       seq,
	})
	if err != nil {
		return 0, err
	}

	if sum == nil {
		return 0, nil
	}

	switch v := sum.(type) {
	case int64:
		return v, nil
	case int32:
		return int64(v), nil
	case int:
		return int64(v), nil
	case float64:
		return int64(v), nil
	case []byte:
		// postgres numeric may come back as []byte
		s := string(v)
		parsed, err := strconv.ParseInt(s, 10, 64)
		if err != nil {
			return 0, err
		}
		return parsed, nil
	case string:
		parsed, err := strconv.ParseInt(v, 10, 64)
		if err != nil {
			return 0, err
		}
		return parsed, nil
	default:
		return 0, fmt.Errorf("unexpected type for sum: %T", sum)
	}
}
