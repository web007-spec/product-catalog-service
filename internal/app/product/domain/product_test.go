package domain_test

import (
	"math/big"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/web007-spec/product-catalog-service/internal/app/product/domain"
)

var (
	testNow      = time.Date(2026, 2, 16, 12, 0, 0, 0, time.UTC)
	testFuture   = testNow.Add(24 * time.Hour)
	testFarFuture = testNow.Add(30 * 24 * time.Hour)
)

// --- Product Creation Tests ---

func TestNewProduct_Success(t *testing.T) {
	basePrice := domain.NewMoney(1999, 100)
	p, err := domain.NewProduct("prod-1", "Widget", "A nice widget", "electronics", basePrice, testNow)

	require.NoError(t, err)
	assert.Equal(t, "prod-1", p.ID())
	assert.Equal(t, "Widget", p.Name())
	assert.Equal(t, "A nice widget", p.Description())
	assert.Equal(t, "electronics", p.Category())
	assert.True(t, basePrice.Equals(p.BasePrice()))
	assert.Equal(t, domain.ProductStatusDraft, p.Status())
	assert.Equal(t, testNow, p.CreatedAt())
	assert.Nil(t, p.Discount())
	assert.Nil(t, p.ArchivedAt())

	// Should emit ProductCreatedEvent
	events := p.DomainEvents()
	require.Len(t, events, 1)
	assert.Equal(t, "product.created", events[0].EventType())
	assert.Equal(t, "prod-1", events[0].AggregateID())
}

func TestNewProduct_EmptyID(t *testing.T) {
	basePrice := domain.NewMoney(1999, 100)
	_, err := domain.NewProduct("", "Widget", "desc", "electronics", basePrice, testNow)
	assert.ErrorIs(t, err, domain.ErrEmptyProductID)
}

func TestNewProduct_EmptyName(t *testing.T) {
	basePrice := domain.NewMoney(1999, 100)
	_, err := domain.NewProduct("id", "", "desc", "electronics", basePrice, testNow)
	assert.ErrorIs(t, err, domain.ErrEmptyProductName)
}

func TestNewProduct_EmptyCategory(t *testing.T) {
	basePrice := domain.NewMoney(1999, 100)
	_, err := domain.NewProduct("id", "Widget", "desc", "", basePrice, testNow)
	assert.ErrorIs(t, err, domain.ErrEmptyCategory)
}

func TestNewProduct_NegativePrice(t *testing.T) {
	basePrice := domain.NewMoney(-100, 1)
	_, err := domain.NewProduct("id", "Widget", "desc", "electronics", basePrice, testNow)
	assert.ErrorIs(t, err, domain.ErrInvalidPrice)
}

func TestNewProduct_NilPrice(t *testing.T) {
	_, err := domain.NewProduct("id", "Widget", "desc", "electronics", nil, testNow)
	assert.ErrorIs(t, err, domain.ErrInvalidPrice)
}

// --- Update Details Tests ---

func TestUpdateDetails_Success(t *testing.T) {
	p := createDraftProduct(t)

	err := p.UpdateDetails("New Widget", "Updated desc", "gadgets", testFuture)
	require.NoError(t, err)

	assert.Equal(t, "New Widget", p.Name())
	assert.Equal(t, "Updated desc", p.Description())
	assert.Equal(t, "gadgets", p.Category())
	assert.True(t, p.Changes().Dirty(domain.FieldName))
	assert.True(t, p.Changes().Dirty(domain.FieldDescription))
	assert.True(t, p.Changes().Dirty(domain.FieldCategory))

	events := p.DomainEvents()
	require.Len(t, events, 2) // Created + Updated
	assert.Equal(t, "product.updated", events[1].EventType())
}

func TestUpdateDetails_NoChange(t *testing.T) {
	p := createDraftProduct(t)

	err := p.UpdateDetails("Widget", "A nice widget", "electronics", testFuture)
	require.NoError(t, err)

	// No event emitted if nothing changed
	events := p.DomainEvents()
	assert.Len(t, events, 1) // Only Created
}

