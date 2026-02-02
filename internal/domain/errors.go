package domain

import (
	"errors"
	"fmt"
)


var (
	
	ErrAccountNotFound = errors.New("account not found")
	ErrAccountAlreadyExists = errors.New("account already exists")
	ErrAccountClosed = errors.New("account is closed")
	ErrInvalidAccountID = errors.New("invalid account ID")
)


var (

	ErrInsufficientFunds = errors.New("insufficient funds")
	ErrSameAccount = errors.New("cannot transfer to same account")
	ErrInvalidAmount = errors.New("amount must be positive")
	ErrTransferNotFound = errors.New("transfer not found")
	ErrDuplicateTransfer = errors.New("duplicate transfer")
)


var (
	
	ErrCurrencyMismatch = errors.New("currency mismatch between accounts")
	ErrUnsupportedCurrency = errors.New("unsupported currency")
)

var (

	ErrValidationFailed = errors.New("validation failed")
	ErrMissingRequiredField = errors.New("missing required field")
	ErrInvalidDecimalValue = errors.New("invalid decimal value")
)


// TransferError wraps transfer-specific context for better error messages
type TransferError struct {
	Err           error
	FromAccountID string
	ToAccountID   string
	Amount        string
	Reason        string
}

func (e *TransferError) Error() string {
	if e.Reason != "" {
		return fmt.Sprintf("transfer from %s to %s of %s failed: %s: %v",
			e.FromAccountID, e.ToAccountID, e.Amount, e.Reason, e.Err)
	}
	return fmt.Sprintf("transfer from %s to %s of %s failed: %v",
		e.FromAccountID, e.ToAccountID, e.Amount, e.Err)
}

func (e *TransferError) Unwrap() error { return e.Err }

// NewTransferError creates a new TransferError with the given context
func NewTransferError(err error, from, to, amount, reason string) *TransferError {
	return &TransferError{
		Err:           err,
		FromAccountID: from,
		ToAccountID:   to,
		Amount:        amount,
		Reason:        reason,
	}
}

// AccountError wraps account-specific context for better error messages
type AccountError struct {
	Err       error
	AccountID string
	Operation string
}

func (e *AccountError) Error() string {
	return fmt.Sprintf("account %s %s: %v", e.AccountID, e.Operation, e.Err)
}

func (e *AccountError) Unwrap() error { return e.Err }

// NewAccountError creates a new AccountError with the given context
func NewAccountError(err error, accountID, operation string) *AccountError {
	return &AccountError{
		Err:       err,
		AccountID: accountID,
		Operation: operation,
	}
}

// ValidationError contains details about validation failures
type ValidationError struct {
	Fields map[string]string // field name -> error message
}

func (e *ValidationError) Error() string {
	if len(e.Fields) == 1 {
		for field, msg := range e.Fields {
			return fmt.Sprintf("validation failed: %s: %s", field, msg)
		}
	}
	return fmt.Sprintf("validation failed: %d errors", len(e.Fields))
}

func (e *ValidationError) Unwrap() error { return ErrValidationFailed }

// NewValidationError creates a new ValidationError
func NewValidationError() *ValidationError {
	return &ValidationError{
		Fields: make(map[string]string),
	}
}

// Add adds a field error to the validation error
func (e *ValidationError) Add(field, message string) {
	e.Fields[field] = message
}

// HasErrors returns true if there are any validation errors
func (e *ValidationError) HasErrors() bool {
	return len(e.Fields) > 0
}
