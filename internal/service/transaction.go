package service

import (
	"context"
	"fmt"

	"github.com/Dubjay18/ledgerflow/internal/repository"
	"github.com/jackc/pgx/v5"
)

// TxFunc is a function that executes within a database transaction
type TxFunc func(repo *repository.Repository) error

// withTransaction executes a function within a database transaction.
// It handles begin, commit, rollback, and panic recovery automatically.
// The transaction is committed if fn returns nil, otherwise it's rolled back.
func (b *BankService) withTransaction(ctx context.Context, fn TxFunc) (err error) {
	// Begin transaction
	tx, err := b.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}

	// Ensure cleanup on panic or error
	defer func() {
		if p := recover(); p != nil {
			// Rollback on panic, then re-panic
			_ = tx.Rollback(ctx)
			panic(p)
		} else if err != nil {
			// Rollback on error
			_ = tx.Rollback(ctx)
		}
	}()

	// Create repository with transaction
	repo := repository.NewRepository(tx)

	// Execute the function
	if err = fn(repo); err != nil {
		return err
	}

	// Commit transaction
	if err = tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit transaction: %w", err)
	}

	return nil
}

// withTransactionResult executes a function within a database transaction and returns a result.
// It handles begin, commit, rollback, and panic recovery automatically.
func withTransactionResult[T any](ctx context.Context, db interface {
	Begin(context.Context) (pgx.Tx, error)
}, fn func(repo *repository.Repository) (T, error)) (result T, err error) {
	// Begin transaction
	tx, err := db.Begin(ctx)
	if err != nil {
		return result, fmt.Errorf("begin transaction: %w", err)
	}

	// Ensure cleanup on panic or error
	defer func() {
		if p := recover(); p != nil {
			// Rollback on panic, then re-panic
			_ = tx.Rollback(ctx)
			panic(p)
		} else if err != nil {
			// Rollback on error
			_ = tx.Rollback(ctx)
		}
	}()

	// Create repository with transaction
	repo := repository.NewRepository(tx)

	// Execute the function
	result, err = fn(repo)
	if err != nil {
		return result, err
	}

	// Commit transaction
	if err = tx.Commit(ctx); err != nil {
		return result, fmt.Errorf("commit transaction: %w", err)
	}

	return result, nil
}

// TxOptions contains options for transaction handling
type TxOptions struct {
	// IsolationLevel sets the transaction isolation level
	// Options: pgx.Serializable, pgx.RepeatableRead, pgx.ReadCommitted, pgx.ReadUncommitted
	IsolationLevel pgx.TxIsoLevel

	// AccessMode sets whether the transaction is read-only
	AccessMode pgx.TxAccessMode
}

// DefaultTxOptions returns the default transaction options
func DefaultTxOptions() TxOptions {
	return TxOptions{
		IsolationLevel: pgx.ReadCommitted,
		AccessMode:     pgx.ReadWrite,
	}
}

// SerializableTxOptions returns transaction options for serializable isolation
func SerializableTxOptions() TxOptions {
	return TxOptions{
		IsolationLevel: pgx.Serializable,
		AccessMode:     pgx.ReadWrite,
	}
}

// ReadOnlyTxOptions returns transaction options for read-only transactions
func ReadOnlyTxOptions() TxOptions {
	return TxOptions{
		IsolationLevel: pgx.ReadCommitted,
		AccessMode:     pgx.ReadOnly,
	}
}
