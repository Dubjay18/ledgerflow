package service

import (
	"context"
	"fmt"
	"math/rand"
	"os"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Dubjay18/ledgerflow/internal/db"
	"github.com/Dubjay18/ledgerflow/internal/repository"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	deadlockTestInitialBalance        = int64(50000)
	deadlockTestTransferAmount        = int64(100)
	deadlockTestNumPairs              = 50
	deadlockStressNumAccounts         = 10
	deadlockStressTransfersPerAccount = 20
	deadlockStressTransferAmount      = int64(50)
	stressTestNumAccounts             = 10
	stressTestTransfersPerGoroutine   = 50
	stressTestTransferAmount          = int64(100)
	stressTestInitialBalance          = int64(100000)
	randomTransfersNumTransfers       = 100
	randomTransfersInitialBalance     = int64(10000)
	randomTransfersTransferAmount     = int64(50)
	deadlockDetectionTimeout          = 30 * time.Second
)

/*
 * DEADLOCK-FOCUSED CONCURRENT TESTS & INTEGRATION TESTS
 *
 * These tests are designed to:
 * 1. Verify deadlock prevention in concurrent transfer scenarios
 * 2. Test the system under high contention with real PostgreSQL
 * 3. Validate data consistency (balance conservation) under stress
 *
 * Prerequisites:
 *   - PostgreSQL running (docker-compose up -d from configs/)
 *   - Create test database: CREATE DATABASE core_bank_test;
 *   - Apply schema: psql -d core_bank_test -f sql/schema/01_schema.sql
 *   - Redis running on localhost:6379
 *
 * Environment variables:
 *   - TEST_DATABASE_URL: PostgreSQL connection string (default: postgres://postgres:postgres@localhost:5432/core_bank_test?sslmode=disable)
 *   - TEST_REDIS_ADDR: Redis address (default: localhost:6379)
 *
 * Run tests:
 *   go test -v -run "TestDeadlock|TestIntegration" ./internal/service/... -timeout 120s
 */

// =============================================================================
// DEADLOCK-FOCUSED TESTS
// =============================================================================

// TestDeadlockPreventionBidirectionalTransfers tests the classic deadlock scenario:
// Two goroutines try to transfer between the same two accounts in opposite directions.
// Without proper ordering, this would deadlock (A->B vs B->A acquiring locks in opposite order).
func TestDeadlockPreventionBidirectionalTransfers(t *testing.T) {
	ctx := context.Background()
	dbConn, rdb, cleanup := setupIntegrationTestDB(t, ctx)
	defer cleanup()

	bankSvc := NewBankService(dbConn, rdb, 0)

	// Create two accounts with initial balance
	accountA := createTestAccount(t, ctx, dbConn, "Account A")
	accountB := createTestAccount(t, ctx, dbConn, "Account B")

	seedAccountBalance(t, ctx, bankSvc, accountA, deadlockTestInitialBalance)
	seedAccountBalance(t, ctx, bankSvc, accountB, deadlockTestInitialBalance)

	// Run many bidirectional transfers concurrently - this is the classic deadlock scenario
	var wg sync.WaitGroup
	var successCount atomic.Int64
	var deadlockCount atomic.Int64
	errorsChan := make(chan error, deadlockTestNumPairs*2)

	startBarrier := make(chan struct{})

	for i := 0; i < deadlockTestNumPairs; i++ {
		// A -> B transfer
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			<-startBarrier // Wait for all goroutines to be ready

			idemKey := fmt.Sprintf("deadlock-ab-%d-%d", idx, time.Now().UnixNano())
			err := bankSvc.Transfer(ctx, accountA, accountB, deadlockTestTransferAmount, "A to B", idemKey)
			if err != nil {
				if isDeadlockError(err) {
					deadlockCount.Add(1)
				}
				errorsChan <- fmt.Errorf("A->B transfer %d: %w", idx, err)
			} else {
				successCount.Add(1)
			}
		}(i)

		// B -> A transfer (opposite direction - potential deadlock)
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			<-startBarrier // Wait for all goroutines to be ready

			idemKey := fmt.Sprintf("deadlock-ba-%d-%d", idx, time.Now().UnixNano())
			err := bankSvc.Transfer(ctx, accountB, accountA, deadlockTestTransferAmount, "B to A", idemKey)
			if err != nil {
				if isDeadlockError(err) {
					deadlockCount.Add(1)
				}
				errorsChan <- fmt.Errorf("B->A transfer %d: %w", idx, err)
			} else {
				successCount.Add(1)
			}
		}(i)
	}

	// Release all goroutines simultaneously for maximum contention
	close(startBarrier)

	// Set a deadline to detect actual deadlocks (if they hang)
	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		// Good - all goroutines completed
	case <-time.After(deadlockDetectionTimeout):
		t.Fatal("DEADLOCK DETECTED: Test timed out - transfers did not complete")
	}

	close(errorsChan)

	// Collect errors
	var errors []error
	for err := range errorsChan {
		errors = append(errors, err)
	}

	t.Logf("Successful transfers: %d, Deadlock errors: %d, Other errors: %d",
		successCount.Load(), deadlockCount.Load(), len(errors)-int(deadlockCount.Load()))

	// Verify no actual deadlock errors occurred (proper ordering should prevent them)
	assert.Zero(t, deadlockCount.Load(), "No deadlock errors should occur with proper lock ordering")

	// Verify balance consistency
	balA, err := bankSvc.GetBalance(ctx, accountA)
	require.NoError(t, err)
	balB, err := bankSvc.GetBalance(ctx, accountB)
	require.NoError(t, err)

	totalBalance := balA + balB
	expectedTotal := 2 * deadlockTestInitialBalance
	assert.Equal(t, expectedTotal, totalBalance, "Total balance should be conserved")

	t.Logf("Final balances - A: %d, B: %d, Total: %d (expected: %d)", balA, balB, totalBalance, expectedTotal)
}

