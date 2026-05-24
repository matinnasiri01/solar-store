package entity

import "time"

type CreateBatteryRequest struct {
	Name       string `json:"name" validate:"required,min=3,max=255"`
	Model      string `json:"model" validate:"required"`
	Brand      string `json:"brand" validate:"required"`
	Technology string `json:"technology" validate:"required,oneof=Lithium AGM Gel Lead-acid"`
	CapacityAH int    `json:"capacity_ah" validate:"required,min=1"`
	Voltage    int    `json:"voltage" validate:"required,oneof=12 24 48"`
	BasePrice  int    `json:"base_price" validate:"required,min=0"`

	Dimension      string   `json:"dimension,omitempty"`
	WeightKg       int      `json:"weight_kg,omitempty"`
	DOD            string   `json:"dod,omitempty"`
	Temperature    string   `json:"temperature,omitempty"`
	Cycle          int      `json:"cycle,omitempty"`
	IP             string   `json:"ip,omitempty"`
	Installation   string   `json:"installation,omitempty"`
	WarrantyMonths int      `json:"warranty_months,omitempty"`
	Images         []string `json:"images,omitempty"`
	Catalog        string   `json:"catalog,omitempty"`
}

type UpdateBatteryRequest struct {
	Name            *string  `json:"name,omitempty"`
	Model           *string  `json:"model,omitempty"`
	Brand           *string  `json:"brand,omitempty"`
	Technology      *string  `json:"technology,omitempty"`
	CapacityAH      *int     `json:"capacity_ah,omitempty"`
	Voltage         *int     `json:"voltage,omitempty"`
	BasePrice       *int     `json:"base_price,omitempty"`
	DiscountPercent *float64 `json:"discount_percent,omitempty"`
	IsActive        *bool    `json:"is_active,omitempty"`
	IsAvailable     *bool    `json:"is_available,omitempty"`
}

type BatteryResponse struct {
	ID              string    `json:"id"`
	SKU             string    `json:"sku"`
	Slug            string    `json:"slug"`
	Name            string    `json:"name"`
	Model           string    `json:"model"`
	Brand           string    `json:"brand"`
	Technology      string    `json:"technology"`
	CapacityAH      int       `json:"capacity_ah"`
	Voltage         int       `json:"voltage"`
	EnergyKWh       float64   `json:"energy_kwh"`
	Dimension       string    `json:"dimension"`
	WeightKg        int       `json:"weight_kg"`
	DOD             string    `json:"dod"`
	Temperature     string    `json:"temperature"`
	Cycle           int       `json:"cycle"`
	IP              string    `json:"ip"`
	Installation    string    `json:"installation"`
	BasePrice       int       `json:"base_price"`
	DiscountPercent float64   `json:"discount_percent"`
	FinalPrice      int       `json:"final_price"`
	WarrantyMonths  int       `json:"warranty_months"`
	IsActive        bool      `json:"is_active"`
	IsAvailable     bool      `json:"is_available"`
	Images          []string  `json:"images"`
	Catalog         string    `json:"catalog"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

func (b *Battery) ToResponse() *BatteryResponse {
	return &BatteryResponse{
		ID:              b.ID,
		SKU:             b.SKU,
		Slug:            b.Slug,
		Name:            b.Name,
		Model:           b.Model,
		Brand:           b.Brand,
		Technology:      b.Technology,
		CapacityAH:      b.CapacityAH,
		Voltage:         b.Voltage,
		EnergyKWh:       b.EnergyKWh,
		Dimension:       b.Dimension,
		WeightKg:        b.WeightKg,
		DOD:             b.DOD,
		Temperature:     b.Temperature,
		Cycle:           b.Cycle,
		IP:              b.IP,
		Installation:    b.Installation,
		BasePrice:       b.BasePrice,
		DiscountPercent: b.DiscountPercent,
		FinalPrice:      b.FinalPrice,
		WarrantyMonths:  b.WarrantyMonths,
		IsActive:        b.IsActive,
		IsAvailable:     b.IsAvailable,
		Images:          b.Images,
		Catalog:         b.Catalog,
		CreatedAt:       b.CreatedAt,
		UpdatedAt:       b.UpdatedAt,
	}
}
