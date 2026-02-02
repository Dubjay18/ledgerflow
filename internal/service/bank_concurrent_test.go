package service

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Dubjay18/ledgerflow/internal/repository"
	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	numGoroutines              = 10
	numTransfersPerGoroutine   = 5
	transferAmount             = int64(100)
	initialBalance             = int64(10000)
	numIdempotencyAttempts     = 10
	idempotencyTestBalance     = int64(5000)
	numConcurrentTransactions  = 20
	lowContensionTransferCount = 3
	highContentionTransferNum  = 100
)

// TestConcurrentTransfers simulates multiple concurrent transfers between accounts
// and verifies that balance consistency is maintained.
func TestConcurrentTransfers(t *testing.T) {
	ctx := context.Background()
	db, rdb, cleanup := setupTestDB(t, ctx)
	defer cleanup()

	bankSvc := NewBankService(db, rdb, 0)

	// Setup test accounts
	account1 := uuid.New().String()
	account2 := uuid.New().String()
	account3 := uuid.New().String()

	// Initialize accounts with starting balances
	createAccountWithBalance(t, ctx, bankSvc, account1, initialBalance)
	createAccountWithBalance(t, ctx, bankSvc, account2, initialBalance)
	createAccountWithBalance(t, ctx, bankSvc, account3, initialBalance)

	var wg sync.WaitGroup
	var successCount atomic.Int64
	var failureCount atomic.Int64
	errorsChan := make(chan error, numGoroutines*numTransfersPerGoroutine)

	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()

			for j := 0; j < numTransfersPerGoroutine; j++ {
				// Determine source and destination accounts in a round-robin fashion
				var fromAccount, toAccount string
				if id%3 == 0 {
					fromAccount = account1
					toAccount = account2
				} else if id%3 == 1 {
					fromAccount = account2
					toAccount = account3
				} else {
					fromAccount = account3
					toAccount = account1
				}

				idemKey := fmt.Sprintf("transfer-%d-%d-%d", id, j, time.Now().UnixNano())
				err := bankSvc.Transfer(ctx, fromAccount, toAccount, transferAmount, fmt.Sprintf("Transfer %d-%d", id, j), idemKey)

				if err != nil {
					failureCount.Add(1)
					errorsChan <- err
				} else {
					successCount.Add(1)
				}

				// Small random delay to increase contention
				time.Sleep(time.Duration(j%3) * time.Millisecond)
			}
		}(i)
	}

	wg.Wait()
	close(errorsChan)

	// Collect all errors
	var errors []error
	for err := range errorsChan {
		errors = append(errors, err)
	}

	t.Logf("Successful transfers: %d, Failed transfers: %d", successCount.Load(), failureCount.Load())

	// Verify no critical errors occurred
	require.Empty(t, errors, "Concurrent transfers should not produce errors")

	// Verify balance consistency
	// Each account should have: initial + (received) - (sent)
	bal1, err := bankSvc.GetBalance(ctx, account1)
	require.NoError(t, err)

	bal2, err := bankSvc.GetBalance(ctx, account2)
	require.NoError(t, err)

	bal3, err := bankSvc.GetBalance(ctx, account3)
	require.NoError(t, err)

	// Total balance should be conserved
	totalBalance := bal1 + bal2 + bal3
	expectedTotalBalance := 3 * initialBalance
	assert.Equal(t, expectedTotalBalance, totalBalance, "Total balance should be conserved in the system")

	t.Logf("Final balances - Account1: %d, Account2: %d, Account3: %d, Total: %d",
		bal1, bal2, bal3, totalBalance)
}

// TestConcurrentTransfersWithIdempotency verifies that idempotency keys prevent duplicate processing
func TestConcurrentTransfersWithIdempotency(t *testing.T) {
	ctx := context.Background()
	db, rdb, cleanup := setupTestDB(t, ctx)
	defer cleanup()

	bankSvc := NewBankService(db, rdb, 0)

	// Setup test accounts
	account1 := uuid.New().String()
	account2 := uuid.New().String()

	// Initialize accounts
	createAccountWithBalance(t, ctx, bankSvc, account1, idempotencyTestBalance)
	createAccountWithBalance(t, ctx, bankSvc, account2, idempotencyTestBalance)

	transferAmount := int64(100)
	idemKey := "unique-transfer-key-123"

	// Execute the same transfer multiple times concurrently with the same idempotency key
	var wg sync.WaitGroup
	results := make([]error, numIdempotencyAttempts)
	mu := &sync.Mutex{}

	for i := 0; i < numIdempotencyAttempts; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			err := bankSvc.Transfer(ctx, account1, account2, transferAmount, "Idempotent transfer", idemKey)
			mu.Lock()
			results[idx] = err
			mu.Unlock()
		}(i)
	}

	wg.Wait()

	// All attempts should succeed (idempotency prevents re-processing)
	for i, err := range results {
		assert.NoError(t, err, "Transfer attempt %d should not error", i)
	}

	// Verify that the transfer only happened once (balance delta should be exactly transferAmount)
	bal1, err := bankSvc.GetBalance(ctx, account1)
	require.NoError(t, err)

	bal2, err := bankSvc.GetBalance(ctx, account2)
	require.NoError(t, err)

	// Account1 should have lost exactly transferAmount (once)
	expectedBal1 := idempotencyTestBalance - transferAmount
	assert.Equal(t, expectedBal1, bal1, "Account1 balance should reflect exactly one transfer")

	// Account2 should have gained exactly transferAmount (once)
	expectedBal2 := idempotencyTestBalance + transferAmount
	assert.Equal(t, expectedBal2, bal2, "Account2 balance should reflect exactly one transfer")
}

