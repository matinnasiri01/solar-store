package entity

import (
	"fmt"
	"strings"
	"time"
)

type Battery struct {
	ID   string `json:"id" db:"id"`
	SKU  string `json:"sku" db:"sku"`
	Slug string `json:"slug" db:"slug"`

	// Basic info
	Name       string `json:"name" db:"name"`
	Model      string `json:"model" db:"model"`
	Brand      string `json:"brand" db:"brand"`
	Technology string `json:"technology" db:"technology"` // Lithium-ion, AGM, Gel, Lead-acid

	CapacityAH int     `json:"capacity_ah" db:"capacity_ah"`
	Voltage    int     `json:"voltage" db:"voltage"`
	EnergyKWh  float64 `json:"energy_kwh" db:"energy_kwh"`

	Dimension string `json:"dimension" db:"dimension"` // "WxHxD"  "442x380x135"
	WeightKg  int    `json:"weight_kg" db:"weight_kg"`

	DOD          string `json:"dod" db:"dod"`                   // Depth of Discharge "93%"
	Temperature  string `json:"temperature" db:"temperature"`   // Operating temperature "-20°C to 60°C"
	Cycle        int    `json:"cycle" db:"cycle"`               // Cycle life
	IP           string `json:"ip" db:"ip"`                     // IP rating "IP20", "IP65"
	Installation string `json:"installation" db:"installation"` // Wall-mounted, Floor-standing, Rack-mounted

	// Pricing
	BasePrice       int     `json:"base_price" db:"base_price"`
	DiscountPercent float64 `json:"discount_percent" db:"discount_percent"`
	FinalPrice      int     `json:"final_price" db:"final_price"` // base_price * (1 - discount_percent/100)

	// Warranty
	WarrantyMonths int `json:"warranty_months" db:"warranty_months"`

	// Status
	IsActive    bool `json:"is_active" db:"is_active"`
	IsAvailable bool `json:"is_available" db:"is_available"`

	// Media
	Images  []string `json:"images" db:"images"`
	Catalog string   `json:"catalog" db:"catalog"`

	// SEO
	MetaTitle string `json:"meta_title" db:"meta_title"`
	MetaDesc  string `json:"meta_desc" db:"meta_desc"`

	// Timestamps
	CreatedAt time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt time.Time  `json:"updated_at" db:"updated_at"`
	DeletedAt *time.Time `json:"deleted_at,omitempty" db:"deleted_at"`
}

func (b *Battery) CalculateEnergyKWh() float64 {
	return (float64(b.Voltage) * float64(b.CapacityAH)) / 1000
}

func (b *Battery) CalculateFinalPrice() int {
	if b.DiscountPercent > 0 {
		return int(float64(b.BasePrice) * (1 - b.DiscountPercent/100))
	}
	return b.BasePrice
}

func (b *Battery) GenerateSlug() string {
	slug := strings.ToLower(b.Name)
	slug = strings.ReplaceAll(slug, " ", "-")
	slug = strings.ReplaceAll(slug, "_", "-")
	return fmt.Sprintf("%s-%s", slug, b.Model)
}

func (b *Battery) BeforeSave() {
	b.EnergyKWh = b.CalculateEnergyKWh()
	b.FinalPrice = b.CalculateFinalPrice()
	if b.Slug == "" {
		b.Slug = b.GenerateSlug()
	}
}
