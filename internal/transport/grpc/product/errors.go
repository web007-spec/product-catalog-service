package product

import (
	"errors"
	"fmt"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/web007-spec/product-catalog-service/internal/app/product/domain"
)

// Validation errors for gRPC request validation.
var (
	errNameRequired     = fmt.Errorf("name is required")
	errCategoryRequired = fmt.Errorf("category is required")
	errDenominatorZero  = fmt.Errorf("base_price_denominator cannot be zero")
)

// mapDomainErrorToGRPC maps domain errors to appropriate gRPC status codes.
func mapDomainErrorToGRPC(err error) error {
	switch {
	case errors.Is(err, domain.ErrProductNotFound):
		return status.Error(codes.NotFound, err.Error())

	case errors.Is(err, domain.ErrEmptyProductID),
		errors.Is(err, domain.ErrEmptyProductName),
		errors.Is(err, domain.ErrEmptyCategory),
		errors.Is(err, domain.ErrInvalidPrice),
		errors.Is(err, domain.ErrInvalidDiscount),
		errors.Is(err, domain.ErrInvalidDiscountPeriod):
		return status.Error(codes.InvalidArgument, err.Error())

	case errors.Is(err, domain.ErrProductNotActive),
		errors.Is(err, domain.ErrProductArchived),
		errors.Is(err, domain.ErrAlreadyActive),
		errors.Is(err, domain.ErrAlreadyInactive),
		errors.Is(err, domain.ErrNoDiscount):
		return status.Error(codes.FailedPrecondition, err.Error())

	default:
		return status.Error(codes.Internal, "internal server error")
	}
}
