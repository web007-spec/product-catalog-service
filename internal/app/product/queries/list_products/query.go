// Package list_products implements the List Products query.
package list_products

import (
	"context"

	"github.com/web007-spec/product-catalog-service/internal/app/product/contracts"
)

// Query implements the List Products query with pagination and category filtering.
type Query struct {
	readModel contracts.ProductReadModel
}

// NewQuery creates a new ListProducts query handler.
func NewQuery(rm contracts.ProductReadModel) *Query {
	return &Query{readModel: rm}
}

// Execute retrieves a paginated list of active products.
func (q *Query) Execute(ctx context.Context, params contracts.ListParams) (*contracts.ProductListResult, error) {
	if params.PageSize <= 0 {
		params.PageSize = 20 // default page size
	}
	if params.PageSize > 100 {
		params.PageSize = 100 // max page size
	}

	return q.readModel.ListActive(ctx, params)
}
