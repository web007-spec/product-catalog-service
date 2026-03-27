// Package repo provides Spanner-backed implementations of the domain repository interfaces.
package repo

import (
	"context"
	"encoding/json"
	"fmt"
	"math/big"
	"time"

	"cloud.google.com/go/spanner"
	"github.com/google/uuid"

	"github.com/web007-spec/product-catalog-service/internal/app/product/domain"
	"github.com/web007-spec/product-catalog-service/internal/models/m_outbox"
	"github.com/web007-spec/product-catalog-service/internal/models/m_product"
)

// ProductRepo implements contracts.ProductRepository using Cloud Spanner.
type ProductRepo struct {
	client *spanner.Client
	model  *m_product.Facade
}

// NewProductRepo creates a new Spanner-backed product repository.
func NewProductRepo(client *spanner.Client) *ProductRepo {
	return &ProductRepo{
		client: client,
		model:  m_product.NewFacade(),
	}
}

// FindByID loads a Product aggregate from Spanner by its ID.
func (r *ProductRepo) FindByID(ctx context.Context, id string) (*domain.Product, error) {
	row, err := r.client.Single().ReadRow(ctx, m_product.TableName, spanner.Key{id}, []string{
		m_product.ProductID,
		m_product.Name,
		m_product.Description,
		m_product.Category,
		m_product.BasePriceNumerator,
		m_product.BasePriceDenominator,
		m_product.DiscountPercent,
		m_product.DiscountStartDate,
		m_product.DiscountEndDate,
		m_product.Status,
		m_product.CreatedAt,
		m_product.UpdatedAt,
		m_product.ArchivedAt,
	})
	if err != nil {
		if spanner.ErrCode(err) == 5 { // NOT_FOUND
			return nil, domain.ErrProductNotFound
		}
		return nil, fmt.Errorf("reading product %s: %w", id, err)
	}

	return r.rowToProduct(row)
}

// rowToProduct maps a Spanner row to a Product aggregate.
func (r *ProductRepo) rowToProduct(row *spanner.Row) (*domain.Product, error) {
	var (
		productID            string
		name                 string
		description          spanner.NullString
		category             string
		basePriceNumerator   int64
		basePriceDenominator int64
		discountPercent      spanner.NullNumeric
		discountStartDate    spanner.NullTime
		discountEndDate      spanner.NullTime
		status               string
		createdAt            time.Time
		updatedAt            time.Time
		archivedAt           spanner.NullTime
	)

	if err := row.Columns(
		&productID,
		&name,
		&description,
		&category,
		&basePriceNumerator,
		&basePriceDenominator,
		&discountPercent,
		&discountStartDate,
		&discountEndDate,
		&status,
		&createdAt,
		&updatedAt,
		&archivedAt,
	); err != nil {
		return nil, fmt.Errorf("scanning product row: %w", err)
	}

	basePrice := domain.NewMoney(basePriceNumerator, basePriceDenominator)

	var discount *domain.Discount
	if discountPercent.Valid && discountStartDate.Valid && discountEndDate.Valid {
		pct := &discountPercent.Numeric
		ratPct := new(big.Rat)
		ratPct.SetString(pct.String())

		var err error
		discount, err = domain.NewDiscount(ratPct, discountStartDate.Time, discountEndDate.Time)
		if err != nil {
			return nil, fmt.Errorf("reconstructing discount: %w", err)
		}
	}

	var archivedTime *time.Time
	if archivedAt.Valid {
		t := archivedAt.Time
		archivedTime = &t
	}

	desc := ""
	if description.Valid {
		desc = description.StringVal
	}

	return domain.RehydrateProduct(
		productID, name, desc, category,
		basePrice, discount,
		domain.ProductStatus(status),
		createdAt, updatedAt, archivedTime,
	), nil
}