// TestHighContentionTransfers simulates high contention on the same accounts
func TestHighContentionTransfers(t *testing.T) {
	ctx := context.Background()
	db, rdb, cleanup := setupTestDB(t, ctx)
	defer cleanup()

	bankSvc := NewBankService(db, rdb, 0)

	// Setup two accounts with significant initial balance
	account1 := uuid.New().String()
	account2 := uuid.New().String()

	highContentionInitialBalance := int64(100000)
	createAccountWithBalance(t, ctx, bankSvc, account1, highContentionInitialBalance)
	createAccountWithBalance(t, ctx, bankSvc, account2, highContentionInitialBalance)

	// High concurrency with many goroutines contending on the same two accounts
	highContentionGoroutines := 20
	highContentionTransfersPerGoroutine := 10
	highContentionTransferAmount := int64(10)

	var wg sync.WaitGroup
	var successCount atomic.Int64
	errorsChan := make(chan error, highContentionGoroutines*highContentionTransfersPerGoroutine)

	startTime := time.Now()

	for i := 0; i < highContentionGoroutines; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()

			for j := 0; j < highContentionTransfersPerGoroutine; j++ {
				// Alternate direction based on goroutine ID for natural back-and-forth
				var fromAccount, toAccount string
				if id%2 == 0 {
					fromAccount = account1
					toAccount = account2
				} else {
					fromAccount = account2
					toAccount = account1
				}

				idemKey := fmt.Sprintf("high-contention-%d-%d", id, j)
				err := bankSvc.Transfer(ctx, fromAccount, toAccount, highContentionTransferAmount, "High contention transfer", idemKey)

				if err != nil {
					errorsChan <- err
				} else {
					successCount.Add(1)
				}
			}
		}(i)
	}

	wg.Wait()
	close(errorsChan)
	duration := time.Since(startTime)

	// Collect errors
	var errors []error
	for err := range errorsChan {
		errors = append(errors, err)
	}

	require.Empty(t, errors, "High contention transfers should not produce errors")

	// Verify balance consistency
	bal1, err := bankSvc.GetBalance(ctx, account1)
	require.NoError(t, err)

	bal2, err := bankSvc.GetBalance(ctx, account2)
	require.NoError(t, err)

	// Total balance should be conserved
	totalBalance := bal1 + bal2
	expectedTotalBalance := 2 * highContentionInitialBalance
	assert.Equal(t, expectedTotalBalance, totalBalance, "Total balance should be conserved")

	t.Logf("High contention test completed in %v with %d successful transfers",
		duration, successCount.Load())
	t.Logf("Final balances - Account1: %d, Account2: %d", bal1, bal2)
}

