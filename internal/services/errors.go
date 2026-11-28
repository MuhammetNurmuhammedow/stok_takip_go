package services

import "errors"

var (
	ErrInvalidCredentials = errors.New("invalid username or password")
	ErrTenantNotFound     = errors.New("tenant not found")
	ErrTenantSuspended    = errors.New("tenant is suspended")
	ErrLicenseExpired     = errors.New("license has expired")
	ErrInvalidID          = errors.New("invalid ID format")
	ErrNotFound           = errors.New("record not found")
	ErrInsufficientStock  = errors.New("insufficient stock")
	ErrSaleAlreadyCancelled = errors.New("sale is already cancelled")
	ErrNoItems            = errors.New("no items provided")
	ErrDuplicateEntry     = errors.New("duplicate entry")
	ErrInvalidAmount      = errors.New("invalid amount")
	ErrCustomerRequired   = errors.New("customer is required for credit sales")
	ErrNoUnpaidCredit     = errors.New("customer has no unpaid credit sales")
)
