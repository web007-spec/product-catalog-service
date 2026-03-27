// Package remove_discount implements the Remove Discount use case.
package remove_discount

import (
	"context"

	"github.com/web007-spec/product-catalog-service/internal/app/product/contracts"
	"github.com/web007-spec/product-catalog-service/internal/pkg/clock"
	"github.com/web007-spec/product-catalog-service/internal/pkg/committer"
)

// Interactor implements the Remove Discount use case.
type Interactor struct {
	repo      contracts.ProductRepository
	outbox    contracts.OutboxRepository
	committer *committer.Committer
	clock     clock.Clock
}

// NewInteractor creates a new RemoveDiscount interactor.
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

// Execute removes a discount from a product following the Golden Mutation Pattern.
func (it *Interactor) Execute(ctx context.Context, productID string) error {
	// 1. Load aggregate
	product, err := it.repo.FindByID(ctx, productID)
	if err != nil {
		return err
	}

	// 2. Domain logic
	now := it.clock.Now()
	if err := product.RemoveDiscount(now); err != nil {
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
	return it.committer.Apply(ctx, plan)
}