// TestDeadlockPreventionMultiAccountCycle tests a more complex deadlock scenario:
// Multiple goroutines transfer in a cycle (A->B, B->C, C->A) creating potential circular waits.
func TestDeadlockPreventionMultiAccountCycle(t *testing.T) {
	ctx := context.Background()
	dbConn, rdb, cleanup := setupIntegrationTestDB(t, ctx)
	defer cleanup()

	bankSvc := NewBankService(dbConn, rdb, 0)

	// Create 4 accounts for a more complex cycle
	numCycleAccounts := 4
	accounts := make([]string, numCycleAccounts)
	for i := range accounts {
		accounts[i] = createTestAccount(t, ctx, dbConn, fmt.Sprintf("Account %d", i))
	}

	multiAccountInitialBalance := int64(100000)
	for _, acc := range accounts {
		seedAccountBalance(t, ctx, bankSvc, acc, multiAccountInitialBalance)
	}

	// Transfers will form cycles: 0->1, 1->2, 2->3, 3->0
	numCycleRounds := 30
	cycleTransferAmount := int64(50)

	var wg sync.WaitGroup
	var successCount atomic.Int64
	errorsChan := make(chan error, numCycleRounds*numCycleAccounts)

	startBarrier := make(chan struct{})

	for round := 0; round < numCycleRounds; round++ {
		for i := 0; i < numCycleAccounts; i++ {
			from := i
			to := (i + 1) % numCycleAccounts

			wg.Add(1)
			go func(r, fromIdx, toIdx int) {
				defer wg.Done()
				<-startBarrier

				idemKey := fmt.Sprintf("cycle-%d-%d-%d-%d", r, fromIdx, toIdx, time.Now().UnixNano())
				err := bankSvc.Transfer(ctx, accounts[fromIdx], accounts[toIdx], cycleTransferAmount, "Cycle transfer", idemKey)
				if err != nil {
					errorsChan <- fmt.Errorf("transfer %d->%d round %d: %w", fromIdx, toIdx, r, err)
				} else {
					successCount.Add(1)
				}
			}(round, from, to)
		}
	}

	close(startBarrier)

	// Deadlock detection
	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		// Success
	case <-time.After(30 * time.Second):
		t.Fatal("DEADLOCK DETECTED: Cyclic transfers did not complete")
	}

	close(errorsChan)

	var errors []error
	for err := range errorsChan {
		errors = append(errors, err)
	}

	require.Empty(t, errors, "Cyclic transfers should complete without errors")

	// Verify balance conservation
	var totalBalance int64
	for _, acc := range accounts {
		bal, err := bankSvc.GetBalance(ctx, acc)
		require.NoError(t, err)
		totalBalance += bal
		t.Logf("Account %s balance: %d", acc[:8], bal)
	}

	expectedTotal := int64(len(accounts)) * multiAccountInitialBalance
	assert.Equal(t, expectedTotal, totalBalance, "Total balance should be conserved in cycle")
}

