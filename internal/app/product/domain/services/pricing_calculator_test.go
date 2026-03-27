package services_test

import (
	"math/big"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/web007-spec/product-catalog-service/internal/app/product/domain"
	"github.com/web007-spec/product-catalog-service/internal/app/product/domain/services"
)

func TestPricingCalculator_CalculateEffectivePrice_NoDiscount(t *testing.T) {
	calc := services.NewPricingCalculator()
	basePrice := domain.NewMoney(1999, 100)
	now := time.Date(2026, 2, 16, 12, 0, 0, 0, time.UTC)

	p, err := domain.NewProduct("prod-1", "Widget", "desc", "electronics", basePrice, now)
	require.NoError(t, err)

	effective := calc.CalculateEffectivePrice(p, now)
	assert.Equal(t, "19.99", effective.String())
}

func TestPricingCalculator_CalculateEffectivePrice_WithDiscount(t *testing.T) {
	calc := services.NewPricingCalculator()
	basePrice := domain.NewMoney(10000, 100) // $100.00
	now := time.Date(2026, 2, 16, 12, 0, 0, 0, time.UTC)
	end := now.Add(30 * 24 * time.Hour)

	p, err := domain.NewProduct("prod-1", "Widget", "desc", "electronics", basePrice, now)
	require.NoError(t, err)
	require.NoError(t, p.Activate(now))

	discount, _ := domain.NewDiscount(big.NewRat(25, 1), now, end)
	require.NoError(t, p.ApplyDiscount(discount, now))

	effective := calc.CalculateEffectivePrice(p, now)
	assert.Equal(t, "75.00", effective.String()) // $100 - 25% = $75
}

func TestPricingCalculator_CalculateDiscountAmount(t *testing.T) {
	calc := services.NewPricingCalculator()
	basePrice := domain.NewMoney(10000, 100) // $100.00

	amount := calc.CalculateDiscountAmount(basePrice, big.NewRat(20, 1))
	assert.Equal(t, "20.00", amount.String()) // 20% of $100 = $20
}

func TestPricingCalculator_CalculateDiscountAmount_Zero(t *testing.T) {
	calc := services.NewPricingCalculator()
	basePrice := domain.NewMoney(10000, 100)

	amount := calc.CalculateDiscountAmount(basePrice, nil)
	assert.Equal(t, "0.00", amount.String())
}
