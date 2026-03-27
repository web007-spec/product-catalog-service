// Package e2e provides end-to-end tests for the Product Catalog Service.
//
// These tests use the real Spanner emulator and test the full flow from
// use case to database and back through queries.
//
// Prerequisites:
//   - Spanner emulator running on localhost:9010
//   - SPANNER_EMULATOR_HOST=localhost:9010
//
// Run with: make test-e2e
package e2e

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"cloud.google.com/go/spanner"
	database "cloud.google.com/go/spanner/admin/database/apiv1"
	databasepb "cloud.google.com/go/spanner/admin/database/apiv1/databasepb"
	instance "cloud.google.com/go/spanner/admin/instance/apiv1"
	instancepb "cloud.google.com/go/spanner/admin/instance/apiv1/instancepb"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/api/option"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	"github.com/web007-spec/product-catalog-service/internal/app/product/contracts"
	"github.com/web007-spec/product-catalog-service/internal/app/product/domain"
	"github.com/web007-spec/product-catalog-service/internal/app/product/queries/get_product"
	"github.com/web007-spec/product-catalog-service/internal/app/product/queries/list_products"
	"github.com/web007-spec/product-catalog-service/internal/app/product/repo"
	"github.com/web007-spec/product-catalog-service/internal/app/product/usecases/activate_product"
	"github.com/web007-spec/product-catalog-service/internal/app/product/usecases/apply_discount"
	"github.com/web007-spec/product-catalog-service/internal/app/product/usecases/create_product"
	"github.com/web007-spec/product-catalog-service/internal/app/product/usecases/remove_discount"
	"github.com/web007-spec/product-catalog-service/internal/app/product/usecases/update_product"
	"github.com/web007-spec/product-catalog-service/internal/models/m_outbox"
	"github.com/web007-spec/product-catalog-service/internal/pkg/clock"
	"github.com/web007-spec/product-catalog-service/internal/pkg/committer"
)

const (
	testProject  = "test-project"
	testInstance  = "test-instance"
	testDatabase = "test-db"
)

var (
	testDB     string
	testTime   = time.Date(2026, 2, 16, 12, 0, 0, 0, time.UTC)
	testClock  = clock.NewMockClock(testTime)
)

// testEnv holds the shared test dependencies.
type testEnv struct {
	client         *spanner.Client
	committer      *committer.Committer
	productRepo    *repo.ProductRepo
	outboxRepo     *repo.OutboxRepo
	readModel      *repo.ProductReadModel
	createProduct  *create_product.Interactor
	updateProduct  *update_product.Interactor
	activateProduct *activate_product.ActivateInteractor
	deactivateProduct *activate_product.DeactivateInteractor
	applyDiscount  *apply_discount.Interactor
	removeDiscount *remove_discount.Interactor
	getProduct     *get_product.Query
	listProducts   *list_products.Query
}

func TestMain(m *testing.M) {
	if os.Getenv("SPANNER_EMULATOR_HOST") == "" {
		fmt.Println("SKIP: SPANNER_EMULATOR_HOST not set. Run with Spanner emulator.")
		os.Exit(0)
	}

	testDB = fmt.Sprintf("projects/%s/instances/%s/databases/%s", testProject, testInstance, testDatabase)

	ctx := context.Background()

	// Setup: Create instance and database on emulator.
	if err := setupEmulatorDB(ctx); err != nil {
		fmt.Printf("Failed to setup emulator DB: %v\n", err)
		os.Exit(1)
	}

	os.Exit(m.Run())
}

