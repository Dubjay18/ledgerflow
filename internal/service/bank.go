package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/Dubjay18/ledgerflow/internal/db"
	"github.com/Dubjay18/ledgerflow/internal/domain"
	"github.com/Dubjay18/ledgerflow/internal/repository"
	"github.com/Dubjay18/ledgerflow/pkg/logger"
	"github.com/Dubjay18/ledgerflow/pkg/models"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/redis/go-redis/v9"
)

var (
	ErrAccountNotFound = domain.ErrAccountNotFound
	ErrAccountClosed   = domain.ErrAccountClosed
)

type BankServiceInterface interface {
	Transfer(ctx context.Context, fromAccountID string, toAccountID string, amount int64, description string) error
	GetBalance(ctx context.Context, accountID string) (int64, error)
}

type BankService struct {
	lr             repository.LedgerEntryRepository
	tr             repository.TransactionRepository
	sr             repository.BalanceSnapshotRepository
	ir             repository.IdempotencyRepository
	rr             repository.ReconciliationResultRepository
	db             *repository.DB
	cache          *redis.Client
	log            *slog.Logger
	overdraftLimit int64 // minimum allowed balance (negative means overdraft allowed)
}

// NewBankService creates a new BankService wired to the provided DB (pool).
// overdraftLimit is the minimum allowed balance (e.g., 0 for no overdraft, -100000 for $1000 overdraft).
func NewBankService(db *repository.DB, rdb *redis.Client, overdraftLimit int64) *BankService {
	repo := repository.NewRepository(db)
	return &BankService{
		lr:             repo.LedgerEntryRepo,
		tr:             repo.TransactionRepo,
		sr:             repo.SnapshotRepo,
		ir:             repo.IdempotencyRepo,
		db:             db,
		cache:          rdb,
		log:            logger.NewDevelopment(),
		overdraftLimit: overdraftLimit,
	}
}

// NewBankServiceWithLogger creates a new BankService with a custom logger.
func NewBankServiceWithLogger(db *repository.DB, rdb *redis.Client, overdraftLimit int64, log *slog.Logger) *BankService {
	svc := NewBankService(db, rdb, overdraftLimit)
	svc.log = log
	return svc
}

// Transfer performs a transfer between two accounts in a single DB transaction.
func (b *BankService) Transfer(ctx context.Context, fromAccountID string, toAccountID string, amount int64, description string, idemKey string) error {
	// Get logger with context
	log := logger.FromContext(ctx, b.log).With(
		"from_account", fromAccountID,
		"to_account", toAccountID,
		"amount", amount,
		"idempotency_key", idemKey,
	)
	startTime := time.Now()

	log.Debug("initiating transfer")

	if err := validateTransferInput(fromAccountID, toAccountID, amount); err != nil {
		log.Warn("transfer validation failed", "error", err)
		return err
	}

	txModel := &models.Transaction{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
	}
	if description == "" {
		description = fmt.Sprintf("%v", txModel.ID)
	}

	// Begin a DB transaction (pgx.Tx implements db.DBTX)
	dbTx, err := b.db.Begin(ctx)
	if err != nil {
		log.Error("failed to begin transaction", "error", err)
		return fmt.Errorf("begin transaction: %w", err)
	}

	// ensure rollback on error or panic
	committed := false
	defer func() {
		if p := recover(); p != nil {
			_ = dbTx.Rollback(ctx)
			log.Error("transfer panicked", "panic", p)
			panic(p)
		} else if !committed {
			_ = dbTx.Rollback(ctx)
		}
	}()

	repo := repository.NewRepository(dbTx)

	_, err = repo.IdempotencyRepo.GetIdempotency(ctx, idemKey)
	if err == nil {
		log.Info("transfer already processed (idempotent)")
		return nil //already processed
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		log.Error("failed to check idempotency", "error", err)
		return err
	}
	fromUUID, err := uuid.Parse(fromAccountID)
	if err != nil {
		log.Warn("invalid from account ID", "error", err)
		return domain.NewAccountError(domain.ErrInvalidAccountID, fromAccountID, "parse")
	}
	toUUID, err := uuid.Parse(toAccountID)
	if err != nil {
		log.Warn("invalid to account ID", "error", err)
		return domain.NewAccountError(domain.ErrInvalidAccountID, toAccountID, "parse")
	}
	first, second := orderedAccounts(fromUUID, toUUID)
	// check if accounts exist
	_, err = repo.AccountRepo.GetAccount(ctx, first)
	if err != nil {
		log.Warn("account not found", "account_id", first)
		return ErrAccountNotFound
	}
	_, err = repo.AccountRepo.GetAccount(ctx, second)
	if err != nil {
		log.Warn("account not found", "account_id", second)
		return ErrAccountNotFound
	}
	currentBalance, err := b.calculateBalance(ctx, repo, fromAccountID)
	if err != nil {
		log.Error("failed to calculate balance", "error", err)
		return fmt.Errorf("calculate balance: %w", err)
	}

	// Policy decision: reject if balance would go below overdraft limit
	if currentBalance-amount < b.overdraftLimit {
		log.Warn("insufficient funds",
			"current_balance", currentBalance,
			"overdraft_limit", b.overdraftLimit,
		)
		return domain.NewTransferError(
			domain.ErrInsufficientFunds,
			fromAccountID, toAccountID,
			fmt.Sprintf("%d", amount),
			fmt.Sprintf("current balance %d, limit %d", currentBalance, b.overdraftLimit),
		)
	}

	// Balance check passed. Now proceed with ledger writes.

	entries := []*models.LedgerEntry{
		{
			ID:            uuid.New(),
			Amount:        amount,
			TransactionID: txModel.ID.String(),
			Description:   description,
			Direction:     models.DEBIT,
			AccountID:     fromUUID,
			Timestamp:     time.Now(),
		},
		{
			ID:            uuid.New(),
			Amount:        amount,
			TransactionID: txModel.ID.String(),
			Description:   description,
			Direction:     models.CREDIT,
			AccountID:     toUUID,
			Timestamp:     time.Now(),
		},
	}

	// Create transaction and entries within the DB transaction
	if err := repo.CreateTransactionWithEntries(ctx, txModel, entries); err != nil {
		return err
	}

	// debit from sender (entries[0]) and credit receiver (entries[1])
	if err := b.applySnapshotDelta(ctx, repo, fromAccountID, fromUUID, -amount, entries[0].Seq); err != nil {
		return err
	}
	if err := b.applySnapshotDelta(ctx, repo, toAccountID, toUUID, amount, entries[1].Seq); err != nil {
		return err
	}
	pgID := pgtype.UUID{Bytes: txModel.ID, Valid: true}
	if err := repo.IdempotencyRepo.Insert(ctx, &db.IdempotencyKey{
		Key:           idemKey,
		TransactionID: pgID,
		CreatedAt: pgtype.Timestamp{
			Time:  time.Now(),
			Valid: true,
		},
	}); err != nil {
		log.Error("failed to insert idempotency key", "error", err)
		return fmt.Errorf("insert idempotency key: %w", err)
	}

	if err := dbTx.Commit(ctx); err != nil {
		log.Error("failed to commit transaction", "error", err)
		return fmt.Errorf("commit transaction: %w", err)
	}
	committed = true

	log.Info("transfer completed successfully",
		"transaction_id", txModel.ID,
		"duration_ms", time.Since(startTime).Milliseconds(),
	)

	return nil
}

