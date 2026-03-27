package domain

import (
	"math/big"
	"time"
)

// Discount is a value object representing a percentage-based discount
// with a validity period [startDate, endDate].
type Discount struct {
	percentage *big.Rat
	startDate  time.Time
	endDate    time.Time
}

// NewDiscount creates a Discount value object.
// percentage is in whole numbers, e.g. 20 means 20%.
func NewDiscount(percentage *big.Rat, startDate, endDate time.Time) (*Discount, error) {
	if percentage == nil || percentage.Sign() <= 0 {
		return nil, ErrInvalidDiscount
	}

	hundred := big.NewRat(100, 1)
	if percentage.Cmp(hundred) > 0 {
		return nil, ErrInvalidDiscount
	}

	if !endDate.After(startDate) {
		return nil, ErrInvalidDiscountPeriod
	}

	return &Discount{
		percentage: new(big.Rat).Set(percentage),
		startDate:  startDate,
		endDate:    endDate,
	}, nil
}

// Percentage returns the discount percentage (e.g. 20 for 20%).
func (d *Discount) Percentage() *big.Rat {
	return new(big.Rat).Set(d.percentage)
}

// StartDate returns the discount start date.
func (d *Discount) StartDate() time.Time {
	return d.startDate
}

// EndDate returns the discount end date.
func (d *Discount) EndDate() time.Time {
	return d.endDate
}

// IsValidAt checks if the discount period is valid relative to the given time.
// A discount is valid if it hasn't already ended.
func (d *Discount) IsValidAt(now time.Time) bool {
	return now.Before(d.endDate)
}

// IsActiveAt checks if the given time is within the discount's active period.
func (d *Discount) IsActiveAt(now time.Time) bool {
	return !now.Before(d.startDate) && now.Before(d.endDate)
}