func setupEmulatorDB(ctx context.Context) error {
	// Create instance.
	instanceAdmin, err := instance.NewInstanceAdminClient(ctx,
		option.WithEndpoint(os.Getenv("SPANNER_EMULATOR_HOST")),
		option.WithoutAuthentication(),
		option.WithGRPCDialOption(grpcInsecure()),
	)
	if err != nil {
		return fmt.Errorf("creating instance admin client: %w", err)
	}
	defer instanceAdmin.Close()

	createInstanceOp, err := instanceAdmin.CreateInstance(ctx, &instancepb.CreateInstanceRequest{
		Parent:     fmt.Sprintf("projects/%s", testProject),
		InstanceId: testInstance,
		Instance: &instancepb.Instance{
			Config:      fmt.Sprintf("projects/%s/instanceConfigs/emulator-config", testProject),
			DisplayName: testInstance,
			NodeCount:   1,
		},
	})
	if err != nil {
		// Instance may already exist.
		fmt.Printf("Instance creation (may already exist): %v\n", err)
	} else {
		if _, err := createInstanceOp.Wait(ctx); err != nil {
			return fmt.Errorf("waiting for instance creation: %w", err)
		}
	}

	// Create database with schema.
	dbAdmin, err := database.NewDatabaseAdminClient(ctx,
		option.WithEndpoint(os.Getenv("SPANNER_EMULATOR_HOST")),
		option.WithoutAuthentication(),
		option.WithGRPCDialOption(grpcInsecure()),
	)
	if err != nil {
		return fmt.Errorf("creating database admin client: %w", err)
	}
	defer dbAdmin.Close()

	createDBOp, err := dbAdmin.CreateDatabase(ctx, &databasepb.CreateDatabaseRequest{
		Parent:          fmt.Sprintf("projects/%s/instances/%s", testProject, testInstance),
		CreateStatement: fmt.Sprintf("CREATE DATABASE `%s`", testDatabase),
		ExtraStatements: spannerDDL(),
	})
	if err != nil {
		fmt.Printf("Database creation (may already exist): %v\n", err)
	} else {
		if _, err := createDBOp.Wait(ctx); err != nil {
			return fmt.Errorf("waiting for database creation: %w", err)
		}
	}

	return nil
}

func spannerDDL() []string {
	return []string{
		`CREATE TABLE products (
			product_id STRING(36) NOT NULL,
			name STRING(255) NOT NULL,
			description STRING(MAX),
			category STRING(100) NOT NULL,
			base_price_numerator INT64 NOT NULL,
			base_price_denominator INT64 NOT NULL,
			discount_percent NUMERIC,
			discount_start_date TIMESTAMP,
			discount_end_date TIMESTAMP,
			status STRING(20) NOT NULL,
			created_at TIMESTAMP NOT NULL,
			updated_at TIMESTAMP NOT NULL,
			archived_at TIMESTAMP,
		) PRIMARY KEY (product_id)`,
		`CREATE TABLE outbox_events (
			event_id STRING(36) NOT NULL,
			event_type STRING(100) NOT NULL,
			aggregate_id STRING(36) NOT NULL,
			payload JSON NOT NULL,
			status STRING(20) NOT NULL,
			created_at TIMESTAMP NOT NULL,
			processed_at TIMESTAMP,
		) PRIMARY KEY (event_id)`,
		`CREATE INDEX idx_outbox_status ON outbox_events(status, created_at)`,
		`CREATE INDEX idx_products_category ON products(category, status)`,
	}
}

func newTestEnv(t *testing.T) *testEnv {
	t.Helper()
	ctx := context.Background()

	client, err := spanner.NewClient(ctx, testDB,
		option.WithEndpoint(os.Getenv("SPANNER_EMULATOR_HOST")),
		option.WithoutAuthentication(),
		option.WithGRPCDialOption(grpcInsecure()),
	)
	require.NoError(t, err)

	t.Cleanup(func() {
		cleanupDB(t, client)
		client.Close()
	})

	c := committer.NewCommitter(client)
	productRepo := repo.NewProductRepo(client)
	outboxRepo := repo.NewOutboxRepo()
	readModel := repo.NewProductReadModel(client)

	return &testEnv{
		client:            client,
		committer:         c,
		productRepo:       productRepo,
		outboxRepo:        outboxRepo,
		readModel:         readModel,
		createProduct:     create_product.NewInteractor(productRepo, outboxRepo, c, testClock),
		updateProduct:     update_product.NewInteractor(productRepo, outboxRepo, c, testClock),
		activateProduct:   activate_product.NewActivateInteractor(productRepo, outboxRepo, c, testClock),
		deactivateProduct: activate_product.NewDeactivateInteractor(productRepo, outboxRepo, c, testClock),
		applyDiscount:     apply_discount.NewInteractor(productRepo, outboxRepo, c, testClock),
		removeDiscount:    remove_discount.NewInteractor(productRepo, outboxRepo, c, testClock),
		getProduct:        get_product.NewQuery(readModel),
		listProducts:      list_products.NewQuery(readModel),
	}
}