func (b *BankService) GetBalance(ctx context.Context, accountID string) (int64, error) {
	// Try to read from balance snapshot first (fast path)
	if b.sr != nil {
		snap, err := b.sr.GetByAccountID(ctx, accountID)
		if err == nil {
			// Read ledger entries after the snapshot's AsOfLedgerEntrySeq and apply deltas
			entries, err := b.lr.GetByAccountIDAfter(ctx, accountID, snap.AsOfLedgerEntrySeq)
			if err != nil {
				return 0, err
			}

			delta := calculateEntriesDelta(entries)
			return snap.Balance + delta, nil
		}
		// If it's a no-rows situation, fall back to ledger entries. For other errors, return.
		if err != nil {
			if !errors.Is(err, pgx.ErrNoRows) {
				return 0, err
			}
			// else fall through to compute from ledger entries
		}
	}

	// Fallback: compute from ledger entries
	entries, err := b.lr.GetByAccountID(ctx, accountID)
	if err != nil {
		return 0, err
	}

	return calculateEntriesDelta(entries), nil
}

func (b *BankService) calculateBalance(ctx context.Context, repo *repository.Repository, accountID string) (int64, error) {
	senderSnapshot, err := repo.SnapshotRepo.GetByAccountID(ctx, accountID)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return 0, err
	}

	var currentBalance int64
	if senderSnapshot != nil {
		currentBalance = senderSnapshot.Balance
		entries, err := repo.LedgerEntryRepo.GetByAccountIDAfter(ctx, accountID, senderSnapshot.AsOfLedgerEntrySeq)
		if err != nil {
			return 0, err
		}
		currentBalance += calculateEntriesDelta(entries)
	} else {
		entries, err := repo.LedgerEntryRepo.GetByAccountID(ctx, accountID)
		if err != nil {
			return 0, err
		}
		currentBalance = calculateEntriesDelta(entries)
	}
	return currentBalance, nil
}

