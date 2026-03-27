// Package contracts defines the interfaces for the product domain's infrastructure dependencies.
package contracts

import (
	"context"

	"cloud.google.com/go/spanner"

	"github.com/web007-spec/product-catalog-service/internal/app/product/domain"
)

// ProductRepository defines the contract for persisting Product aggregates.
// Repositories return mutations — they NEVER apply them directly.
type ProductRepository interface {
	// FindByID loads a Product aggregate by its ID.
	FindByID(ctx context.Context, id string) (*domain.Product, error)

	// InsertMut returns a Spanner mutation for inserting a new product.
	InsertMut(product *domain.Product) *spanner.Mutation

	// UpdateMut returns a Spanner mutation for updating changed product fields.
	// It reads the change tracker to determine which columns to update.
	UpdateMut(product *domain.Product) *spanner.Mutation
}

// OutboxRepository defines the contract for the transactional outbox.
type OutboxRepository interface {
	// InsertEventMut returns a Spanner mutation for storing a domain event in the outbox.
	InsertEventMut(event domain.DomainEvent) *spanner.Mutation
}
