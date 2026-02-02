package main

import (
	"context"
	"fmt"
	"log"

	"github.com/Dubjay18/ledgerflow/internal/repository"
	"github.com/Dubjay18/ledgerflow/internal/service"
	"github.com/Dubjay18/ledgerflow/pkg/config"
	"github.com/Dubjay18/ledgerflow/pkg/models"
	"github.com/redis/go-redis/v9"
)

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	log.Printf("Starting Core Bank Application (Environment: %s)", cfg.GetEnvironment())

	ctx := context.Background()

	// Connect to database
	db, err := repository.NewDB(ctx, cfg.GetDatabaseURL())
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	// Create repository
	repo := repository.NewRepository(db)

	// Connect to Redis
	redisOpts := &redis.Options{
		Addr: cfg.GetRedisAddr(),
		DB:   0,
	}
	if cfg.GetRedisPassword() != "" {
		redisOpts.Password = cfg.GetRedisPassword()
	}

	rdb := redis.NewClient(redisOpts)

	if err := rdb.Ping(ctx).Err(); err != nil {
		log.Printf("warning: failed to ping redis: %v", err)
	}

	bankSvc := service.NewBankService(db, rdb, 0)
	_ = bankSvc

	// Example: Create a transaction with ledger entries
	tx := &models.Transaction{}
	entries := []*models.LedgerEntry{
		{
			Amount:      1000,
			Description: "Deposit",
			Direction:   models.CREDIT,
		},
		{
			Amount:      1000,
			Description: "Cash",
			Direction:   models.DEBIT,
		},
	}

	if err := repo.CreateTransactionWithEntries(ctx, tx, entries); err != nil {
		log.Fatalf("Failed to create transaction: %v", err)
	}

	fmt.Printf("Created transaction with ID: %s\n", tx.ID)

	// Example: Retrieve transaction with entries
	retrievedTx, retrievedEntries, err := repo.GetTransactionWithEntries(ctx, tx.ID.String())
	if err != nil {
		log.Fatalf("Failed to retrieve transaction: %v", err)
	}

	fmt.Printf("Retrieved transaction: %+v\n", retrievedTx)
	fmt.Printf("With %d ledger entries\n", len(retrievedEntries))
	for _, entry := range retrievedEntries {
		fmt.Printf("  Entry: %+v\n", entry)
	}
}
