package domain

import (
	"time"

	"github.com/google/uuid"
)

type AccountStatus int

const (
	AccountStatusInactive AccountStatus = iota
	AccountStatusActive
)

func (s AccountStatus) String() string {
	switch s {
	case AccountStatusActive:
		return "active"
	case AccountStatusInactive:
		return "inactive"
	default:
		return "unknown"
	}
}

// IsActive returns true if the account is active
func (s AccountStatus) IsActive() bool {
	return s == AccountStatusActive
}

type Account struct {
	ID        uuid.UUID
	OwnerName string
	Status    AccountStatus
	CreatedAt time.Time
	ClosedAt  *time.Time
}

func (a *Account) IsActive() bool {
	return a.Status.IsActive() && a.ClosedAt == nil
}

func (a *Account) CanTransact() bool {
	return a.IsActive()
}

func (a *Account) Validate() error {
	if a.ID == uuid.Nil {
		return ErrInvalidAccountID
	}
	if a.OwnerName == "" {
		return NewValidationErrorSingle("owner_name", "owner name is required")
	}
	return nil
}

func NewValidationErrorSingle(field, message string) *ValidationError {
	e := NewValidationError()
	e.Add(field, message)
	return e
}

type CreateAccountRequest struct {
	OwnerName string
}

// Validate validates the create account request
func (r *CreateAccountRequest) Validate() error {
	if r.OwnerName == "" {
		return NewValidationErrorSingle("owner_name", "owner name is required")
	}
	return nil
}
