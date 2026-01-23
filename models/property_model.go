package models

// Categories structure
type Categories struct {
	Name    string   `json:"Name"`
	Slug    string   `json:"Slug"`
	Type    string   `json:"Type"`
	Display []string `json:"Display"`
}

// Counts structure
type Counts struct {
	Bedroom   int `json:"Bedroom"`
	Bathroom  int `json:"Bathroom"`
	Occupancy int `json:"Occupancy"`
}

// Geo info structure
type GeoInfo struct {
	Categories  []Categories `json:"Categories"`
	City        string       `json:"City"`
	Country     string       `json:"Country"`
	CountryCode string       `json:"CountryCode"`
	Display     string       `json:"Display"`
	LocationID  string       `json:"LocationID"`
	Lat         string       `json:"Lat"`
	Lng         string       `json:"Lng"`
	Slug        string       `json:"Slug"`
}

// Property structure
type Property struct {
	Amenities     map[string]string `json:"Amenities"`
	Counts        Counts            `json:"Counts"`
	FeatureImage  string            `json:"FeatureImage"`
	IsPetFriendly bool              `json:"IsPetFriendly"`
	MinStay       int               `json:"MinStay"`
	PropertyName  string            `json:"PropertyName"`
	PropertySlug  string            `json:"PropertySlug"`
	PropertyType  string            `json:"PropertyType"`
	RoomSize      float64           `json:"RoomSize"`
}

// Partner structure
type Partner struct {
	ID           string   `json:"ID"`
	OwnerID      string   `json:"OwnerID"`
	Archived     []string `json:"Archived"`
	PropertyType string   `json:"PropertyType"`
	URL          string   `json:"URL"`
}

// ===== Property Response Structure =====//
type PropertyResponseStruct struct {
	ID        string   `json:"ID"`
	Feed      int      `json:"Feed"`
	Published bool     `json:"Published"`
	GeoInfo   GeoInfo  `json:"GeoInfo"`
	Property  Property `json:"Property"`
	Partner   Partner  `json:"Partner"`
}

// Longitude and Latitude struct
type LonLat struct {
	Coordinates []float64 `json:"coordinates"`
}

// ===== Property Request Structure =====//
type PropertyRequestStruct struct {
	Id                   string          `json:"id"`
	Feed                 int             `json:"feed"`
	Published            bool            `json:"published"`
	Categories           string          `json:"categories"` //GeoInfo
	City                 string          `json:"city"`
	Country              string          `json:"country"`
	CountryCode          string          `json:"country_code"`
	Display              string          `json:"display"`
	LocationId           string          `json:"location_id"`
	LonLat               LonLat          `json:"lonlat"`
	AmenityCategories    []string        `json:"amenity_categories"` // Property
	BathroomCount        int             `json:"bathroom_count"`
	BedroomCount         int             `json:"bedroom_count"`
	OccupancyCount       int             `json:"occupancy"`
	FeatureImage         string          `json:"feature_image"`
	PropertyFlags        map[string]bool `json:"property_flags"`
	MinStay              int             `json:"min_stay"`
	PropertyName         string          `json:"property_name"`
	PropertySlug         string          `json:"property_slug"`
	PropertyType         string          `json:"property_type"`
	RoomSize             float64         `json:"room_size_sqft"`
	FeedProviderId       string          `json:"feed_provider_id"` // Partner
	OwnerId              string          `json:"owner_id"`
	Archived             []string        `json:"archived"`
	PropertyTypeCategory string          `json:"property_type_category"`
	FeedProviderUrl      string          `json:"feed_provider_url"`
}