func cleanupDB(t *testing.T, client *spanner.Client) {
	t.Helper()
	ctx := context.Background()

	// Delete all data from both tables.
	_, err := client.ReadWriteTransaction(ctx, func(ctx context.Context, txn *spanner.ReadWriteTransaction) error {
		txn.BufferWrite([]*spanner.Mutation{
			spanner.Delete("outbox_events", spanner.AllKeys()),
			spanner.Delete("products", spanner.AllKeys()),
		})
		return nil
	})
	if err != nil {
		t.Logf("Warning: cleanup failed: %v", err)
	}
}

// grpcInsecure returns gRPC dial options for connecting to the emulator without TLS.
func grpcInsecure() grpc.DialOption {
	return grpc.WithTransportCredentials(insecure.NewCredentials())
}

// --- Helper functions ---

func getOutboxEvents(t *testing.T, client *spanner.Client, aggregateID string) []outboxEvent {
	t.Helper()
	ctx := context.Background()

	stmt := spanner.Statement{
		SQL:    "SELECT event_id, event_type, aggregate_id, status FROM outbox_events WHERE aggregate_id = @id ORDER BY created_at",
		Params: map[string]interface{}{"id": aggregateID},
	}

	iter := client.Single().Query(ctx, stmt)
	defer iter.Stop()

	var events []outboxEvent
	for {
		row, err := iter.Next()
		if err != nil {
			break
		}
		var e outboxEvent
		require.NoError(t, row.Columns(&e.EventID, &e.EventType, &e.AggregateID, &e.Status))
		events = append(events, e)
	}
	return events
}

type outboxEvent struct {
	EventID     string
	EventType   string
	AggregateID string
	Status      string
}

// --- E2E Test Cases ---

func TestProductCreationFlow(t *testing.T) {
	env := newTestEnv(t)
	ctx := context.Background()

	// Create product
	req := create_product.Request{
		Name:                 "Test Widget",
		Description:          "A test widget for E2E testing",
		Category:             "electronics",
		BasePriceNumerator:   1999,
		BasePriceDenominator: 100,
	}

	productID, err := env.createProduct.Execute(ctx, req)
	require.NoError(t, err)
	require.NotEmpty(t, productID)

	// Verify: Query returns correct data
	product, err := env.getProduct.Execute(ctx, productID, testTime)
	require.NoError(t, err)
	assert.Equal(t, "Test Widget", product.Name)
	assert.Equal(t, "A test widget for E2E testing", product.Description)
	assert.Equal(t, "electronics", product.Category)
	assert.Equal(t, "DRAFT", product.Status)
	assert.Equal(t, "19.99", product.EffectivePrice)

	// Verify: Outbox event was created
	events := getOutboxEvents(t, env.client, productID)
	require.Len(t, events, 1)
	assert.Equal(t, "product.created", events[0].EventType)
	assert.Equal(t, m_outbox.StatusPending, events[0].Status)
}

func TestProductUpdateFlow(t *testing.T) {
	env := newTestEnv(t)
	ctx := context.Background()

	// Create product
	productID, err := env.createProduct.Execute(ctx, create_product.Request{
		Name:                 "Original Name",
		Description:          "Original desc",
		Category:             "electronics",
		BasePriceNumerator:   1000,
		BasePriceDenominator: 100,
	})
	require.NoError(t, err)

	// Update product
	testClock.Advance(time.Hour)
	err = env.updateProduct.Execute(ctx, update_product.Request{
		ProductID:   productID,
		Name:        "Updated Name",
		Description: "Updated desc",
		Category:    "gadgets",
	})
	require.NoError(t, err)

	// Verify update
	product, err := env.getProduct.Execute(ctx, productID, testClock.Now())
	require.NoError(t, err)
	assert.Equal(t, "Updated Name", product.Name)
	assert.Equal(t, "Updated desc", product.Description)
	assert.Equal(t, "gadgets", product.Category)

	// Verify: Two outbox events (created + updated)
	events := getOutboxEvents(t, env.client, productID)
	require.Len(t, events, 2)
	assert.Equal(t, "product.created", events[0].EventType)
	assert.Equal(t, "product.updated", events[1].EventType)
}