func (b *BankService) applySnapshotDelta(ctx context.Context, repo *repository.Repository, accountID string, accountUUID uuid.UUID, delta int64, ledgerEntrySeq int64) error {
	snap, err := repo.SnapshotRepo.GetByAccountID(ctx, accountID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			// Fetch the ledger entry to get the ID and timestamp
			entry, err := repo.LedgerEntryRepo.GetByID(ctx, accountID)
			if err != nil {
				return err
			}
			newSnap := &models.BalanceSnapshot{
				AccountID:          accountUUID,
				Balance:            delta,
				AsOfLedgerEntryID:  entry.ID,
				AsOfLedgerEntrySeq: ledgerEntrySeq,
				UpdatedAt:          entry.Timestamp,
			}
			return repo.SnapshotRepo.Create(ctx, newSnap)
		}
		return err
	}

	// Only update if the new entry has a higher sequence number
	if snap.AsOfLedgerEntrySeq >= ledgerEntrySeq {
		return nil
	}

	// Fetch the ledger entry to get the ID and timestamp
	entry, err := repo.LedgerEntryRepo.GetByID(ctx, accountID)
	if err != nil {
		return err
	}

	updated := &models.BalanceSnapshot{
		AccountID:          accountUUID,
		Balance:            snap.Balance + delta,
		AsOfLedgerEntryID:  entry.ID,
		AsOfLedgerEntrySeq: ledgerEntrySeq,
		UpdatedAt:          entry.Timestamp,
	}
	return repo.SnapshotRepo.Update(ctx, updated)
}

func validateTransferInput(fromAccountID, toAccountID string, amount int64) error {
	ve := domain.NewValidationError()

	if fromAccountID == "" {
		ve.Add("from_account_id", "from account ID is required")
	}
	if toAccountID == "" {
		ve.Add("to_account_id", "to account ID is required")
	}
	if fromAccountID != "" && toAccountID != "" && fromAccountID == toAccountID {
		ve.Add("to_account_id", "cannot transfer to the same account")
	}
	if amount <= 0 {
		ve.Add("amount", "amount must be positive")
	}

	if ve.HasErrors() {
		return ve
	}
	return nil
}

func ReconcileAll(ctx context.Context, b *BankService, accountID string) (*domain.ReconciliationResult, error) {
	// Get balance snapshot
	snapshot, err := b.sr.GetByAccountID(ctx, accountID)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}

	var snapshotBalance int64
	var asOfLedgerEntry uuid.UUID
	if snapshot != nil {
		snapshotBalance = snapshot.Balance
		asOfLedgerEntry = snapshot.AsOfLedgerEntryID
	}

	// Calculate ledger balance
	ledgerBalance, err := b.calculateBalance(ctx, repository.NewRepository(b.db), accountID)
	if err != nil {
		return nil, err
	}

	difference := ledgerBalance - snapshotBalance

	result := &domain.ReconciliationResult{
		AccountID:       uuid.MustParse(accountID),
		SnapshotBalance: snapshotBalance,
		LedgerBalance:   ledgerBalance,
		AsOfLedgerEntry: asOfLedgerEntry,
		Difference:      difference,
	}

	// Store reconciliation result
	pgAsOfLedgerEntry := pgtype.UUID{Bytes: asOfLedgerEntry, Valid: asOfLedgerEntry != uuid.Nil}
	err = b.rr.Create(ctx, &db.ReconciliationResult{
		AccountID:       pgtype.UUID{Bytes: result.AccountID, Valid: true},
		SnapshotBalance: result.SnapshotBalance,
		LedgerBalance:   result.LedgerBalance,
		Difference:      result.Difference,
		AsOfLedgerEntry: pgAsOfLedgerEntry,
	})
	if err != nil {
		return nil, err
	}

	return result, nil
}

func RebuildSnapshot(ctx context.Context, b *BankService, accountID string) error {
	// 1. Determine rebuild boundary (max ledger entry)
	boundary, err := b.lr.MaxEntryForAccount(ctx, accountID)
	if boundary == nil {
		// No ledger entries, delete snapshot if exists
		err := b.sr.Delete(ctx, accountID)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		return b.sr.Upsert(ctx, &models.BalanceSnapshot{
			AccountID:         uuid.MustParse(accountID),
			Balance:           0,
			AsOfLedgerEntryID: uuid.Nil,
			UpdatedAt:         time.Now(),
		})

	}
	if err != nil {
		return err
	}
	// 2. Recompute balance up to boundary
	balance, err := b.lr.SumEntriesUpTo(ctx, accountID, boundary.Seq)
	if err != nil {
		return err
	}

	// 3. Write snapshot atomically
	return b.sr.Upsert(ctx, &models.BalanceSnapshot{
		AccountID:         boundary.AccountID,
		Balance:           balance,
		AsOfLedgerEntryID: boundary.ID,
		UpdatedAt:         time.Now(),
	})

}

func orderedAccounts(a, b uuid.UUID) (uuid.UUID, uuid.UUID) {
	if a.String() < b.String() {
		return a, b
	}
	return b, a
}

func calculateEntriesDelta(entries []*models.LedgerEntry) int64 {
	var delta int64
	for _, e := range entries {
		if e.Direction == models.CREDIT {
			delta += e.Amount
		} else {
			delta -= e.Amount
		}
	}
	return delta
}