// TestDeadlockStressRandomTransfers creates maximum lock contention with random account pairs
func TestDeadlockStressRandomTransfers(t *testing.T) {
	ctx := context.Background()
	dbConn, rdb, cleanup := setupIntegrationTestDB(t, ctx)
	defer cleanup()

	bankSvc := NewBankService(dbConn, rdb, 0)

	// Create a pool of accounts
	stressNumAccounts := 8
	accounts := make([]string, stressNumAccounts)
	for i := range accounts {
		accounts[i] = createTestAccount(t, ctx, dbConn, fmt.Sprintf("Stress Account %d", i))
	}

	stressInitialBalance := int64(50000)
	for _, acc := range accounts {
		seedAccountBalance(t, ctx, bankSvc, acc, stressInitialBalance)
	}

	// Many goroutines doing random transfers
	stressNumGoroutines := 30
	stressNumTransfersEach := 20
	stressTransferAmount := int64(10)

	var wg sync.WaitGroup
	var successCount atomic.Int64
	var errorCount atomic.Int64
	errorsChan := make(chan error, stressNumGoroutines*stressNumTransfersEach)

	startBarrier := make(chan struct{})
	rng := rand.New(rand.NewSource(time.Now().UnixNano()))

	for g := 0; g < stressNumGoroutines; g++ {
		wg.Add(1)
		go func(goroutineID int) {
			defer wg.Done()
			<-startBarrier

			localRng := rand.New(rand.NewSource(int64(goroutineID) + time.Now().UnixNano()))

			for t := 0; t < stressNumTransfersEach; t++ {
				// Random source and destination (different accounts)
				from := localRng.Intn(stressNumAccounts)
				to := localRng.Intn(stressNumAccounts)
				for to == from {
					to = localRng.Intn(stressNumAccounts)
				}

				idemKey := fmt.Sprintf("stress-%d-%d-%d", goroutineID, t, time.Now().UnixNano())
				err := bankSvc.Transfer(ctx, accounts[from], accounts[to], stressTransferAmount, "Stress transfer", idemKey)
				if err != nil {
					errorCount.Add(1)
					errorsChan <- fmt.Errorf("stress transfer g%d t%d (%d->%d): %w", goroutineID, t, from, to, err)
				} else {
					successCount.Add(1)
				}
			}
		}(g)
	}

	_ = rng // Used for seeding goroutines
	close(startBarrier)

	// Deadlock detection with longer timeout for stress test
	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		// Success
	case <-time.After(deadlockDetectionTimeout):
		t.Fatal("DEADLOCK DETECTED: Stress test did not complete")
	}

	close(errorsChan)

	// Only collect non-insufficient-funds errors
	var criticalErrors []error
	for err := range errorsChan {
		if !isInsufficientFundsError(err) {
			criticalErrors = append(criticalErrors, err)
		}
	}

	t.Logf("Successful: %d, Errors: %d, Critical errors: %d",
		successCount.Load(), errorCount.Load(), len(criticalErrors))

	// Verify balance conservation
	var totalBalance int64
	for _, acc := range accounts {
		bal, err := bankSvc.GetBalance(ctx, acc)
		require.NoError(t, err)
		totalBalance += bal
	}

	expectedTotal := int64(stressNumAccounts) * stressInitialBalance
	assert.Equal(t, expectedTotal, totalBalance, "Total balance should be conserved under stress")
}

// =============================================================================
// INTEGRATION TESTS WITH REAL POSTGRES
// =============================================================================

// TestIntegrationTransferEndToEnd tests a complete transfer flow with real DB
func TestIntegrationTransferEndToEnd(t *testing.T) {
	ctx := context.Background()
	dbConn, rdb, cleanup := setupIntegrationTestDB(t, ctx)
	defer cleanup()

	bankSvc := NewBankService(dbConn, rdb, 0)

	// Create accounts
	senderID := createTestAccount(t, ctx, dbConn, "Alice")
	receiverID := createTestAccount(t, ctx, dbConn, "Bob")

	// Seed sender with initial balance
	initialBalance := int64(10000)
	seedAccountBalance(t, ctx, bankSvc, senderID, initialBalance)

	// Verify initial state
	senderBal, err := bankSvc.GetBalance(ctx, senderID)
	require.NoError(t, err)
	assert.Equal(t, initialBalance, senderBal)

	receiverBal, err := bankSvc.GetBalance(ctx, receiverID)
	require.NoError(t, err)
	assert.Equal(t, int64(0), receiverBal)

	// Perform transfer
	transferAmount := int64(2500)
	idemKey := fmt.Sprintf("e2e-transfer-%d", time.Now().UnixNano())
	err = bankSvc.Transfer(ctx, senderID, receiverID, transferAmount, "E2E Test Transfer", idemKey)
	require.NoError(t, err)

	// Verify final balances
	senderBal, err = bankSvc.GetBalance(ctx, senderID)
	require.NoError(t, err)
	assert.Equal(t, initialBalance-transferAmount, senderBal)

	receiverBal, err = bankSvc.GetBalance(ctx, receiverID)
	require.NoError(t, err)
	assert.Equal(t, transferAmount, receiverBal)

	t.Logf("Transfer successful: %d -> %d (amount: %d)", senderBal+transferAmount, receiverBal, transferAmount)
}