func TestProductActivationDeactivation(t *testing.T) {
	env := newTestEnv(t)
	ctx := context.Background()

	// Create product
	productID, err := env.createProduct.Execute(ctx, create_product.Request{
		Name: "Activatable Product", Description: "desc",
		Category: "services", BasePriceNumerator: 5000, BasePriceDenominator: 100,
	})
	require.NoError(t, err)

	// Activate
	testClock.Advance(time.Minute)
	err = env.activateProduct.Execute(ctx, productID)
	require.NoError(t, err)

	product, err := env.getProduct.Execute(ctx, productID, testClock.Now())
	require.NoError(t, err)
	assert.Equal(t, "ACTIVE", product.Status)

	// Deactivate
	testClock.Advance(time.Minute)
	err = env.deactivateProduct.Execute(ctx, productID)
	require.NoError(t, err)

	product, err = env.getProduct.Execute(ctx, productID, testClock.Now())
	require.NoError(t, err)
	assert.Equal(t, "INACTIVE", product.Status)

	// Verify events
	events := getOutboxEvents(t, env.client, productID)
	require.Len(t, events, 3)
	assert.Equal(t, "product.created", events[0].EventType)
	assert.Equal(t, "product.activated", events[1].EventType)
	assert.Equal(t, "product.deactivated", events[2].EventType)
}

func TestDiscountApplicationWithPriceCalculation(t *testing.T) {
	env := newTestEnv(t)
	ctx := context.Background()

	// Create and activate product ($100.00)
	productID, err := env.createProduct.Execute(ctx, create_product.Request{
		Name: "Discountable Product", Description: "desc",
		Category: "electronics", BasePriceNumerator: 10000, BasePriceDenominator: 100,
	})
	require.NoError(t, err)

	testClock.Advance(time.Minute)
	err = env.activateProduct.Execute(ctx, productID)
	require.NoError(t, err)

	// Apply 20% discount
	testClock.Advance(time.Minute)
	discountStart := testClock.Now()
	discountEnd := discountStart.Add(30 * 24 * time.Hour)

	err = env.applyDiscount.Execute(ctx, apply_discount.Request{
		ProductID:  productID,
		Percentage: 20.0,
		StartDate:  discountStart,
		EndDate:    discountEnd,
	})
	require.NoError(t, err)

	// Verify effective price ($100 - 20% = $80)
	product, err := env.getProduct.Execute(ctx, productID, testClock.Now())
	require.NoError(t, err)
	assert.Equal(t, "80.00", product.EffectivePrice)
	require.NotNil(t, product.DiscountPercent)
	assert.InDelta(t, 20.0, *product.DiscountPercent, 0.01)

	// Verify events
	events := getOutboxEvents(t, env.client, productID)
	require.Len(t, events, 3)
	assert.Equal(t, "discount.applied", events[2].EventType)
}

func TestRemoveDiscountFlow(t *testing.T) {
	env := newTestEnv(t)
	ctx := context.Background()

	// Create, activate, apply discount
	productID := createActiveProductWithDiscount(t, env)

	// Remove discount
	testClock.Advance(time.Minute)
	err := env.removeDiscount.Execute(ctx, productID)
	require.NoError(t, err)

	// Verify price is back to base
	product, err := env.getProduct.Execute(ctx, productID, testClock.Now())
	require.NoError(t, err)
	assert.Equal(t, "100.00", product.EffectivePrice)
	assert.Nil(t, product.DiscountPercent)

	events := getOutboxEvents(t, env.client, productID)
	assert.Equal(t, "discount.removed", events[len(events)-1].EventType)
}

func TestBusinessRuleValidation_DiscountOnInactiveProduct(t *testing.T) {
	env := newTestEnv(t)
	ctx := context.Background()

	// Create product (DRAFT — not active)
	productID, err := env.createProduct.Execute(ctx, create_product.Request{
		Name: "Draft Product", Description: "desc",
		Category: "electronics", BasePriceNumerator: 5000, BasePriceDenominator: 100,
	})
	require.NoError(t, err)

	// Try to apply discount — should fail
	err = env.applyDiscount.Execute(ctx, apply_discount.Request{
		ProductID:  productID,
		Percentage: 10.0,
		StartDate:  testClock.Now(),
		EndDate:    testClock.Now().Add(30 * 24 * time.Hour),
	})
	assert.ErrorIs(t, err, domain.ErrProductNotActive)
}

