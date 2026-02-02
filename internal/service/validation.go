package service

import (
	"github.com/Dubjay18/ledgerflow/internal/domain"
	"github.com/google/uuid"
)

// Validator provides validation functions for service requests
type Validator struct{}

// NewValidator creates a new Validator
func NewValidator() *Validator {
	return &Validator{}
}

// ValidateTransferRequest validates a transfer request
func (v *Validator) ValidateTransferRequest(req *domain.TransferRequest) error {
	if req == nil {
		return domain.NewValidationErrorSingle("request", "request is nil")
	}
	return req.Validate()
}

// ValidateAccountID validates an account ID string
func (v *Validator) ValidateAccountID(id string, fieldName string) error {
	if id == "" {
		return domain.NewValidationErrorSingle(fieldName, "account ID is required")
	}

	_, err := uuid.Parse(id)
	if err != nil {
		return domain.NewValidationErrorSingle(fieldName, "invalid UUID format")
	}

	return nil
}

// ValidateAmount validates a transfer amount
func (v *Validator) ValidateAmount(amount int64, fieldName string) error {
	if amount <= 0 {
		return domain.NewValidationErrorSingle(fieldName, "amount must be positive")
	}
	return nil
}

// ValidateIdempotencyKey validates an idempotency key
func (v *Validator) ValidateIdempotencyKey(key string) error {
	if key == "" {
		return domain.NewValidationErrorSingle("idempotency_key", "idempotency key is required")
	}
	if len(key) > 256 {
		return domain.NewValidationErrorSingle("idempotency_key", "idempotency key too long (max 256 chars)")
	}
	return nil
}

// ValidateCreateAccountRequest validates a create account request
func (v *Validator) ValidateCreateAccountRequest(req *domain.CreateAccountRequest) error {
	if req == nil {
		return domain.NewValidationErrorSingle("request", "request is nil")
	}
	return req.Validate()
}