// TestIntegrationIdempotencyPreventsDoubleSend verifies idempotency with real DB
func TestIntegrationIdempotencyPreventsDoubleSend(t *testing.T) {
	ctx := context.Background()
	dbConn, rdb, cleanup := setupIntegrationTestDB(t, ctx)
	defer cleanup()

	bankSvc := NewBankService(dbConn, rdb, 0)

	senderID := createTestAccount(t, ctx, dbConn, "Idempotent Sender")
	receiverID := createTestAccount(t, ctx, dbConn, "Idempotent Receiver")

	initialBalance := int64(5000)
	seedAccountBalance(t, ctx, bankSvc, senderID, initialBalance)

	transferAmount := int64(1000)
	idemKey := "unique-idempotency-key-12345"

	// First transfer
	err := bankSvc.Transfer(ctx, senderID, receiverID, transferAmount, "First transfer", idemKey)
	require.NoError(t, err)

	// Second transfer with same key (should be idempotent)
	err = bankSvc.Transfer(ctx, senderID, receiverID, transferAmount, "Duplicate transfer", idemKey)
	require.NoError(t, err) // Should succeed but not process

	// Third transfer with same key
	err = bankSvc.Transfer(ctx, senderID, receiverID, transferAmount, "Triple transfer", idemKey)
	require.NoError(t, err)

	// Verify only one transfer occurred
	senderBal, err := bankSvc.GetBalance(ctx, senderID)
	require.NoError(t, err)
	assert.Equal(t, initialBalance-transferAmount, senderBal, "Only one transfer should have occurred")

	receiverBal, err := bankSvc.GetBalance(ctx, receiverID)
	require.NoError(t, err)
	assert.Equal(t, transferAmount, receiverBal, "Receiver should have exactly one transfer amount")
}

// TestIntegrationInsufficientFundsRejection verifies overdraft protection
func TestIntegrationInsufficientFundsRejection(t *testing.T) {
	ctx := context.Background()
	dbConn, rdb, cleanup := setupIntegrationTestDB(t, ctx)
	defer cleanup()

	bankSvc := NewBankService(dbConn, rdb, 0) // No overdraft allowed

	senderID := createTestAccount(t, ctx, dbConn, "Poor Sender")
	receiverID := createTestAccount(t, ctx, dbConn, "Receiver")

	smallBalance := int64(100)
	seedAccountBalance(t, ctx, bankSvc, senderID, smallBalance)

	// Try to transfer more than available
	idemKey := fmt.Sprintf("overdraft-test-%d", time.Now().UnixNano())
	err := bankSvc.Transfer(ctx, senderID, receiverID, int64(1000), "Overdraft attempt", idemKey)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "insufficient funds")

	// Verify no balance change
	senderBal, err := bankSvc.GetBalance(ctx, senderID)
	require.NoError(t, err)
	assert.Equal(t, smallBalance, senderBal, "Balance should be unchanged after rejection")
}