func TestBusinessRuleValidation_DoubleActivation(t *testing.T) {
	env := newTestEnv(t)
	ctx := context.Background()

	productID, err := env.createProduct.Execute(ctx, create_product.Request{
		Name: "Active Product", Description: "desc",
		Category: "electronics", BasePriceNumerator: 5000, BasePriceDenominator: 100,
	})
	require.NoError(t, err)

	testClock.Advance(time.Minute)
	err = env.activateProduct.Execute(ctx, productID)
	require.NoError(t, err)

	// Try to activate again — should fail
	err = env.activateProduct.Execute(ctx, productID)
	assert.ErrorIs(t, err, domain.ErrAlreadyActive)
}

func TestBusinessRuleValidation_RemoveNonExistentDiscount(t *testing.T) {
	env := newTestEnv(t)
	ctx := context.Background()

	productID, _ := env.createProduct.Execute(ctx, create_product.Request{
		Name: "No Discount Product", Description: "desc",
		Category: "electronics", BasePriceNumerator: 5000, BasePriceDenominator: 100,
	})

	testClock.Advance(time.Minute)
	_ = env.activateProduct.Execute(ctx, productID)

	err := env.removeDiscount.Execute(ctx, productID)
	assert.ErrorIs(t, err, domain.ErrNoDiscount)
}

func TestListActiveProducts(t *testing.T) {
	env := newTestEnv(t)
	ctx := context.Background()

	// Create 3 products: 2 active, 1 draft
	for i, name := range []string{"Product A", "Product B", "Product C"} {
		id, err := env.createProduct.Execute(ctx, create_product.Request{
			Name: name, Description: "desc",
			Category: "electronics", BasePriceNumerator: int64((i + 1) * 1000), BasePriceDenominator: 100,
		})
		require.NoError(t, err)

		if i < 2 { // Only activate first two
			testClock.Advance(time.Minute)
			require.NoError(t, env.activateProduct.Execute(ctx, id))
		}
	}

	// List active products
	result, err := env.listProducts.Execute(ctx, contracts.ListParams{
		PageSize: 10,
	})
	require.NoError(t, err)
	assert.Len(t, result.Products, 2)
	assert.Empty(t, result.NextPageToken) // No more pages
}

func TestListProductsByCategory(t *testing.T) {
	env := newTestEnv(t)
	ctx := context.Background()

	// Create products in different categories
	categories := []string{"electronics", "clothing", "electronics"}
	for i, cat := range categories {
		id, err := env.createProduct.Execute(ctx, create_product.Request{
			Name: fmt.Sprintf("Product %d", i), Description: "desc",
			Category: cat, BasePriceNumerator: 5000, BasePriceDenominator: 100,
		})
		require.NoError(t, err)
		testClock.Advance(time.Minute)
		require.NoError(t, env.activateProduct.Execute(ctx, id))
	}

	// Filter by electronics
	result, err := env.listProducts.Execute(ctx, contracts.ListParams{
		Category: "electronics",
		PageSize: 10,
	})
	require.NoError(t, err)
	assert.Len(t, result.Products, 2)

	for _, p := range result.Products {
		assert.Equal(t, "electronics", p.Category)
	}
}

func TestProductNotFound(t *testing.T) {
	env := newTestEnv(t)
	ctx := context.Background()

	_, err := env.getProduct.Execute(ctx, "non-existent-id", testClock.Now())
	assert.ErrorIs(t, err, domain.ErrProductNotFound)
}

// --- Helpers ---

func createActiveProductWithDiscount(t *testing.T, env *testEnv) string {
	t.Helper()
	ctx := context.Background()

	productID, err := env.createProduct.Execute(ctx, create_product.Request{
		Name: "Discounted Product", Description: "desc",
		Category: "electronics", BasePriceNumerator: 10000, BasePriceDenominator: 100,
	})
	require.NoError(t, err)

	testClock.Advance(time.Minute)
	require.NoError(t, env.activateProduct.Execute(ctx, productID))

	testClock.Advance(time.Minute)
	now := testClock.Now()
	require.NoError(t, env.applyDiscount.Execute(ctx, apply_discount.Request{
		ProductID:  productID,
		Percentage: 20.0,
		StartDate:  now,
		EndDate:    now.Add(30 * 24 * time.Hour),
	}))

	return productID
}
