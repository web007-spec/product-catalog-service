// Package activate_product implements the Activate/Deactivate Product use cases.
package activate_product

import (
	"context"

	"github.com/web007-spec/product-catalog-service/internal/app/product/contracts"
	"github.com/web007-spec/product-catalog-service/internal/pkg/clock"
	"github.com/web007-spec/product-catalog-service/internal/pkg/committer"
)

// ActivateInteractor implements the Activate Product use case.
type ActivateInteractor struct {
	repo      contracts.ProductRepository
	outbox    contracts.OutboxRepository
	committer *committer.Committer
	clock     clock.Clock
}

// NewActivateInteractor creates a new Activate interactor.
func NewActivateInteractor(
	repo contracts.ProductRepository,
	outbox contracts.OutboxRepository,
	c *committer.Committer,
	clk clock.Clock,
) *ActivateInteractor {
	return &ActivateInteractor{
		repo:      repo,
		outbox:    outbox,
		committer: c,
		clock:     clk,
	}
}

// Execute activates a product following the Golden Mutation Pattern.
func (it *ActivateInteractor) Execute(ctx context.Context, productID string) error {
	// 1. Load aggregate
	product, err := it.repo.FindByID(ctx, productID)
	if err != nil {
		return err
	}

	// 2. Domain logic
	now := it.clock.Now()
	if err := product.Activate(now); err != nil {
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

// DeactivateInteractor implements the Deactivate Product use case.
type DeactivateInteractor struct {
	repo      contracts.ProductRepository
	outbox    contracts.OutboxRepository
	committer *committer.Committer
	clock     clock.Clock
}

// NewDeactivateInteractor creates a new Deactivate interactor.
func NewDeactivateInteractor(
	repo contracts.ProductRepository,
	outbox contracts.OutboxRepository,
	c *committer.Committer,
	clk clock.Clock,
) *DeactivateInteractor {
	return &DeactivateInteractor{
		repo:      repo,
		outbox:    outbox,
		committer: c,
		clock:     clk,
	}
}

// Execute deactivates a product following the Golden Mutation Pattern.
func (it *DeactivateInteractor) Execute(ctx context.Context, productID string) error {
	// 1. Load aggregate
	product, err := it.repo.FindByID(ctx, productID)
	if err != nil {
		return err
	}

	// 2. Domain logic
	now := it.clock.Now()
	if err := product.Deactivate(now); err != nil {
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
