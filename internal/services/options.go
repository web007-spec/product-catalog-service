// Package services provides the dependency injection container for the application.
package services

import (
	"github.com/web007-spec/product-catalog-service/internal/app/product/queries/get_product"
	"github.com/web007-spec/product-catalog-service/internal/app/product/queries/list_products"
	"github.com/web007-spec/product-catalog-service/internal/app/product/repo"
	"github.com/web007-spec/product-catalog-service/internal/app/product/usecases/activate_product"
	"github.com/web007-spec/product-catalog-service/internal/app/product/usecases/apply_discount"
	"github.com/web007-spec/product-catalog-service/internal/app/product/usecases/create_product"
	"github.com/web007-spec/product-catalog-service/internal/app/product/usecases/remove_discount"
	"github.com/web007-spec/product-catalog-service/internal/app/product/usecases/update_product"
	"github.com/web007-spec/product-catalog-service/internal/pkg/clock"
	"github.com/web007-spec/product-catalog-service/internal/pkg/committer"
	grpchandler "github.com/web007-spec/product-catalog-service/internal/transport/grpc/product"

	"cloud.google.com/go/spanner"
)

// Options holds all resolved dependencies for the application.
type Options struct {
	Handler   *grpchandler.Handler
	Committer *committer.Committer
}

// NewOptions wires all dependencies and returns the Options container.
func NewOptions(spannerClient *spanner.Client, clk clock.Clock) *Options {
	// Infrastructure
	c := committer.NewCommitter(spannerClient)

	// Repositories
	productRepo := repo.NewProductRepo(spannerClient)
	outboxRepo := repo.NewOutboxRepo()

	// Read models
	readModel := repo.NewProductReadModel(spannerClient)

	// Use cases (commands)
	createProduct := create_product.NewInteractor(productRepo, outboxRepo, c, clk)
	updateProduct := update_product.NewInteractor(productRepo, outboxRepo, c, clk)
	activateProduct := activate_product.NewActivateInteractor(productRepo, outboxRepo, c, clk)
	deactivateProduct := activate_product.NewDeactivateInteractor(productRepo, outboxRepo, c, clk)
	applyDiscount := apply_discount.NewInteractor(productRepo, outboxRepo, c, clk)
	removeDiscountUC := remove_discount.NewInteractor(productRepo, outboxRepo, c, clk)

	// Queries
	getProductQuery := get_product.NewQuery(readModel)
	listProductsQuery := list_products.NewQuery(readModel)

	// gRPC handler
	handler := grpchandler.NewHandler(
		grpchandler.Commands{
			CreateProduct:     createProduct,
			UpdateProduct:     updateProduct,
			ActivateProduct:   activateProduct,
			DeactivateProduct: deactivateProduct,
			ApplyDiscount:     applyDiscount,
			RemoveDiscount:    removeDiscountUC,
		},
		grpchandler.Queries{
			GetProduct:   getProductQuery,
			ListProducts: listProductsQuery,
		},
		clk,
	)

	return &Options{
		Handler:   handler,
		Committer: c,
	}
}
