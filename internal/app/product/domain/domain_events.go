package domain

import "time"

// DomainEvent is a marker interface for all domain events.
// Events capture intents about what happened in the domain.
type DomainEvent interface {
	EventType() string
	AggregateID() string
	OccurredAt() time.Time
}

// ProductCreatedEvent is emitted when a new product is created.
type ProductCreatedEvent struct {
	ProductID string
	Name      string
	Category  string
	BasePrice string
	CreatedAt time.Time
}

func (e *ProductCreatedEvent) EventType() string    { return "product.created" }
func (e *ProductCreatedEvent) AggregateID() string  { return e.ProductID }
func (e *ProductCreatedEvent) OccurredAt() time.Time { return e.CreatedAt }

// ProductUpdatedEvent is emitted when product details are changed.
type ProductUpdatedEvent struct {
	ProductID string
	Name      string
	Category  string
	UpdatedAt time.Time
}

func (e *ProductUpdatedEvent) EventType() string    { return "product.updated" }
func (e *ProductUpdatedEvent) AggregateID() string  { return e.ProductID }
func (e *ProductUpdatedEvent) OccurredAt() time.Time { return e.UpdatedAt }

// ProductActivatedEvent is emitted when a product is activated.
type ProductActivatedEvent struct {
	ProductID   string
	ActivatedAt time.Time
}

func (e *ProductActivatedEvent) EventType() string    { return "product.activated" }
func (e *ProductActivatedEvent) AggregateID() string  { return e.ProductID }
func (e *ProductActivatedEvent) OccurredAt() time.Time { return e.ActivatedAt }

// ProductDeactivatedEvent is emitted when a product is deactivated.
type ProductDeactivatedEvent struct {
	ProductID     string
	DeactivatedAt time.Time
}

func (e *ProductDeactivatedEvent) EventType() string    { return "product.deactivated" }
func (e *ProductDeactivatedEvent) AggregateID() string  { return e.ProductID }
func (e *ProductDeactivatedEvent) OccurredAt() time.Time { return e.DeactivatedAt }

// DiscountAppliedEvent is emitted when a discount is applied to a product.
type DiscountAppliedEvent struct {
	ProductID  string
	Percentage string
	StartDate  time.Time
	EndDate    time.Time
	AppliedAt  time.Time
}

func (e *DiscountAppliedEvent) EventType() string    { return "discount.applied" }
func (e *DiscountAppliedEvent) AggregateID() string  { return e.ProductID }
func (e *DiscountAppliedEvent) OccurredAt() time.Time { return e.AppliedAt }

// DiscountRemovedEvent is emitted when a discount is removed from a product.
type DiscountRemovedEvent struct {
	ProductID string
	RemovedAt time.Time
}

func (e *DiscountRemovedEvent) EventType() string    { return "discount.removed" }
func (e *DiscountRemovedEvent) AggregateID() string  { return e.ProductID }
func (e *DiscountRemovedEvent) OccurredAt() time.Time { return e.RemovedAt }
