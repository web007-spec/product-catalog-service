package product

import (
	"context"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/web007-spec/product-catalog-service/internal/app/product/contracts"
	pb "github.com/web007-spec/product-catalog-service/proto/product/v1"
)

// GetProduct handles the GetProduct gRPC call.
func (h *Handler) GetProduct(ctx context.Context, req *pb.GetProductRequest) (*pb.GetProductReply, error) {
	if req.ProductId == "" {
		return nil, status.Error(codes.InvalidArgument, "product_id is required")
	}

	now := h.clock.Now()
	dto, err := h.queries.GetProduct.Execute(ctx, req.ProductId, now)
	if err != nil {
		return nil, mapDomainErrorToGRPC(err)
	}

	return &pb.GetProductReply{
		Product: mapProductDTOToProto(dto),
	}, nil
}

// ListProducts handles the ListProducts gRPC call.
func (h *Handler) ListProducts(ctx context.Context, req *pb.ListProductsRequest) (*pb.ListProductsReply, error) {
	params := contracts.ListParams{
		Category:  req.Category,
		PageSize:  req.PageSize,
		PageToken: req.PageToken,
	}

	result, err := h.queries.ListProducts.Execute(ctx, params)
	if err != nil {
		return nil, mapDomainErrorToGRPC(err)
	}

	views := make([]*pb.ProductView, 0, len(result.Products))
	for _, dto := range result.Products {
		views = append(views, mapProductDTOToProto(dto))
	}

	return &pb.ListProductsReply{
		Products:      views,
		NextPageToken: result.NextPageToken,
	}, nil
}
