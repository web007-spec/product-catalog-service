package repo

import (
	"context"
	"encoding/base64"
	"fmt"
	"math/big"
	"time"

	"cloud.google.com/go/spanner"

	"github.com/web007-spec/product-catalog-service/internal/app/product/contracts"
	"github.com/web007-spec/product-catalog-service/internal/app/product/domain"
	"github.com/web007-spec/product-catalog-service/internal/models/m_product"
)

// ProductReadModel implements contracts.ProductReadModel using direct Spanner queries.
// This is the read side of CQRS — no domain objects, just DTOs.
type ProductReadModel struct {
	client *spanner.Client
}

// NewProductReadModel creates a new read model.
func NewProductReadModel(client *spanner.Client) *ProductReadModel {
	return &ProductReadModel{client: client}
}

// GetByID returns a product DTO by ID with effective price calculated.
func (rm *ProductReadModel) GetByID(ctx context.Context, id string, now time.Time) (*contracts.ProductDTO, error) {
	stmt := spanner.Statement{
		SQL: fmt.Sprintf(`SELECT %s, %s, %s, %s, %s, %s, %s, %s, %s, %s, %s, %s
			FROM %s WHERE %s = @id`,
			m_product.ProductID, m_product.Name, m_product.Description, m_product.Category,
			m_product.BasePriceNumerator, m_product.BasePriceDenominator,
			m_product.DiscountPercent, m_product.DiscountStartDate, m_product.DiscountEndDate,
			m_product.Status, m_product.CreatedAt, m_product.UpdatedAt,
			m_product.TableName, m_product.ProductID),
		Params: map[string]interface{}{
			"id": id,
		},
	}

	iter := rm.client.Single().Query(ctx, stmt)
	defer iter.Stop()

	row, err := iter.Next()
	if err != nil {
		return nil, domain.ErrProductNotFound
	}

	return rm.rowToDTO(row, now)
}

// ListActive returns a paginated list of active products.
func (rm *ProductReadModel) ListActive(ctx context.Context, params contracts.ListParams) (*contracts.ProductListResult, error) {
	var conditions []string
	sqlParams := map[string]interface{}{}

	conditions = append(conditions, fmt.Sprintf("%s = @status", m_product.Status))
	sqlParams["status"] = string(domain.ProductStatusActive)

	if params.Category != "" {
		conditions = append(conditions, fmt.Sprintf("%s = @category", m_product.Category))
		sqlParams["category"] = params.Category
	}

	whereClause := ""
	for i, cond := range conditions {
		if i == 0 {
			whereClause = "WHERE " + cond
		} else {
			whereClause += " AND " + cond
		}
	}

	// Cursor-based pagination using product_id as the cursor token.
	if params.PageToken != "" {
		decoded, err := base64.StdEncoding.DecodeString(params.PageToken)
		if err == nil {
			whereClause += fmt.Sprintf(" AND %s > @cursor", m_product.ProductID)
			sqlParams["cursor"] = string(decoded)
		}
	}

	limit := params.PageSize + 1 // fetch one extra to determine if there's a next page
	sqlParams["limit"] = int64(limit)

	query := fmt.Sprintf(`SELECT %s, %s, %s, %s, %s, %s, %s, %s, %s, %s, %s, %s
		FROM %s %s
		ORDER BY %s ASC
		LIMIT @limit`,
		m_product.ProductID, m_product.Name, m_product.Description, m_product.Category,
		m_product.BasePriceNumerator, m_product.BasePriceDenominator,
		m_product.DiscountPercent, m_product.DiscountStartDate, m_product.DiscountEndDate,
		m_product.Status, m_product.CreatedAt, m_product.UpdatedAt,
		m_product.TableName, whereClause,
		m_product.ProductID)

	stmt := spanner.Statement{
		SQL:    query,
		Params: sqlParams,
	}

	iter := rm.client.Single().Query(ctx, stmt)
	defer iter.Stop()

	now := time.Now().UTC()
	var products []*contracts.ProductDTO

	for {
		row, err := iter.Next()
		if err != nil {
			break
		}

		dto, err := rm.rowToDTO(row, now)
		if err != nil {
			return nil, err
		}
		products = append(products, dto)
	}

	result := &contracts.ProductListResult{
		Products: products,
	}

	// If we got more than PageSize, there are more pages.
	if int32(len(products)) > params.PageSize {
		result.Products = products[:params.PageSize]
		lastID := products[params.PageSize-1].ID
		result.NextPageToken = base64.StdEncoding.EncodeToString([]byte(lastID))
	}

	return result, nil
}

// rowToDTO maps a Spanner row to a ProductDTO.
func (rm *ProductReadModel) rowToDTO(row *spanner.Row, now time.Time) (*contracts.ProductDTO, error) {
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
	)

	if err := row.Columns(
		&productID, &name, &description, &category,
		&basePriceNumerator, &basePriceDenominator,
		&discountPercent, &discountStartDate, &discountEndDate,
		&status, &createdAt, &updatedAt,
	); err != nil {
		return nil, fmt.Errorf("scanning product row: %w", err)
	}

	dto := &contracts.ProductDTO{
		ID:             productID,
		Name:           name,
		Category:       category,
		BasePriceNum:   basePriceNumerator,
		BasePriceDenom: basePriceDenominator,
		Status:         status,
		CreatedAt:      createdAt.Format(time.RFC3339),
		UpdatedAt:      updatedAt.Format(time.RFC3339),
	}

	if description.Valid {
		dto.Description = description.StringVal
	}

	// Calculate effective price.
	basePrice := domain.NewMoney(basePriceNumerator, basePriceDenominator)
	effectivePrice := basePrice

	if discountPercent.Valid && discountStartDate.Valid && discountEndDate.Valid {
		pctStr := discountPercent.Numeric.String()
		pct := new(big.Rat)
		pct.SetString(pctStr)

		pctFloat, _ := pct.Float64()
		dto.DiscountPercent = &pctFloat

		start := discountStartDate.Time
		end := discountEndDate.Time
		if !now.Before(start) && now.Before(end) {
			discountAmount := new(big.Rat).Mul(
				basePrice.Amount(),
				new(big.Rat).Quo(pct, big.NewRat(100, 1)),
			)
			finalAmount := new(big.Rat).Sub(basePrice.Amount(), discountAmount)
			effectivePrice = domain.NewMoneyFromRat(finalAmount)
		}
	}

	dto.EffectivePrice = effectivePrice.String()

	return dto, nil
}
