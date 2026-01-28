package dto

// CreatePropertyRequest is the request body for creating a property
type CreatePropertyRequest struct {
	Title         string   `json:"title" binding:"required,min=3,max=200"`
	TitleAr       string   `json:"title_ar"`
	Description   string   `json:"description" binding:"required,min=10"`
	DescriptionAr string   `json:"description_ar"`
	PropertyType  string   `json:"property_type" binding:"required,oneof=apartment villa townhouse penthouse office retail warehouse land"`
	Category      string   `json:"category" binding:"required,oneof=residential commercial"`
	ListingType   string   `json:"listing_type" binding:"required,oneof=sale rent"`
	Price         float64  `json:"price" binding:"required,gt=0"`
	Currency      string   `json:"currency" binding:"required"`
	Bedrooms      int      `json:"bedrooms" binding:"gte=0"`
	Bathrooms     int      `json:"bathrooms" binding:"gte=0"`
	BuiltUpArea   float64  `json:"built_up_area" binding:"gt=0"`
	PlotArea      float64  `json:"plot_area"`
	UnitOfMeasure string   `json:"unit_of_measure" binding:"required,oneof=sqft sqm"`
	Furnished     string   `json:"furnished" binding:"oneof=furnished unfurnished semi"`
	Parking       int      `json:"parking" binding:"gte=0"`
	Facilities    []string `json:"facilities"`
	Amenities     []string `json:"amenities"`
	Views         []string `json:"views"`
	Photos        []string `json:"photos"`

	// Address
	Country      string  `json:"country" binding:"required"`
	City         string  `json:"city" binding:"required"`
	Community    string  `json:"community"`
	SubCommunity string  `json:"sub_community"`
	Street       string  `json:"street"`
	Building     string  `json:"building"`
	Latitude     float64 `json:"latitude"`
	Longitude    float64 `json:"longitude"`
}

// UpdatePropertyRequest is the request body for updating a property
type UpdatePropertyRequest struct {
	Title         *string  `json:"title,omitempty"`
	TitleAr       *string  `json:"title_ar,omitempty"`
	Description   *string  `json:"description,omitempty"`
	Price         *float64 `json:"price,omitempty"`
	Status        *string  `json:"status,omitempty"`
	IsVerified    *bool    `json:"is_verified,omitempty"`
	IsExclusive   *bool    `json:"is_exclusive,omitempty"`
}

// PropertyResponse is the response for property endpoints
type PropertyResponse struct {
	ID            int64                 `json:"id"`
	RefNo         string                `json:"ref_no"`
	Title         string                `json:"title"`
	TitleAr       string                `json:"title_ar"`
	Description   string                `json:"description"`
	PropertyType  string                `json:"property_type"`
	Category      string                `json:"category"`
	ListingType   string                `json:"listing_type"`
	Status        string                `json:"status"`
	Price         float64               `json:"price"`
	Currency      string                `json:"currency"`
	Bedrooms      int                   `json:"bedrooms"`
	Bathrooms     int                   `json:"bathrooms"`
	BuiltUpArea   float64               `json:"built_up_area"`
	PlotArea      float64               `json:"plot_area"`
	Furnished     string                `json:"furnished"`
	Parking       int                   `json:"parking"`
	IsVerified    bool                  `json:"is_verified"`
	IsExclusive   bool                  `json:"is_exclusive"`
	Address       *AddressResponse      `json:"address,omitempty"`
	Agent         *AgentResponse        `json:"agent,omitempty"`
	Facilities    []string              `json:"facilities"`
	Photos        []string              `json:"photos"`
}

// AddressResponse is the address in property response
type AddressResponse struct {
	Country      string  `json:"country"`
	City         string  `json:"city"`
	Community    string  `json:"community"`
	SubCommunity string  `json:"sub_community"`
	Latitude     float64 `json:"latitude"`
	Longitude    float64 `json:"longitude"`
	LocationURL  string  `json:"location_url"`
}

// AgentResponse is the agent info in property response
type AgentResponse struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
	Phone string `json:"phone"`
	Photo string `json:"photo"`
}

// GetPropertiesRequest is the request for listing properties with filters
type GetPropertiesRequest struct {
	Page         int      `form:"page" binding:"gte=1"`
	PageSize     int      `form:"page_size" binding:"gte=1,lte=100"`
	ListingType  string   `form:"listing_type"`
	PropertyType string   `form:"property_type"`
	Category     string   `form:"category"`
	MinPrice     *float64 `form:"min_price"`
	MaxPrice     *float64 `form:"max_price"`
	Bedrooms     *int     `form:"bedrooms"`
	City         string   `form:"city"`
	Community    string   `form:"community"`
	SortBy       string   `form:"sort_by"`
	SortOrder    string   `form:"sort_order"`
}

// PaginatedResponse is a generic paginated response
type PaginatedResponse[T any] struct {
	Data       []T   `json:"data"`
	TotalCount int64 `json:"total_count"`
	Page       int   `json:"page"`
	PageSize   int   `json:"page_size"`
	TotalPages int   `json:"total_pages"`
}