// InsertMut returns a Spanner mutation for inserting a new product.
func (r *ProductRepo) InsertMut(p *domain.Product) *spanner.Mutation {
	data := &m_product.Data{
		ProductID:            p.ID(),
		Name:                 p.Name(),
		Description:          p.Description(),
		Category:             p.Category(),
		BasePriceNumerator:   p.BasePrice().Numerator(),
		BasePriceDenominator: p.BasePrice().Denominator(),
		Status:               string(p.Status()),
		CreatedAt:            p.CreatedAt(),
		UpdatedAt:            p.UpdatedAt(),
	}

	if p.Discount() != nil {
		dp := p.Discount().Percentage().FloatString(10)
		n := spanner.NullNumeric{}
		n.Numeric.SetString(dp)
		n.Valid = true
		data.DiscountPercent = &n

		start := p.Discount().StartDate()
		data.DiscountStartDate = &start
		end := p.Discount().EndDate()
		data.DiscountEndDate = &end
	}

	if p.ArchivedAt() != nil {
		data.ArchivedAt = p.ArchivedAt()
	}

	return r.model.InsertMut(data)
}

// UpdateMut returns a Spanner mutation for updating only the changed fields.
// Reads the product's ChangeTracker to build a targeted update.
func (r *ProductRepo) UpdateMut(p *domain.Product) *spanner.Mutation {
	if !p.Changes().HasChanges() {
		return nil
	}

	updates := make(map[string]interface{})

	if p.Changes().Dirty(domain.FieldName) {
		updates[m_product.Name] = p.Name()
	}

	if p.Changes().Dirty(domain.FieldDescription) {
		updates[m_product.Description] = p.Description()
	}

	if p.Changes().Dirty(domain.FieldCategory) {
		updates[m_product.Category] = p.Category()
	}

	if p.Changes().Dirty(domain.FieldBasePrice) {
		updates[m_product.BasePriceNumerator] = p.BasePrice().Numerator()
		updates[m_product.BasePriceDenominator] = p.BasePrice().Denominator()
	}

	if p.Changes().Dirty(domain.FieldDiscount) {
		if d := p.Discount(); d != nil {
			n := spanner.NullNumeric{}
			n.Numeric.SetString(d.Percentage().FloatString(10))
			n.Valid = true
			updates[m_product.DiscountPercent] = n
			updates[m_product.DiscountStartDate] = d.StartDate()
			updates[m_product.DiscountEndDate] = d.EndDate()
		} else {
			// Discount removed — set to null.
			updates[m_product.DiscountPercent] = (*spanner.NullNumeric)(nil)
			updates[m_product.DiscountStartDate] = (*time.Time)(nil)
			updates[m_product.DiscountEndDate] = (*time.Time)(nil)
		}
	}

	if p.Changes().Dirty(domain.FieldStatus) {
		updates[m_product.Status] = string(p.Status())
	}

	if p.Changes().Dirty(domain.FieldArchivedAt) {
		updates[m_product.ArchivedAt] = p.ArchivedAt()
	}

	if len(updates) == 0 {
		return nil
	}

	updates[m_product.UpdatedAt] = p.UpdatedAt()

	return r.model.UpdateMut(p.ID(), updates)
}

// --- Outbox Repository ---

// OutboxRepo implements contracts.OutboxRepository using Cloud Spanner.
type OutboxRepo struct {
	model *m_outbox.Facade
}

// NewOutboxRepo creates a new Spanner-backed outbox repository.
func NewOutboxRepo() *OutboxRepo {
	return &OutboxRepo{
		model: m_outbox.NewFacade(),
	}
}

// InsertEventMut returns a Spanner mutation for storing a domain event in the outbox.
func (r *OutboxRepo) InsertEventMut(event domain.DomainEvent) *spanner.Mutation {
	payload, err := json.Marshal(event)
	if err != nil {
		// Event serialization should never fail for well-formed events.
		// In production, this would be logged and monitored.
		payload = []byte(fmt.Sprintf(`{"error": "failed to serialize event: %v"}`, err))
	}

	data := &m_outbox.Data{
		EventID:     uuid.New().String(),
		EventType:   event.EventType(),
		AggregateID: event.AggregateID(),
		Payload:     string(payload),
		Status:      m_outbox.StatusPending,
		CreatedAt:   event.OccurredAt(),
	}

	return r.model.InsertMut(data)
}