// TestConcurrentBalanceReads simulates reading balances concurrently with transfers
func TestConcurrentBalanceReads(t *testing.T) {
	ctx := context.Background()
	db, rdb, cleanup := setupTestDB(t, ctx)
	defer cleanup()

	bankSvc := NewBankService(db, rdb, 0)

	// Setup test accounts
	account1 := uuid.New().String()
	account2 := uuid.New().String()

	initialBalance := int64(10000)
	createAccountWithBalance(t, ctx, bankSvc, account1, initialBalance)
	createAccountWithBalance(t, ctx, bankSvc, account2, initialBalance)

	var wg sync.WaitGroup
	var readCount atomic.Int64
	var writeCount atomic.Int64
	readErrorsChan := make(chan error, numConcurrentTransactions)
	writeErrorsChan := make(chan error, numConcurrentTransactions)

	// Balance reader goroutines
	numReaders := 5
	numReadsPerReader := 20
	for i := 0; i < numReaders; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()

			for j := 0; j < numReadsPerReader; j++ {
				// Read from different accounts
				account := account1
				if j%2 == 0 {
					account = account2
				}

				_, err := bankSvc.GetBalance(ctx, account)
				if err != nil {
					readErrorsChan <- err
				} else {
					readCount.Add(1)
				}

				time.Sleep(time.Millisecond)
			}
		}(i)
	}

	// Transfer writer goroutines
	numWriters := 3
	numWritesPerWriter := 15
	for i := 0; i < numWriters; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()

			for j := 0; j < numWritesPerWriter; j++ {
				idemKey := fmt.Sprintf("concurrent-read-write-%d-%d", id, j)
				err := bankSvc.Transfer(ctx, account1, account2, int64(10), "Concurrent transfer", idemKey)
				if err != nil {
					writeErrorsChan <- err
				} else {
					writeCount.Add(1)
				}

				time.Sleep(2 * time.Millisecond)
			}
		}(i)
	}

	wg.Wait()
	close(readErrorsChan)
	close(writeErrorsChan)

	// Collect errors
	var readErrors, writeErrors []error
	for err := range readErrorsChan {
		readErrors = append(readErrors, err)
	}
	for err := range writeErrorsChan {
		writeErrors = append(writeErrors, err)
	}

	require.Empty(t, readErrors, "Balance reads should not error")
	require.Empty(t, writeErrors, "Concurrent transfers should not error")

	// Verify final state
	bal1, err := bankSvc.GetBalance(ctx, account1)
	require.NoError(t, err)

	bal2, err := bankSvc.GetBalance(ctx, account2)
	require.NoError(t, err)

	assert.Equal(t, 2*initialBalance, bal1+bal2, "Total balance should be conserved")

	t.Logf("Completed %d reads and %d writes without errors", readCount.Load(), writeCount.Load())
	t.Logf("Final balances - Account1: %d, Account2: %d", bal1, bal2)
}

// TestRaceConditionOnSnapshot tests for race conditions on balance snapshot updates
func TestRaceConditionOnSnapshot(t *testing.T) {
	ctx := context.Background()
	db, rdb, cleanup := setupTestDB(t, ctx)
	defer cleanup()

	bankSvc := NewBankService(db, rdb, 0)

	// Setup test account
	account := uuid.New().String()
	createAccountWithBalance(t, ctx, bankSvc, account, int64(0))

	// Another account to transfer from
	sourceAccount := uuid.New().String()
	createAccountWithBalance(t, ctx, bankSvc, sourceAccount, int64(100000))

	// Many concurrent deposits to the same account
	numGoroutines := 15
	numTransfersPerGoroutine := 5
	transferAmount := int64(100)

	var wg sync.WaitGroup
	errorsChan := make(chan error, numGoroutines*numTransfersPerGoroutine)

	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()

			for j := 0; j < numTransfersPerGoroutine; j++ {
				idemKey := fmt.Sprintf("snapshot-race-%d-%d", id, j)
				err := bankSvc.Transfer(ctx, sourceAccount, account, transferAmount, "Deposit", idemKey)
				if err != nil {
					errorsChan <- err
				}
			}
		}(i)
	}

	wg.Wait()
	close(errorsChan)

	// Collect errors
	var errors []error
	for err := range errorsChan {
		errors = append(errors, err)
	}

	require.Empty(t, errors, "Snapshot race condition test should not produce errors")

	// Verify final balance is correct
	balance, err := bankSvc.GetBalance(ctx, account)
	require.NoError(t, err)

	expectedBalance := int64(numGoroutines * numTransfersPerGoroutine * int(transferAmount))
	assert.Equal(t, expectedBalance, balance, "Balance should equal sum of all deposits")

	t.Logf("Final balance: %d (expected: %d)", balance, expectedBalance)
}

