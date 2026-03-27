package services

import (
	"math/big"
	"time"

	"github.com/web007-spec/product-catalog-service/internal/app/product/domain"
)

// PricingCalculator is a domain service for calculating product prices.
type PricingCalculator struct{}

// NewPricingCalculator creates a new PricingCalculator.
func NewPricingCalculator() *PricingCalculator {
	return &PricingCalculator{}
}

// CalculateEffectivePrice returns the product's price after discounts.
// If the product has no active discount at the given time, the base price is returned.
func (pc *PricingCalculator) CalculateEffectivePrice(product *domain.Product, now time.Time) *domain.Money {
	return product.EffectivePrice(now)
}

// CalculateDiscountAmount returns the absolute discount amount.
func (pc *PricingCalculator) CalculateDiscountAmount(basePrice *domain.Money, discountPercent *big.Rat) *domain.Money {
	if discountPercent == nil || discountPercent.Sign() == 0 {
		return domain.NewMoney(0, 1)
	}

	amount := new(big.Rat).Mul(
		basePrice.Amount(),
		new(big.Rat).Quo(discountPercent, big.NewRat(100, 1)),
	)

	return domain.NewMoneyFromRat(amount)
}
