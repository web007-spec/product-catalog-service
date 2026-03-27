package domain_test

import (
	"math/big"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/web007-spec/product-catalog-service/internal/app/product/domain"
)

func TestNewDiscount_Success(t *testing.T) {
	start := time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC)
	end := time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC)

	d, err := domain.NewDiscount(big.NewRat(20, 1), start, end)
	require.NoError(t, err)

	pct := d.Percentage()
	expected := big.NewRat(20, 1)
	assert.Equal(t, 0, pct.Cmp(expected))
	assert.Equal(t, start, d.StartDate())
	assert.Equal(t, end, d.EndDate())
}

func TestNewDiscount_ZeroPercent(t *testing.T) {
	start := time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC)
	end := time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC)

	_, err := domain.NewDiscount(big.NewRat(0, 1), start, end)
	assert.ErrorIs(t, err, domain.ErrInvalidDiscount)
}

func TestNewDiscount_NegativePercent(t *testing.T) {
	start := time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC)
	end := time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC)

	_, err := domain.NewDiscount(big.NewRat(-10, 1), start, end)
	assert.ErrorIs(t, err, domain.ErrInvalidDiscount)
}

func TestNewDiscount_Over100Percent(t *testing.T) {
	start := time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC)
	end := time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC)

	_, err := domain.NewDiscount(big.NewRat(101, 1), start, end)
	assert.ErrorIs(t, err, domain.ErrInvalidDiscount)
}

func TestNewDiscount_InvalidPeriod(t *testing.T) {
	start := time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC)
	end := time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC)

	_, err := domain.NewDiscount(big.NewRat(20, 1), start, end)
	assert.ErrorIs(t, err, domain.ErrInvalidDiscountPeriod)
}

func TestNewDiscount_SameStartEnd(t *testing.T) {
	sameTime := time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC)

	_, err := domain.NewDiscount(big.NewRat(20, 1), sameTime, sameTime)
	assert.ErrorIs(t, err, domain.ErrInvalidDiscountPeriod)
}

func TestNewDiscount_NilPercent(t *testing.T) {
	start := time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC)
	end := time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC)

	_, err := domain.NewDiscount(nil, start, end)
	assert.ErrorIs(t, err, domain.ErrInvalidDiscount)
}

func TestDiscount_IsValidAt(t *testing.T) {
	start := time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC)
	end := time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC)

	d, err := domain.NewDiscount(big.NewRat(20, 1), start, end)
	require.NoError(t, err)

	// Before end: valid
	assert.True(t, d.IsValidAt(time.Date(2026, 2, 15, 0, 0, 0, 0, time.UTC)))

	// After end: invalid
	assert.False(t, d.IsValidAt(time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC)))
}

func TestDiscount_IsActiveAt(t *testing.T) {
	start := time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC)
	end := time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC)

	d, err := domain.NewDiscount(big.NewRat(20, 1), start, end)
	require.NoError(t, err)

	// Before start: not active
	assert.False(t, d.IsActiveAt(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)))

	// At start: active
	assert.True(t, d.IsActiveAt(start))

	// During: active
	assert.True(t, d.IsActiveAt(time.Date(2026, 2, 15, 0, 0, 0, 0, time.UTC)))

	// At end: not active (exclusive)
	assert.False(t, d.IsActiveAt(end))

	// After end: not active
	assert.False(t, d.IsActiveAt(time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC)))
}
