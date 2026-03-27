// Package apply_discount implements the Apply Discount use case.
package apply_discount

import (
	"context"
	"math/big"
	"time"

	"github.com/web007-spec/product-catalog-service/internal/app/product/contracts"
	"github.com/web007-spec/product-catalog-service/internal/app/product/domain"
	"github.com/web007-spec/product-catalog-service/internal/pkg/clock"
	"github.com/web007-spec/product-catalog-service/internal/pkg/committer"
)

// Request holds the input data for applying a discount.
type Request struct {
	ProductID  string
	Percentage float64
	StartDate  time.Time
	EndDate    time.Time
}

// Interactor implements the Apply Discount use case.
type Interactor struct {
	repo      contracts.ProductRepository
	outbox    contracts.OutboxRepository
	committer *committer.Committer
	clock     clock.Clock
}

// NewInteractor creates a new ApplyDiscount interactor.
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

// Execute applies a discount to a product following the Golden Mutation Pattern.
func (it *Interactor) Execute(ctx context.Context, req Request) error {
	// 1. Load aggregate
	product, err := it.repo.FindByID(ctx, req.ProductID)
	if err != nil {
		return err
	}

	// 2. Create discount value object
	percentage := new(big.Rat).SetFloat64(req.Percentage)
	discount, err := domain.NewDiscount(percentage, req.StartDate, req.EndDate)
	if err != nil {
		return err
	}

	// 3. Domain logic
	now := it.clock.Now()
	if err := product.ApplyDiscount(discount, now); err != nil {
		return err
	}

	// 4. Build commit plan
	plan := committer.NewPlan()

	// 5. Get mutations from repo
	if mut := it.repo.UpdateMut(product); mut != nil {
		plan.Add(mut)
	}

	// 6. Add outbox events
	for _, event := range product.DomainEvents() {
		if mut := it.outbox.InsertEventMut(event); mut != nil {
			plan.Add(mut)
		}
	}

	// 7. Apply plan
	if err := it.committer.Apply(ctx, plan); err != nil {
		return err
	}

	return nil
}