func TestUpdateDetails_ArchivedProduct(t *testing.T) {
	p := createDraftProduct(t)
	require.NoError(t, p.Archive(testNow))

	err := p.UpdateDetails("New Name", "New desc", "new-cat", testFuture)
	assert.ErrorIs(t, err, domain.ErrProductArchived)
}

// --- Activation/Deactivation Tests ---

func TestActivate_Success(t *testing.T) {
	p := createDraftProduct(t)

	err := p.Activate(testFuture)
	require.NoError(t, err)

	assert.Equal(t, domain.ProductStatusActive, p.Status())
	assert.True(t, p.IsActive())
	assert.True(t, p.Changes().Dirty(domain.FieldStatus))

	events := p.DomainEvents()
	require.Len(t, events, 2)
	assert.Equal(t, "product.activated", events[1].EventType())
}

func TestActivate_AlreadyActive(t *testing.T) {
	p := createActiveProduct(t)

	err := p.Activate(testFuture)
	assert.ErrorIs(t, err, domain.ErrAlreadyActive)
}

func TestActivate_ArchivedProduct(t *testing.T) {
	p := createDraftProduct(t)
	require.NoError(t, p.Archive(testNow))

	err := p.Activate(testFuture)
	assert.ErrorIs(t, err, domain.ErrProductArchived)
}

func TestDeactivate_Success(t *testing.T) {
	p := createActiveProduct(t)

	err := p.Deactivate(testFuture)
	require.NoError(t, err)

	assert.Equal(t, domain.ProductStatusInactive, p.Status())
	assert.False(t, p.IsActive())

	events := p.DomainEvents()
	assert.Equal(t, "product.deactivated", events[len(events)-1].EventType())
}

func TestDeactivate_DraftProduct(t *testing.T) {
	p := createDraftProduct(t)

	err := p.Deactivate(testFuture)
	assert.ErrorIs(t, err, domain.ErrAlreadyInactive)
}

// --- Archive Tests ---

func TestArchive_Success(t *testing.T) {
	p := createActiveProduct(t)

	err := p.Archive(testFuture)
	require.NoError(t, err)

	assert.Equal(t, domain.ProductStatusArchived, p.Status())
	assert.NotNil(t, p.ArchivedAt())
	assert.True(t, p.Changes().Dirty(domain.FieldStatus))
	assert.True(t, p.Changes().Dirty(domain.FieldArchivedAt))
}

func TestArchive_AlreadyArchived(t *testing.T) {
	p := createDraftProduct(t)
	require.NoError(t, p.Archive(testNow))

	err := p.Archive(testFuture)
	assert.ErrorIs(t, err, domain.ErrProductArchived)
}

// --- Discount Tests ---

func TestApplyDiscount_Success(t *testing.T) {
	p := createActiveProduct(t)

	discount, err := domain.NewDiscount(big.NewRat(20, 1), testNow, testFarFuture)
	require.NoError(t, err)

	err = p.ApplyDiscount(discount, testNow)
	require.NoError(t, err)

	assert.NotNil(t, p.Discount())
	assert.True(t, p.Changes().Dirty(domain.FieldDiscount))

	events := p.DomainEvents()
	assert.Equal(t, "discount.applied", events[len(events)-1].EventType())
}

func TestApplyDiscount_InactiveProduct(t *testing.T) {
	p := createDraftProduct(t)

	discount, err := domain.NewDiscount(big.NewRat(20, 1), testNow, testFarFuture)
	require.NoError(t, err)

	err = p.ApplyDiscount(discount, testNow)
	assert.ErrorIs(t, err, domain.ErrProductNotActive)
}

func TestApplyDiscount_ExpiredDiscount(t *testing.T) {
	p := createActiveProduct(t)

	pastStart := testNow.Add(-48 * time.Hour)
	pastEnd := testNow.Add(-24 * time.Hour)
	discount, err := domain.NewDiscount(big.NewRat(20, 1), pastStart, pastEnd)
	require.NoError(t, err)

	err = p.ApplyDiscount(discount, testNow)
	assert.ErrorIs(t, err, domain.ErrInvalidDiscountPeriod)
}