// TestIntegrationOverdraftWithLimit tests overdraft when limit is set
func TestIntegrationOverdraftWithLimit(t *testing.T) {
	ctx := context.Background()
	dbConn, rdb, cleanup := setupIntegrationTestDB(t, ctx)
	defer cleanup()

	// Allow $100 overdraft (negative limit)
	overdraftLimit := int64(-10000) // 100 dollars in cents
	bankSvc := NewBankService(dbConn, rdb, overdraftLimit)

	senderID := createTestAccount(t, ctx, dbConn, "Overdraft Sender")
	receiverID := createTestAccount(t, ctx, dbConn, "Overdraft Receiver")

	initialBalance := int64(5000)
	seedAccountBalance(t, ctx, bankSvc, senderID, initialBalance)

	// Transfer that uses some overdraft
	transferAmount := int64(12000) // Will put sender at -7000
	idemKey := fmt.Sprintf("overdraft-allowed-%d", time.Now().UnixNano())
	err := bankSvc.Transfer(ctx, senderID, receiverID, transferAmount, "Using overdraft", idemKey)
	require.NoError(t, err)

	senderBal, err := bankSvc.GetBalance(ctx, senderID)
	require.NoError(t, err)
	assert.Equal(t, initialBalance-transferAmount, senderBal)
	assert.True(t, senderBal < 0, "Balance should be negative")

	// Try to exceed overdraft limit
	idemKey2 := fmt.Sprintf("overdraft-exceed-%d", time.Now().UnixNano())
	err = bankSvc.Transfer(ctx, senderID, receiverID, int64(5000), "Exceed overdraft", idemKey2)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "insufficient funds")
}

// TestIntegrationConcurrentToSameReceiver tests many concurrent deposits to one account
func TestIntegrationConcurrentToSameReceiver(t *testing.T) {
	ctx := context.Background()
	dbConn, rdb, cleanup := setupIntegrationTestDB(t, ctx)
	defer cleanup()

	bankSvc := NewBankService(dbConn, rdb, 0)

	// Multiple senders, one receiver
	numSenders := 10
	senders := make([]string, numSenders)
	for i := range senders {
		senders[i] = createTestAccount(t, ctx, dbConn, fmt.Sprintf("Sender %d", i))
		seedAccountBalance(t, ctx, bankSvc, senders[i], int64(10000))
	}

	receiver := createTestAccount(t, ctx, dbConn, "Central Receiver")

	transferAmount := int64(500)
	numTransfersEach := 5

	var wg sync.WaitGroup
	var successCount atomic.Int64
	errorsChan := make(chan error, numSenders*numTransfersEach)

	for sIdx, sender := range senders {
		wg.Add(1)
		go func(senderID string, senderIdx int) {
			defer wg.Done()

			for t := 0; t < numTransfersEach; t++ {
				idemKey := fmt.Sprintf("to-receiver-%d-%d-%d", senderIdx, t, time.Now().UnixNano())
				err := bankSvc.Transfer(ctx, senderID, receiver, transferAmount, "Deposit", idemKey)
				if err != nil {
					errorsChan <- err
				} else {
					successCount.Add(1)
				}
			}
		}(sender, sIdx)
	}

	wg.Wait()
	close(errorsChan)

	var errors []error
	for err := range errorsChan {
		errors = append(errors, err)
	}

	require.Empty(t, errors)

	receiverBal, err := bankSvc.GetBalance(ctx, receiver)
	require.NoError(t, err)

	expectedBalance := int64(numSenders*numTransfersEach) * transferAmount
	assert.Equal(t, expectedBalance, receiverBal, "Receiver should have all deposits")

	t.Logf("Receiver balance: %d (expected: %d)", receiverBal, expectedBalance)
}

// TestIntegrationAccountNotFound tests transfer to non-existent account
func TestIntegrationAccountNotFound(t *testing.T) {
	ctx := context.Background()
	dbConn, rdb, cleanup := setupIntegrationTestDB(t, ctx)
	defer cleanup()

	bankSvc := NewBankService(dbConn, rdb, 0)

	existingAccount := createTestAccount(t, ctx, dbConn, "Existing")
	seedAccountBalance(t, ctx, bankSvc, existingAccount, int64(5000))

	nonExistentAccount := uuid.New().String()

	idemKey := fmt.Sprintf("not-found-test-%d", time.Now().UnixNano())
	err := bankSvc.Transfer(ctx, existingAccount, nonExistentAccount, int64(100), "To nowhere", idemKey)

	require.Error(t, err)
}

// TestIntegrationTransactionRollbackOnFailure verifies atomic rollback
func TestIntegrationTransactionRollbackOnFailure(t *testing.T) {
	ctx := context.Background()
	dbConn, rdb, cleanup := setupIntegrationTestDB(t, ctx)
	defer cleanup()

	bankSvc := NewBankService(dbConn, rdb, 0)

	senderID := createTestAccount(t, ctx, dbConn, "Rollback Sender")
	// Don't create receiver - will cause failure

	initialBalance := int64(5000)
	seedAccountBalance(t, ctx, bankSvc, senderID, initialBalance)

	nonExistentReceiver := uuid.New().String()

	idemKey := fmt.Sprintf("rollback-test-%d", time.Now().UnixNano())
	err := bankSvc.Transfer(ctx, senderID, nonExistentReceiver, int64(1000), "Should fail", idemKey)

	require.Error(t, err)

	// Verify sender balance unchanged (transaction was rolled back)
	senderBal, err := bankSvc.GetBalance(ctx, senderID)
	require.NoError(t, err)
	assert.Equal(t, initialBalance, senderBal, "Balance should be unchanged after rollback")
}

