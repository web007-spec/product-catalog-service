// Package get_product implements the Get Product query.
package get_product

import (
	"context"
	"time"

	"github.com/web007-spec/product-catalog-service/internal/app/product/contracts"
)

// Query implements the Get Product by ID query.
type Query struct {
	readModel contracts.ProductReadModel
}

// NewQuery creates a new GetProduct query handler.
func NewQuery(rm contracts.ProductReadModel) *Query {
	return &Query{readModel: rm}
}

// Execute retrieves a product by ID with the effective price calculated.
func (q *Query) Execute(ctx context.Context, productID string, now time.Time) (*contracts.ProductDTO, error) {
	return q.readModel.GetByID(ctx, productID, now)
}
