package contracts

import (
	"context"
	"time"
)

// ProductReadModel defines the contract for read-side queries.
// These bypass the domain layer for optimized reads (CQRS pattern).
type ProductReadModel interface {
	// GetByID returns a product DTO by ID with effective price calculated.
	GetByID(ctx context.Context, id string, now time.Time) (*ProductDTO, error)

	// ListActive returns a paginated list of active products.
	ListActive(ctx context.Context, params ListParams) (*ProductListResult, error)
}

// ProductDTO is a read-side data transfer object returned by queries.
type ProductDTO struct {
	ID              string
	Name            string
	Description     string
	Category        string
	BasePriceNum    int64
	BasePriceDenom  int64
	DiscountPercent *float64
	EffectivePrice  string
	Status          string
	CreatedAt       string
	UpdatedAt       string
}

// ListParams holds pagination and filtering parameters for listing products.
type ListParams struct {
	Category  string
	PageSize  int32
	PageToken string
}

// ProductListResult holds a paginated result set.
type ProductListResult struct {
	Products      []*ProductDTO
	NextPageToken string
}