// =============================================================================
// HELPER FUNCTIONS
// =============================================================================

// setupIntegrationTestDB creates a real database connection for integration testing
func setupIntegrationTestDB(t *testing.T, ctx context.Context) (*repository.DB, *redis.Client, func()) {
	t.Helper()

	// Use environment-based connection string or default
	connStr := os.Getenv("TEST_DATABASE_URL")
	if connStr == "" {
		connStr = "postgres://postgres:postgres@localhost:5432/core_bank_test?sslmode=disable"
	}

	dbConn, err := repository.NewDB(ctx, connStr)
	if err != nil {
		t.Skipf("Skipping integration test: could not connect to database: %v", err)
	}

	// Setup Redis client
	redisAddr := os.Getenv("TEST_REDIS_ADDR")
	if redisAddr == "" {
		redisAddr = "localhost:6379"
	}

	rdb := redis.NewClient(&redis.Options{
		Addr: redisAddr,
		DB:   1, // Use a different DB for testing
	})

	// Test Redis connection
	if err := rdb.Ping(ctx).Err(); err != nil {
		dbConn.Close()
		t.Skipf("Skipping integration test: could not connect to Redis: %v", err)
	}

	// Cleanup function
	cleanup := func() {
		// Clean up test data (optional, depending on your test strategy)
		dbConn.Close()
		_ = rdb.Close()
	}

	return dbConn, rdb, cleanup
}

// createTestAccount creates an account directly in the database
func createTestAccount(t *testing.T, ctx context.Context, dbConn *repository.DB, ownerName string) string {
	t.Helper()

	repo := repository.NewRepository(dbConn)
	accountID := uuid.New()

	pgID := pgtype.UUID{Bytes: accountID, Valid: true}
	account := &db.Account{
		ID:        pgID,
		OwnerName: ownerName,
		Status:    1, // Active
		CreatedAt: pgtype.Timestamptz{Time: time.Now(), Valid: true},
	}

	_, err := repo.AccountRepo.Create(ctx, account)
	require.NoError(t, err, "Failed to create test account")

	return accountID.String()
}

// seedAccountBalance creates initial balance by transferring from a treasury account
func seedAccountBalance(t *testing.T, ctx context.Context, bankSvc *BankService, accountID string, amount int64) {
	t.Helper()

	if amount <= 0 {
		return
	}

	// Create a treasury account for seeding
	dbTx, err := bankSvc.db.Begin(ctx)
	require.NoError(t, err)

	repo := repository.NewRepository(dbTx)
	treasuryID := uuid.New()
	pgTreasuryID := pgtype.UUID{Bytes: treasuryID, Valid: true}

	treasuryAccount := &db.Account{
		ID:        pgTreasuryID,
		OwnerName: "Treasury",
		Status:    1,
		CreatedAt: pgtype.Timestamptz{Time: time.Now(), Valid: true},
	}

	_, err = repo.AccountRepo.Create(ctx, treasuryAccount)
	require.NoError(t, err)

	err = dbTx.Commit(ctx)
	require.NoError(t, err)

	// Transfer from treasury to account
	idemKey := fmt.Sprintf("seed-%s-%d", accountID, time.Now().UnixNano())
	err = bankSvc.Transfer(ctx, treasuryID.String(), accountID, amount, "Initial seed", idemKey)
	require.NoError(t, err, "Failed to seed account balance")
}

// isDeadlockError checks if an error is a database deadlock error
func isDeadlockError(err error) bool {
	if err == nil {
		return false
	}
	errStr := err.Error()
	return contains(errStr, "deadlock") || contains(errStr, "40P01")
}

// isInsufficientFundsError checks if an error is an insufficient funds error
func isInsufficientFundsError(err error) bool {
	if err == nil {
		return false
	}
	return contains(err.Error(), "insufficient funds")
}

// contains is a simple string contains helper
func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > 0 && containsHelper(s, substr))
}

func containsHelper(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
