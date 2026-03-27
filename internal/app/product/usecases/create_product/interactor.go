// Package create_product implements the Create Product use case following the Golden Mutation Pattern.
package create_product

import (
	"context"

	"github.com/google/uuid"

	"github.com/web007-spec/product-catalog-service/internal/app/product/contracts"
	"github.com/web007-spec/product-catalog-service/internal/app/product/domain"
	"github.com/web007-spec/product-catalog-service/internal/pkg/clock"
	"github.com/web007-spec/product-catalog-service/internal/pkg/committer"
)

// Request holds the input data for creating a product.
type Request struct {
	Name               string
	Description        string
	Category           string
	BasePriceNumerator int64
	BasePriceDenominator int64
}

// Interactor implements the Create Product use case.
type Interactor struct {
	repo      contracts.ProductRepository
	outbox    contracts.OutboxRepository
	committer *committer.Committer
	clock     clock.Clock
}

// NewInteractor creates a new CreateProduct interactor.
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

// Execute creates a new product following the Golden Mutation Pattern:
// 1. Create aggregate  2. Domain validation  3. Build commit plan
// 4. Get mutations from repo  5. Add outbox events  6. Apply plan
func (it *Interactor) Execute(ctx context.Context, req Request) (string, error) {
	// 1. Create domain aggregate
	id := uuid.New().String()
	basePrice := domain.NewMoney(req.BasePriceNumerator, req.BasePriceDenominator)
	now := it.clock.Now()

	product, err := domain.NewProduct(id, req.Name, req.Description, req.Category, basePrice, now)
	if err != nil {
		return "", err
	}

	// 3. Build commit plan
	plan := committer.NewPlan()

	// 4. Get mutations from repository (repo returns, doesn't apply)
	if mut := it.repo.InsertMut(product); mut != nil {
		plan.Add(mut)
	}

	// 5. Add outbox events
	for _, event := range product.DomainEvents() {
		if mut := it.outbox.InsertEventMut(event); mut != nil {
			plan.Add(mut)
		}
	}

	// 6. Apply plan atomically
	if err := it.committer.Apply(ctx, plan); err != nil {
		return "", err
	}

	return product.ID(), nil
}
