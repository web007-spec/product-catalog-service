// Package domain contains the pure business logic for the Product aggregate.
// This package has NO external dependencies — no context, no database, no proto.
// It uses only standard library types (math/big, time, errors).
package domain

import (
	"math/big"
	"time"
)

// Field constants for change tracking.
const (
	FieldName        = "name"
	FieldDescription = "description"
	FieldCategory    = "category"
	FieldBasePrice   = "base_price"
	FieldDiscount    = "discount"
	FieldStatus      = "status"
	FieldArchivedAt  = "archived_at"
)

// ProductStatus represents the lifecycle state of a product.
type ProductStatus string

const (
	ProductStatusDraft    ProductStatus = "DRAFT"
	ProductStatusActive   ProductStatus = "ACTIVE"
	ProductStatusInactive ProductStatus = "INACTIVE"
	ProductStatusArchived ProductStatus = "ARCHIVED"
)

// Product is the aggregate root for the product domain.
type Product struct {
	id          string
	name        string
	description string
	category    string
	basePrice   *Money
	discount    *Discount
	status      ProductStatus
	createdAt   time.Time
	updatedAt   time.Time
	archivedAt  *time.Time
	changes     *ChangeTracker
	events      []DomainEvent
}

// NewProduct creates a new Product in DRAFT status.
func NewProduct(id, name, description, category string, basePrice *Money, now time.Time) (*Product, error) {
	if id == "" {
		return nil, ErrEmptyProductID
	}
	if name == "" {
		return nil, ErrEmptyProductName
	}
	if category == "" {
		return nil, ErrEmptyCategory
	}
	if basePrice == nil || basePrice.IsNegative() {
		return nil, ErrInvalidPrice
	}

	p := &Product{
		id:          id,
		name:        name,
		description: description,
		category:    category,
		basePrice:   basePrice,
		status:      ProductStatusDraft,
		createdAt:   now,
		updatedAt:   now,
		changes:     NewChangeTracker(),
		events:      make([]DomainEvent, 0),
	}

	p.events = append(p.events, &ProductCreatedEvent{
		ProductID: id,
		Name:      name,
		Category:  category,
		BasePrice: basePrice.String(),
		CreatedAt: now,
	})

	return p, nil
}

// RehydrateProduct reconstructs a Product from persisted data (no events emitted).
func RehydrateProduct(
	id, name, description, category string,
	basePrice *Money,
	discount *Discount,
	status ProductStatus,
	createdAt, updatedAt time.Time,
	archivedAt *time.Time,
) *Product {
	return &Product{
		id:          id,
		name:        name,
		description: description,
		category:    category,
		basePrice:   basePrice,
		discount:    discount,
		status:      status,
		createdAt:   createdAt,
		updatedAt:   updatedAt,
		archivedAt:  archivedAt,
		changes:     NewChangeTracker(),
		events:      make([]DomainEvent, 0),
	}
}

// --- Accessors ---

func (p *Product) ID() string              { return p.id }
func (p *Product) Name() string            { return p.name }
func (p *Product) Description() string     { return p.description }
func (p *Product) Category() string        { return p.category }
func (p *Product) BasePrice() *Money       { return p.basePrice }
func (p *Product) Discount() *Discount     { return p.discount }
func (p *Product) Status() ProductStatus   { return p.status }
func (p *Product) CreatedAt() time.Time    { return p.createdAt }
func (p *Product) UpdatedAt() time.Time    { return p.updatedAt }
func (p *Product) ArchivedAt() *time.Time  { return p.archivedAt }
func (p *Product) Changes() *ChangeTracker { return p.changes }
func (p *Product) DomainEvents() []DomainEvent { return p.events }
func (p *Product) ClearEvents()            { p.events = p.events[:0] }

// IsActive returns true if the product is in ACTIVE status.
func (p *Product) IsActive() bool {
	return p.status == ProductStatusActive
}

// --- Business Methods ---

