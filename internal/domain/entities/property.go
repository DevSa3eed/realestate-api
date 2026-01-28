package entities

import "time"

// Property represents a real estate property
type Property struct {
	ID              int64     `json:"id"`
	RefNo           string    `json:"ref_no"`
	Title           string    `json:"title"`
	TitleAr         string    `json:"title_ar"`
	Description     string    `json:"description"`
	DescriptionAr   string    `json:"description_ar"`
	PropertyType    string    `json:"property_type"`    // apartment, villa, office, etc.
	Category        string    `json:"category"`         // residential, commercial
	ListingType     string    `json:"listing_type"`     // sale, rent
	Status          string    `json:"status"`           // active, pending, sold
	Price           float64   `json:"price"`
	Currency        string    `json:"currency"`
	Bedrooms        int       `json:"bedrooms"`
	Bathrooms       int       `json:"bathrooms"`
	BuiltUpArea     float64   `json:"built_up_area"`
	PlotArea        float64   `json:"plot_area"`
	UnitOfMeasure   string    `json:"unit_of_measure"` // sqft, sqm
	Furnished       string    `json:"furnished"`       // furnished, unfurnished, semi
	Parking         int       `json:"parking"`
	CompanyID       int64     `json:"company_id"`
	AgentID         int64     `json:"agent_id"`
	IsVerified      bool      `json:"is_verified"`
	IsExclusive     bool      `json:"is_exclusive"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

// PropertyAddress represents the location of a property
type PropertyAddress struct {
	ID           int64   `json:"id"`
	PropertyID   int64   `json:"property_id"`
	Country      string  `json:"country"`
	City         string  `json:"city"`
	Community    string  `json:"community"`
	SubCommunity string  `json:"sub_community"`
	Street       string  `json:"street"`
	Building     string  `json:"building"`
	Latitude     float64 `json:"latitude"`
	Longitude    float64 `json:"longitude"`
	LocationURL  string  `json:"location_url"`
}

// PropertyFacility represents amenities/facilities of a property
type PropertyFacility struct {
	ID         int64  `json:"id"`
	PropertyID int64  `json:"property_id"`
	Category   string `json:"category"` // amenity, facility, view
	Title      string `json:"title"`
}
