package product

import (
	"context"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/web007-spec/product-catalog-service/internal/app/product/usecases/create_product"
	pb "github.com/web007-spec/product-catalog-service/proto/product/v1"
)

// CreateProduct handles the CreateProduct gRPC call.
func (h *Handler) CreateProduct(ctx context.Context, req *pb.CreateProductRequest) (*pb.CreateProductReply, error) {
	// 1. Validate proto request
	if err := validateCreateRequest(req); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	// 2. Map proto to application request
	appReq := create_product.Request{
		Name:                 req.Name,
		Description:          req.Description,
		Category:             req.Category,
		BasePriceNumerator:   req.BasePriceNumerator,
		BasePriceDenominator: req.BasePriceDenominator,
	}

	// 3. Call usecase
	productID, err := h.commands.CreateProduct.Execute(ctx, appReq)
	if err != nil {
		return nil, mapDomainErrorToGRPC(err)
	}

	// 4. Return response
	return &pb.CreateProductReply{
		ProductId: productID,
	}, nil
}

func validateCreateRequest(req *pb.CreateProductRequest) error {
	if req.Name == "" {
		return errNameRequired
	}
	if req.Category == "" {
		return errCategoryRequired
	}
	if req.BasePriceDenominator == 0 {
		return errDenominatorZero
	}
	return nil
}
