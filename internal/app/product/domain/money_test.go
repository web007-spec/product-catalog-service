package domain_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/web007-spec/product-catalog-service/internal/app/product/domain"
)

func TestNewMoney(t *testing.T) {
	m := domain.NewMoney(1999, 100)
	assert.Equal(t, "19.99", m.String())
	assert.Equal(t, int64(1999), m.Numerator())
	assert.Equal(t, int64(100), m.Denominator())
}

func TestMoney_IsNegative(t *testing.T) {
	m := domain.NewMoney(-100, 1)
	assert.True(t, m.IsNegative())

	m2 := domain.NewMoney(100, 1)
	assert.False(t, m2.IsNegative())
}

func TestMoney_IsZero(t *testing.T) {
	m := domain.NewMoney(0, 1)
	assert.True(t, m.IsZero())

	m2 := domain.NewMoney(100, 1)
	assert.False(t, m2.IsZero())
}

func TestMoney_Equals(t *testing.T) {
	m1 := domain.NewMoney(1999, 100)
	m2 := domain.NewMoney(1999, 100)
	m3 := domain.NewMoney(2000, 100)

	assert.True(t, m1.Equals(m2))
	assert.False(t, m1.Equals(m3))
	assert.False(t, m1.Equals(nil))
}

func TestMoney_ZeroDenominator(t *testing.T) {
	// Should default to denominator 1
	m := domain.NewMoney(100, 0)
	assert.Equal(t, "100.00", m.String())
}

func TestMoney_String_Precision(t *testing.T) {
	tests := []struct {
		num, denom int64
		expected   string
	}{
		{1000, 100, "10.00"},
		{1, 3, "0.33"},
		{2999, 100, "29.99"},
		{0, 1, "0.00"},
	}

	for _, tt := range tests {
		m := domain.NewMoney(tt.num, tt.denom)
		assert.Equal(t, tt.expected, m.String(), "Money(%d/%d)", tt.num, tt.denom)
	}
}
