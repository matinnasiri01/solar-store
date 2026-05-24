package repository

import (
	"context"
	"solarstore/internal/product/entity"
)

type ProductRepository interface {
	Create(ctx context.Context, battery *entity.Battery) error
	GetByID(ctx context.Context, id string) (*entity.Battery, error)
	GetBySKU(ctx context.Context, sku string) (*entity.Battery, error)
	GetBySlug(ctx context.Context, slug string) (*entity.Battery, error)
	Update(ctx context.Context, battery *entity.Battery) error
	Delete(ctx context.Context, id string) error     // Hard delete
	SoftDelete(ctx context.Context, id string) error // Soft delete

	List(ctx context.Context, filter *ProductFilter) (*ListResult, error)
	ListByIDs(ctx context.Context, ids []string) ([]*entity.Battery, error)
	Search(ctx context.Context, query string, limit int) ([]*entity.Battery, error)

	CreateBatch(ctx context.Context, batteries []*entity.Battery) error
	UpdateBatch(ctx context.Context, batteries []*entity.Battery) error

	Count(ctx context.Context, filter *ProductFilter) (int, error)
	GetPopular(ctx context.Context, limit int) ([]*entity.Battery, error)
	GetNewArrivals(ctx context.Context, days int, limit int) ([]*entity.Battery, error)

	UpdatePrice(ctx context.Context, id string, newPrice int) error
	ApplyDiscount(ctx context.Context, id string, discountPercent float64) error

	GetStockStatus(ctx context.Context, productID string) (*StockStatus, error)
}

type ProductFilter struct {
	IDs  []string `json:"ids,omitempty"`
	SKUs []string `json:"skus,omitempty"`

	Brand        *string `json:"brand,omitempty"`
	Technology   *string `json:"technology,omitempty"`   // Lithium, AGM, Gel
	Installation *string `json:"installation,omitempty"` // Wall-mounted, Floor-standing

	MinCapacity *int `json:"min_capacity,omitempty"`
	MaxCapacity *int `json:"max_capacity,omitempty"`
	MinVoltage  *int `json:"min_voltage,omitempty"`
	MaxVoltage  *int `json:"max_voltage,omitempty"`
	MinPrice    *int `json:"min_price,omitempty"`
	MaxPrice    *int `json:"max_price,omitempty"`
	MinCycle    *int `json:"min_cycle,omitempty"`
	MaxCycle    *int `json:"max_cycle,omitempty"`

	IsActive    *bool `json:"is_active,omitempty"`
	IsAvailable *bool `json:"is_available,omitempty"`

	SearchQuery *string `json:"search_query,omitempty"`

	SortBy    string `json:"sort_by,omitempty"`    // price, created_at, popularity, capacity
	SortOrder string `json:"sort_order,omitempty"` // asc, desc

	Limit  int `json:"limit,omitempty"`
	Offset int `json:"offset,omitempty"`
}

func (f *ProductFilter) SetDefaults() {
	if f.Limit == 0 {
		f.Limit = 20
	}
	if f.SortBy == "" {
		f.SortBy = "created_at"
	}
	if f.SortOrder == "" {
		f.SortOrder = "desc"
	}
}

type ListResult struct {
	Products   []*entity.Battery `json:"products"`
	TotalCount int               `json:"total_count"`
	Page       int               `json:"page"`
	PageSize   int               `json:"page_size"`
	TotalPages int               `json:"total_pages"`
}

func (r *ListResult) CalculateTotalPages() {
	if r.PageSize > 0 {
		r.TotalPages = (r.TotalCount + r.PageSize - 1) / r.PageSize
	}
}

type StockStatus struct {
	ProductID         string `json:"product_id"`
	AvailableQuantity int    `json:"available_quantity"`
	IsInStock         bool   `json:"is_in_stock"`
	ReservedQuantity  int    `json:"reserved_quantity"`
}
