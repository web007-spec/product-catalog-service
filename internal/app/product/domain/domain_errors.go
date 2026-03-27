package domain

import "errors"

// Domain errors represent business rule violations.
// These are sentinel errors that can be checked with errors.Is().
var (
	ErrEmptyProductID      = errors.New("product id cannot be empty")
	ErrEmptyProductName    = errors.New("product name cannot be empty")
	ErrEmptyCategory       = errors.New("category cannot be empty")
	ErrInvalidPrice        = errors.New("base price must be a non-negative value")
	ErrInvalidDiscount     = errors.New("discount percentage must be between 0 and 100")
	ErrInvalidDiscountPeriod = errors.New("discount period is invalid")
	ErrProductNotActive    = errors.New("product must be active to perform this operation")
	ErrProductArchived     = errors.New("cannot modify an archived product")
	ErrAlreadyActive       = errors.New("product is already active")
	ErrAlreadyInactive     = errors.New("product is already inactive")
	ErrNoDiscount          = errors.New("product has no discount to remove")
	ErrProductNotFound     = errors.New("product not found")
)