// UpdateDetails changes the name, description, and category of the product.
func (p *Product) UpdateDetails(name, description, category string, now time.Time) error {
	if p.status == ProductStatusArchived {
		return ErrProductArchived
	}

	changed := false

	if name != "" && name != p.name {
		p.name = name
		p.changes.MarkDirty(FieldName)
		changed = true
	}

	if description != p.description {
		p.description = description
		p.changes.MarkDirty(FieldDescription)
		changed = true
	}

	if category != "" && category != p.category {
		p.category = category
		p.changes.MarkDirty(FieldCategory)
		changed = true
	}

	if changed {
		p.updatedAt = now
		p.events = append(p.events, &ProductUpdatedEvent{
			ProductID: p.id,
			Name:      p.name,
			Category:  p.category,
			UpdatedAt: now,
		})
	}

	return nil
}

// Activate moves the product to ACTIVE status.
func (p *Product) Activate(now time.Time) error {
	if p.status == ProductStatusArchived {
		return ErrProductArchived
	}
	if p.status == ProductStatusActive {
		return ErrAlreadyActive
	}

	p.status = ProductStatusActive
	p.updatedAt = now
	p.changes.MarkDirty(FieldStatus)

	p.events = append(p.events, &ProductActivatedEvent{
		ProductID:   p.id,
		ActivatedAt: now,
	})

	return nil
}

// Deactivate moves the product to INACTIVE status.
func (p *Product) Deactivate(now time.Time) error {
	if p.status == ProductStatusArchived {
		return ErrProductArchived
	}
	if p.status == ProductStatusInactive || p.status == ProductStatusDraft {
		return ErrAlreadyInactive
	}

	p.status = ProductStatusInactive
	p.updatedAt = now
	p.changes.MarkDirty(FieldStatus)

	p.events = append(p.events, &ProductDeactivatedEvent{
		ProductID:     p.id,
		DeactivatedAt: now,
	})

	return nil
}

// Archive performs a soft delete of the product.
func (p *Product) Archive(now time.Time) error {
	if p.status == ProductStatusArchived {
		return ErrProductArchived
	}

	p.status = ProductStatusArchived
	p.archivedAt = &now
	p.updatedAt = now
	p.changes.MarkDirty(FieldStatus)
	p.changes.MarkDirty(FieldArchivedAt)

	return nil
}

// ApplyDiscount sets a discount on the product.
func (p *Product) ApplyDiscount(discount *Discount, now time.Time) error {
	if p.status != ProductStatusActive {
		return ErrProductNotActive
	}

	if discount == nil {
		return ErrInvalidDiscount
	}

	if !discount.IsValidAt(now) {
		return ErrInvalidDiscountPeriod
	}

	p.discount = discount
	p.updatedAt = now
	p.changes.MarkDirty(FieldDiscount)

	p.events = append(p.events, &DiscountAppliedEvent{
		ProductID:  p.id,
		Percentage: discount.Percentage().FloatString(2),
		StartDate:  discount.StartDate(),
		EndDate:    discount.EndDate(),
		AppliedAt:  now,
	})

	return nil
}

// RemoveDiscount clears the discount from the product.
func (p *Product) RemoveDiscount(now time.Time) error {
	if p.status != ProductStatusActive {
		return ErrProductNotActive
	}

	if p.discount == nil {
		return ErrNoDiscount
	}

	p.discount = nil
	p.updatedAt = now
	p.changes.MarkDirty(FieldDiscount)

	p.events = append(p.events, &DiscountRemovedEvent{
		ProductID: p.id,
		RemovedAt: now,
	})

	return nil
}

// EffectivePrice calculates the current price after applying any active discount.
func (p *Product) EffectivePrice(now time.Time) *Money {
	if p.discount != nil && p.discount.IsActiveAt(now) {
		discountAmount := new(big.Rat).Mul(
			p.basePrice.Amount(),
			new(big.Rat).Quo(p.discount.Percentage(), big.NewRat(100, 1)),
		)
		finalAmount := new(big.Rat).Sub(p.basePrice.Amount(), discountAmount)
		return NewMoneyFromRat(finalAmount)
	}
	return p.basePrice
}
