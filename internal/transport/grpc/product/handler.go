// Package product provides the gRPC transport layer for the Product Catalog Service.
package product

import (
	"github.com/web007-spec/product-catalog-service/internal/app/product/queries/get_product"
	"github.com/web007-spec/product-catalog-service/internal/app/product/queries/list_products"
	"github.com/web007-spec/product-catalog-service/internal/app/product/usecases/activate_product"
	"github.com/web007-spec/product-catalog-service/internal/app/product/usecases/apply_discount"
	"github.com/web007-spec/product-catalog-service/internal/app/product/usecases/create_product"
	"github.com/web007-spec/product-catalog-service/internal/app/product/usecases/remove_discount"
	"github.com/web007-spec/product-catalog-service/internal/app/product/usecases/update_product"
	"github.com/web007-spec/product-catalog-service/internal/pkg/clock"
	pb "github.com/web007-spec/product-catalog-service/proto/product/v1"
)

// Commands groups all command use cases.
type Commands struct {
	CreateProduct    *create_product.Interactor
	UpdateProduct    *update_product.Interactor
	ActivateProduct  *activate_product.ActivateInteractor
	DeactivateProduct *activate_product.DeactivateInteractor
	ApplyDiscount    *apply_discount.Interactor
	RemoveDiscount   *remove_discount.Interactor
}

// Queries groups all query handlers.
type Queries struct {
	GetProduct   *get_product.Query
	ListProducts *list_products.Query
}

// Handler implements the gRPC ProductServiceServer.
// Handlers are thin: validate → map → call usecase → return response.
type Handler struct {
	pb.UnimplementedProductServiceServer
	commands Commands
	queries  Queries
	clock    clock.Clock
}

// NewHandler creates a new gRPC handler.
func NewHandler(commands Commands, queries Queries, clk clock.Clock) *Handler {
	return &Handler{
		commands: commands,
		queries:  queries,
		clock:    clk,
	}
}
