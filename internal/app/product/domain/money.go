package domain

import (
	"math/big"
	"fmt"
)

// Money represents a monetary value with arbitrary precision using *big.Rat.
// This ensures exact arithmetic for financial calculations — no floating-point drift.
type Money struct {
	amount *big.Rat
}

// NewMoney creates a Money value from numerator and denominator.
// Example: NewMoney(1999, 100) = $19.99
func NewMoney(numerator, denominator int64) *Money {
	if denominator == 0 {
		denominator = 1
	}
	return &Money{
		amount: big.NewRat(numerator, denominator),
	}
}

// NewMoneyFromRat creates a Money from a *big.Rat.
func NewMoneyFromRat(r *big.Rat) *Money {
	return &Money{amount: new(big.Rat).Set(r)}
}

// Amount returns the underlying *big.Rat value.
func (m *Money) Amount() *big.Rat {
	return new(big.Rat).Set(m.amount)
}

// Numerator returns the numerator of the rational representation.
func (m *Money) Numerator() int64 {
	return m.amount.Num().Int64()
}

// Denominator returns the denominator of the rational representation.
func (m *Money) Denominator() int64 {
	return m.amount.Denom().Int64()
}

// IsNegative returns true if the money value is less than zero.
func (m *Money) IsNegative() bool {
	return m.amount.Sign() < 0
}

// IsZero returns true if the money value is zero.
func (m *Money) IsZero() bool {
	return m.amount.Sign() == 0
}

// String returns a human-readable decimal string (2 decimal places).
func (m *Money) String() string {
	return m.amount.FloatString(2)
}

// Equals checks value equality.
func (m *Money) Equals(other *Money) bool {
	if other == nil {
		return false
	}
	return m.amount.Cmp(other.amount) == 0
}

// RatString returns the rational representation "num/denom".
func (m *Money) RatString() string {
	return fmt.Sprintf("%d/%d", m.Numerator(), m.Denominator())
}
