package product

import (
	"context"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/web007-spec/product-catalog-service/proto/product/v1"
)

// ActivateProduct handles the ActivateProduct gRPC call.
func (h *Handler) ActivateProduct(ctx context.Context, req *pb.ActivateProductRequest) (*pb.ActivateProductReply, error) {
	if req.ProductId == "" {
		return nil, status.Error(codes.InvalidArgument, "product_id is required")
	}

	if err := h.commands.ActivateProduct.Execute(ctx, req.ProductId); err != nil {
		return nil, mapDomainErrorToGRPC(err)
	}

	return &pb.ActivateProductReply{}, nil
}

// DeactivateProduct handles the DeactivateProduct gRPC call.
func (h *Handler) DeactivateProduct(ctx context.Context, req *pb.DeactivateProductRequest) (*pb.DeactivateProductReply, error) {
	if req.ProductId == "" {
		return nil, status.Error(codes.InvalidArgument, "product_id is required")
	}

	if err := h.commands.DeactivateProduct.Execute(ctx, req.ProductId); err != nil {
		return nil, mapDomainErrorToGRPC(err)
	}

	return &pb.DeactivateProductReply{}, nil
}

// ApplyDiscount handles the ApplyDiscount gRPC call.
func (h *Handler) ApplyDiscount(ctx context.Context, req *pb.ApplyDiscountRequest) (*pb.RemoveDiscountReply, error) {
	if req.ProductId == "" {
		return nil, status.Error(codes.InvalidArgument, "product_id is required")
	}
	if req.StartDate == nil || req.EndDate == nil {
		return nil, status.Error(codes.InvalidArgument, "start_date and end_date are required")
	}
	if req.Percentage <= 0 || req.Percentage > 100 {
		return nil, status.Error(codes.InvalidArgument, "percentage must be between 0 and 100")
	}

	appReq := mapApplyDiscountRequest(req)

	if err := h.commands.ApplyDiscount.Execute(ctx, appReq); err != nil {
		return nil, mapDomainErrorToGRPC(err)
	}

	return &pb.RemoveDiscountReply{}, nil
}

// RemoveDiscount handles the RemoveDiscount gRPC call.
func (h *Handler) RemoveDiscount(ctx context.Context, req *pb.RemoveDiscountRequest) (*pb.RemoveDiscountReply, error) {
	if req.ProductId == "" {
		return nil, status.Error(codes.InvalidArgument, "product_id is required")
	}

	if err := h.commands.RemoveDiscount.Execute(ctx, req.ProductId); err != nil {
		return nil, mapDomainErrorToGRPC(err)
	}

	return &pb.RemoveDiscountReply{}, nil
}
