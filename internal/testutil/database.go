package testutil

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/Dubjay18/ledgerflow/internal/db"
	"github.com/Dubjay18/ledgerflow/internal/repository"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/redis/go-redis/v9"
)

// TestDB wraps a database connection for testing purposes
type TestDB struct {
	DB      *repository.DB
	Redis   *redis.Client
	cleanup func()
	t       testing.TB
}

// NewTestDB creates a new test database connection.
// It reads connection info from environment variables or uses defaults.
// The test will be skipped if the database is not available.
//
// Environment variables:
//   - TEST_DATABASE_URL: PostgreSQL connection string
//   - TEST_REDIS_ADDR: Redis address
func NewTestDB(t testing.TB) *TestDB {
	t.Helper()

	ctx := context.Background()

	// Get database connection string
	dbURL := os.Getenv("TEST_DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://postgres:postgres@localhost:5432/core_bank_test?sslmode=disable"
	}

	// Connect to database
	dbConn, err := repository.NewDB(ctx, dbURL)
	if err != nil {
		t.Skipf("Skipping test: could not connect to database: %v", err)
	}

	// Get Redis address
	redisAddr := os.Getenv("TEST_REDIS_ADDR")
	if redisAddr == "" {
		redisAddr = "localhost:6379"
	}

	// Connect to Redis
	rdb := redis.NewClient(&redis.Options{
		Addr: redisAddr,
		DB:   1, // Use DB 1 for testing
	})

	// Test Redis connection
	if err := rdb.Ping(ctx).Err(); err != nil {
		dbConn.Close()
		t.Skipf("Skipping test: could not connect to Redis: %v", err)
	}

	cleanup := func() {
		dbConn.Close()
		_ = rdb.Close()
	}

	return &TestDB{
		DB:      dbConn,
		Redis:   rdb,
		cleanup: cleanup,
		t:       t,
	}
}

// Close cleans up the test database resources
func (tdb *TestDB) Close() {
	if tdb.cleanup != nil {
		tdb.cleanup()
	}
}

// TruncateTables truncates all tables to reset state between tests
func (tdb *TestDB) TruncateTables(ctx context.Context) {
	tdb.t.Helper()

	tables := []string{
		"reconciliation_results",
		"idempotency_keys",
		"balance_snapshots",
		"ledger_entries",
		"transactions",
		"accounts",
	}

	for _, table := range tables {
		_, err := tdb.DB.Exec(ctx, fmt.Sprintf("TRUNCATE TABLE %s CASCADE", table))
		if err != nil {
			tdb.t.Fatalf("Failed to truncate table %s: %v", table, err)
		}
	}
}

// CreateTestAccount creates a test account and returns its ID
func (tdb *TestDB) CreateTestAccount(ctx context.Context, ownerName string) string {
	tdb.t.Helper()

	repo := repository.NewRepository(tdb.DB)
	accountID := uuid.New()

	pgID := pgtype.UUID{Bytes: accountID, Valid: true}
	account := &db.Account{
		ID:        pgID,
		OwnerName: ownerName,
		Status:    1, // Active
		CreatedAt: pgtype.Timestamptz{Time: time.Now(), Valid: true},
	}

	_, err := repo.AccountRepo.Create(ctx, account)
	if err != nil {
		tdb.t.Fatalf("Failed to create test account: %v", err)
	}

	return accountID.String()
}

// CreateTestAccountWithID creates a test account with a specific ID
func (tdb *TestDB) CreateTestAccountWithID(ctx context.Context, accountID uuid.UUID, ownerName string) {
	tdb.t.Helper()

	repo := repository.NewRepository(tdb.DB)

	pgID := pgtype.UUID{Bytes: accountID, Valid: true}
	account := &db.Account{
		ID:        pgID,
		OwnerName: ownerName,
		Status:    1, // Active
		CreatedAt: pgtype.Timestamptz{Time: time.Now(), Valid: true},
	}

	_, err := repo.AccountRepo.Create(ctx, account)
	if err != nil {
		tdb.t.Fatalf("Failed to create test account with ID %s: %v", accountID, err)
	}
}

// GetAccountBalance returns the balance of an account from the database
func (tdb *TestDB) GetAccountBalance(ctx context.Context, accountID string) int64 {
	tdb.t.Helper()

	repo := repository.NewRepository(tdb.DB)

	// Get balance from snapshot or calculate from ledger entries
	snap, err := repo.SnapshotRepo.GetByAccountID(ctx, accountID)
	if err == nil {
		return snap.Balance
	}

	// Calculate from ledger entries
	entries, err := repo.LedgerEntryRepo.GetByAccountID(ctx, accountID)
	if err != nil {
		tdb.t.Fatalf("Failed to get ledger entries for account %s: %v", accountID, err)
	}

	var balance int64
	for _, e := range entries {
		if e.Direction == 0 { // CREDIT
			balance += e.Amount
		} else { // DEBIT
			balance -= e.Amount
		}
	}

	return balance
}

// AssertBalance asserts that an account has the expected balance
func (tdb *TestDB) AssertBalance(ctx context.Context, accountID string, expected int64) {
	tdb.t.Helper()

	actual := tdb.GetAccountBalance(ctx, accountID)
	if actual != expected {
		tdb.t.Errorf("Balance mismatch for account %s: expected %d, got %d", accountID, expected, actual)
	}
}

// AssertTotalBalanceConserved asserts that the total balance across all accounts equals the expected amount
func (tdb *TestDB) AssertTotalBalanceConserved(ctx context.Context, accountIDs []string, expectedTotal int64) {
	tdb.t.Helper()

	var total int64
	for _, id := range accountIDs {
		total += tdb.GetAccountBalance(ctx, id)
	}

	if total != expectedTotal {
		tdb.t.Errorf("Total balance not conserved: expected %d, got %d", expectedTotal, total)
	}
}

// MustGenerateUUID generates a new UUID, panicking on error
func MustGenerateUUID() uuid.UUID {
	return uuid.New()
}

// MustParseUUID parses a UUID string, panicking on error
func MustParseUUID(s string) uuid.UUID {
	u, err := uuid.Parse(s)
	if err != nil {
		panic(fmt.Sprintf("invalid UUID: %s", s))
	}
	return u
}

// GenerateIdempotencyKey generates a unique idempotency key for testing
func GenerateIdempotencyKey(prefix string) string {
	return fmt.Sprintf("%s-%s-%d", prefix, uuid.New().String()[:8], time.Now().UnixNano())
}