func TestApplyDiscount_NilDiscount(t *testing.T) {
	p := createActiveProduct(t)

	err := p.ApplyDiscount(nil, testNow)
	assert.ErrorIs(t, err, domain.ErrInvalidDiscount)
}

func TestRemoveDiscount_Success(t *testing.T) {
	p := createActiveProduct(t)

	discount, err := domain.NewDiscount(big.NewRat(20, 1), testNow, testFarFuture)
	require.NoError(t, err)
	require.NoError(t, p.ApplyDiscount(discount, testNow))

	err = p.RemoveDiscount(testFuture)
	require.NoError(t, err)
	assert.Nil(t, p.Discount())

	events := p.DomainEvents()
	assert.Equal(t, "discount.removed", events[len(events)-1].EventType())
}

func TestRemoveDiscount_NoDiscount(t *testing.T) {
	p := createActiveProduct(t)

	err := p.RemoveDiscount(testNow)
	assert.ErrorIs(t, err, domain.ErrNoDiscount)
}

func TestRemoveDiscount_InactiveProduct(t *testing.T) {
	p := createDraftProduct(t)

	err := p.RemoveDiscount(testNow)
	assert.ErrorIs(t, err, domain.ErrProductNotActive)
}

// --- Effective Price Tests ---

func TestEffectivePrice_NoDiscount(t *testing.T) {
	p := createActiveProduct(t)

	price := p.EffectivePrice(testNow)
	assert.Equal(t, "19.99", price.String())
}

func TestEffectivePrice_WithActiveDiscount(t *testing.T) {
	p := createActiveProduct(t)

	// 20% discount during active period
	discount, _ := domain.NewDiscount(big.NewRat(20, 1), testNow, testFarFuture)
	require.NoError(t, p.ApplyDiscount(discount, testNow))

	price := p.EffectivePrice(testNow)

	// $19.99 - 20% = $15.992
	expected := domain.NewMoney(15992, 1000)
	assert.True(t, expected.Equals(price), "expected %s, got %s", expected.String(), price.String())
}

func TestEffectivePrice_DiscountNotYetActive(t *testing.T) {
	p := createActiveProduct(t)

	// Discount starts in the future
	futureStart := testNow.Add(24 * time.Hour)
	discount, _ := domain.NewDiscount(big.NewRat(20, 1), futureStart, testFarFuture)

	// Apply at a time when the discount is valid (hasn't ended)
	require.NoError(t, p.ApplyDiscount(discount, testNow))

	// But effective price at testNow should be base price (discount not active yet)
	price := p.EffectivePrice(testNow)
	assert.Equal(t, "19.99", price.String())
}

func TestEffectivePrice_50PercentDiscount(t *testing.T) {
	p := createActiveProduct(t)

	discount, _ := domain.NewDiscount(big.NewRat(50, 1), testNow, testFarFuture)
	require.NoError(t, p.ApplyDiscount(discount, testNow))

	price := p.EffectivePrice(testNow)

	// $19.99 * 50% = $9.995
	expected := domain.NewMoney(9995, 1000)
	assert.True(t, expected.Equals(price), "expected %s, got %s", expected.String(), price.String())
}

// --- ClearEvents Test ---

func TestClearEvents(t *testing.T) {
	p := createDraftProduct(t)
	require.Len(t, p.DomainEvents(), 1)

	p.ClearEvents()
	assert.Len(t, p.DomainEvents(), 0)
}

// --- Helpers ---

func createDraftProduct(t *testing.T) *domain.Product {
	t.Helper()
	basePrice := domain.NewMoney(1999, 100)
	p, err := domain.NewProduct("prod-1", "Widget", "A nice widget", "electronics", basePrice, testNow)
	require.NoError(t, err)
	return p
}

func createActiveProduct(t *testing.T) *domain.Product {
	t.Helper()
	p := createDraftProduct(t)
	require.NoError(t, p.Activate(testNow))
	return p
}