// TestTransferWithTimeVariance tests concurrent transfers with varying delays
// to simulate real-world conditions
func TestTransferWithTimeVariance(t *testing.T) {
	ctx := context.Background()
	db, rdb, cleanup := setupTestDB(t, ctx)
	defer cleanup()

	bankSvc := NewBankService(db, rdb, 0)

	// Setup circular transfer scenario: A -> B -> C -> A
	accountA := uuid.New().String()
	accountB := uuid.New().String()
	accountC := uuid.New().String()

	initialBalance := int64(30000)
	createAccountWithBalance(t, ctx, bankSvc, accountA, initialBalance)
	createAccountWithBalance(t, ctx, bankSvc, accountB, initialBalance)
	createAccountWithBalance(t, ctx, bankSvc, accountC, initialBalance)

	numRounds := 10
	transferAmount := int64(100)

	var wg sync.WaitGroup
	errorsChan := make(chan error, numRounds*3)

	for round := 0; round < numRounds; round++ {
		// A -> B
		wg.Add(1)
		go func(r int) {
			defer wg.Done()
			idemKey := fmt.Sprintf("transfer-ab-%d", r)
			err := bankSvc.Transfer(ctx, accountA, accountB, transferAmount, "A to B", idemKey)
			if err != nil {
				errorsChan <- err
			}
			time.Sleep(time.Duration(r%3) * time.Millisecond)
		}(round)

		// B -> C
		wg.Add(1)
		go func(r int) {
			defer wg.Done()
			idemKey := fmt.Sprintf("transfer-bc-%d", r)
			err := bankSvc.Transfer(ctx, accountB, accountC, transferAmount, "B to C", idemKey)
			if err != nil {
				errorsChan <- err
			}
			time.Sleep(time.Duration(r%4) * time.Millisecond)
		}(round)

		// C -> A
		wg.Add(1)
		go func(r int) {
			defer wg.Done()
			idemKey := fmt.Sprintf("transfer-ca-%d", r)
			err := bankSvc.Transfer(ctx, accountC, accountA, transferAmount, "C to A", idemKey)
			if err != nil {
				errorsChan <- err
			}
			time.Sleep(time.Duration(r%5) * time.Millisecond)
		}(round)
	}

	wg.Wait()
	close(errorsChan)

	// Collect errors
	var errors []error
	for err := range errorsChan {
		errors = append(errors, err)
	}

	require.Empty(t, errors, "Circular transfers should not produce errors")

	// All balances should remain the same in a circular transfer
	balA, err := bankSvc.GetBalance(ctx, accountA)
	require.NoError(t, err)

	balB, err := bankSvc.GetBalance(ctx, accountB)
	require.NoError(t, err)

	balC, err := bankSvc.GetBalance(ctx, accountC)
	require.NoError(t, err)

	assert.Equal(t, initialBalance, balA, "Account A should maintain initial balance")
	assert.Equal(t, initialBalance, balB, "Account B should maintain initial balance")
	assert.Equal(t, initialBalance, balC, "Account C should maintain initial balance")

	totalBalance := balA + balB + balC
	expectedTotal := 3 * initialBalance
	assert.Equal(t, expectedTotal, totalBalance, "Total balance should be conserved")

	t.Logf("Circular transfers completed - A: %d, B: %d, C: %d", balA, balB, balC)
}

// Helper function to setup test database and Redis
func setupTestDB(t *testing.T, ctx context.Context) (*repository.DB, *redis.Client, func()) {
	// Use environment-based connection string or default
	connStr := "postgres://postgres:postgres@localhost:5432/core_bank_test?sslmode=disable"

	db, err := repository.NewDB(ctx, connStr)
	if err != nil {
		t.Skipf("Skipping test: could not connect to test database: %v", err)
	}

	// Setup Redis client
	rdb := redis.NewClient(&redis.Options{
		Addr: "localhost:6379",
		DB:   1, // Use a different DB for testing
	})

	// Test Redis connection
	if err := rdb.Ping(ctx).Err(); err != nil {
		db.Close()
		t.Skipf("Skipping test: could not connect to Redis: %v", err)
	}

	// Cleanup function
	cleanup := func() {
		db.Close()
		_ = rdb.Close()
	}

	return db, rdb, cleanup
}

// Helper function to create an account with an initial balance
func createAccountWithBalance(t *testing.T, ctx context.Context, bankSvc *BankService, accountID string, balance int64) {
	if balance <= 0 {
		return
	}

	// Create a dummy source account if needed
	sourceID := uuid.New().String()

	// Transfer from source to the target account
	idemKey := fmt.Sprintf("init-%s-%d", accountID, time.Now().UnixNano())
	err := bankSvc.Transfer(ctx, sourceID, accountID, balance, "Initial balance", idemKey)
	require.NoError(t, err, "Failed to create initial balance for account %s", accountID)
}

// BenchmarkConcurrentTransfers benchmarks concurrent transfer performance
func BenchmarkConcurrentTransfers(b *testing.B) {
	ctx := context.Background()
	db, rdb, cleanup := setupTestDB(&testing.T{}, ctx)
	defer cleanup()

	bankSvc := NewBankService(db, rdb, 0)

	// Setup accounts
	account1 := uuid.New().String()
	account2 := uuid.New().String()

	createAccountWithBalance(&testing.T{}, ctx, bankSvc, account1, int64(b.N*1000))
	createAccountWithBalance(&testing.T{}, ctx, bankSvc, account2, int64(b.N*1000))

	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		idemKey := fmt.Sprintf("bench-%d", i)
		_ = bankSvc.Transfer(ctx, account1, account2, 10, "Benchmark transfer", idemKey)
	}
}
