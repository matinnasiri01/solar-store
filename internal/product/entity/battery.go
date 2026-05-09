package entity

import "time"

type Battery struct {
	ID           string    `json:"id" db:"id"`
	Name         string    `json:"name" db:"name"`
	Model        string    `json:"model" db:"model"`
	Technology   string    `json:"technology" db:"technology"`
	Capacity     int       `json:"capacity" db:"capacity"`
	Voltage      int       `json:"voltage" db:"voltage"`
	Dimension    string    `json:"dimension" db:"dimension"` // (W/H/D) *mm
	Weight       int       `json:"weight" db:"weight"`
	DOD          string    `json:"dod" db:"dod"`                 // exp: 93%
	Temperature  string    `json:"temperature" db:"temperature"` // Operating temperature
	Cycle        int       `json:"cycle" db:"cycle"`             // Cycle life
	Price        int       `json:"price" db:"price"`
	Warranty     int       `json:"warranty" db:"warranty"`
	IP           string    `json:"ip" db:"ip"`                     // exp: IP20
	Installation string    `json:"installation" db:"installation"` // Wall-mounted
	Images       []string  `json:"images" db:"images::text[]"`
	Catalog      string    `json:"catalog" db:"catalog"`
	CreatedAt    time.Time `json:"created_at" db:"created_at"`
	UpdatedAt    time.Time `json:"updated_at" db:"updated_at"`
}
