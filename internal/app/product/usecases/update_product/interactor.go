// Package update_product implements the Update Product use case.
package update_product

import (
	"context"

	"github.com/web007-spec/product-catalog-service/internal/app/product/contracts"
	"github.com/web007-spec/product-catalog-service/internal/pkg/clock"
	"github.com/web007-spec/product-catalog-service/internal/pkg/committer"
)

// Request holds the input data for updating a product.
type Request struct {
	ProductID   string
	Name        string
	Description string
	Category    string
}

// Interactor implements the Update Product use case.
type Interactor struct {
	repo      contracts.ProductRepository
	outbox    contracts.OutboxRepository
	committer *committer.Committer
	clock     clock.Clock
}

// NewInteractor creates a new UpdateProduct interactor.
func NewInteractor(
	repo contracts.ProductRepository,
	outbox contracts.OutboxRepository,
	c *committer.Committer,
	clk clock.Clock,
) *Interactor {
	return &Interactor{
		repo:      repo,
		outbox:    outbox,
		committer: c,
		clock:     clk,
	}
}

// Execute updates a product's details following the Golden Mutation Pattern.
func (it *Interactor) Execute(ctx context.Context, req Request) error {
	// 1. Load aggregate
	product, err := it.repo.FindByID(ctx, req.ProductID)
	if err != nil {
		return err
	}

	// 2. Domain logic
	now := it.clock.Now()
	if err := product.UpdateDetails(req.Name, req.Description, req.Category, now); err != nil {
		return err
	}

	// 3. Build commit plan
	plan := committer.NewPlan()

	// 4. Get mutations from repo
	if mut := it.repo.UpdateMut(product); mut != nil {
		plan.Add(mut)
	}

	// 5. Add outbox events
	for _, event := range product.DomainEvents() {
		if mut := it.outbox.InsertEventMut(event); mut != nil {
			plan.Add(mut)
		}
	}

	// 6. Apply plan
	if err := it.committer.Apply(ctx, plan); err != nil {
		return err
	}

	return nil
}
