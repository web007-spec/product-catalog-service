package product

import (
	"fmt"

	"github.com/web007-spec/product-catalog-service/internal/app/product/contracts"
	"github.com/web007-spec/product-catalog-service/internal/app/product/domain"
	"github.com/web007-spec/product-catalog-service/internal/app/product/usecases/apply_discount"
	pb "github.com/web007-spec/product-catalog-service/proto/product/v1"
)

// mapProductDTOToProto converts a read-side DTO to a proto ProductView.
func mapProductDTOToProto(dto *contracts.ProductDTO) *pb.ProductView {
	basePrice := fmt.Sprintf("%d/%d", dto.BasePriceNum, dto.BasePriceDenom)

	view := &pb.ProductView{
		Id:             dto.ID,
		Name:           dto.Name,
		Description:    dto.Description,
		Category:       dto.Category,
		BasePrice:      basePrice,
		EffectivePrice: dto.EffectivePrice,
		Status:         dto.Status,
		CreatedAt:      dto.CreatedAt,
		UpdatedAt:      dto.UpdatedAt,
	}

	if dto.DiscountPercent != nil {
		view.DiscountPercent = dto.DiscountPercent
	}

	return view
}

// mapApplyDiscountRequest converts a proto ApplyDiscountRequest to the use case request.
func mapApplyDiscountRequest(req *pb.ApplyDiscountRequest) apply_discount.Request {
	return apply_discount.Request{
		ProductID:  req.ProductId,
		Percentage: req.Percentage,
		StartDate:  req.StartDate.AsTime(),
		EndDate:    req.EndDate.AsTime(),
	}
}

// mapProductToProto converts a domain Product to a proto ProductView.
// Used for write-response scenarios when the handler needs to return the product.
func mapProductToProto(p *domain.Product, effectivePrice string) *pb.ProductView {
	view := &pb.ProductView{
		Id:             p.ID(),
		Name:           p.Name(),
		Description:    p.Description(),
		Category:       p.Category(),
		BasePrice:      p.BasePrice().String(),
		EffectivePrice: effectivePrice,
		Status:         string(p.Status()),
		CreatedAt:      p.CreatedAt().String(),
		UpdatedAt:      p.UpdatedAt().String(),
	}

	return view
}
