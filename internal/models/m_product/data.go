// Package m_product provides the database model for the products table.
package m_product

import (
	"time"

	"cloud.google.com/go/spanner"
)

// Data represents a row in the products table.
type Data struct {
	ProductID            string
	Name                 string
	Description          string
	Category             string
	BasePriceNumerator   int64
	BasePriceDenominator int64
	DiscountPercent      *spanner.NullNumeric
	DiscountStartDate    *time.Time
	DiscountEndDate      *time.Time
	Status               string
	CreatedAt            time.Time
	UpdatedAt            time.Time
	ArchivedAt           *time.Time
}

// Facade provides typed mutation builders for the products table.
type Facade struct {
	table string
}

// NewFacade creates a new products table facade.
func NewFacade() *Facade {
	return &Facade{table: TableName}
}

// InsertMut creates an insert mutation for the products table.
func (f *Facade) InsertMut(d *Data) *spanner.Mutation {
	cols := []string{
		ProductID, Name, Description, Category,
		BasePriceNumerator, BasePriceDenominator,
		DiscountPercent, DiscountStartDate, DiscountEndDate,
		Status, CreatedAt, UpdatedAt, ArchivedAt,
	}

	vals := []interface{}{
		d.ProductID, d.Name, d.Description, d.Category,
		d.BasePriceNumerator, d.BasePriceDenominator,
		d.DiscountPercent, d.DiscountStartDate, d.DiscountEndDate,
		d.Status, d.CreatedAt, d.UpdatedAt, d.ArchivedAt,
	}

	return spanner.Insert(f.table, cols, vals)
}

// UpdateMut creates an update mutation for the products table with only the specified fields.
func (f *Facade) UpdateMut(productID string, updates map[string]interface{}) *spanner.Mutation {
	cols := []string{ProductID}
	vals := []interface{}{productID}

	for col, val := range updates {
		cols = append(cols, col)
		vals = append(vals, val)
	}

	return spanner.Update(f.table, cols, vals)
}

