package utils

import (
	"encoding/json"
	"fmt"
	"property-listing-api/models"
)

// format property data to send response
func FormatPropertyData(items []models.PropertyRequestStruct) []models.PropertyResponseStruct {
	var formattedData []models.PropertyResponseStruct

	for _, item := range items {
		categories := convertStringToJSON(item.Categories)

		// Formatting PropertyResponseStruct
		propertyResponse := models.PropertyResponseStruct{
			ID:        item.Id,
			Feed:      item.Feed,
			Published: item.Published,
			GeoInfo: models.GeoInfo{
				Categories:  categories,
				City:        item.City,
				Country:     item.Country,
				CountryCode: item.CountryCode,
				Display:     item.Display,
				LocationID:  item.LocationId,
				Lat:         fmt.Sprintf("%f", item.LonLat.Coordinates[0]),
				Lng:         fmt.Sprintf("%f", item.LonLat.Coordinates[1]),
				Slug:        categories[len(categories)-1].Slug,
			},
			Property: models.Property{
				Amenities: map[string]string{}, // You may need to map AmenityCategories to map if needed
				Counts: models.Counts{
					Bedroom:   item.BedroomCount,
					Bathroom:  item.BathroomCount,
					Occupancy: item.OccupancyCount,
				},
				FeatureImage:  item.FeatureImage,
				IsPetFriendly: item.PropertyFlags["is_pet_friendly"],
				MinStay:       item.MinStay,
				PropertyName:  item.PropertyName,
				PropertySlug:  item.PropertySlug,
				PropertyType:  item.PropertyType,
				RoomSize:      item.RoomSize,
			},
			Partner: models.Partner{
				ID:           item.FeedProviderId,
				OwnerID:      item.OwnerId,
				Archived:     item.Archived,
				PropertyType: item.PropertyTypeCategory,
				URL:          item.FeedProviderUrl,
			},
		}

		// Append to the result slice
		formattedData = append(formattedData, propertyResponse)
	}

	// Return the formatted data
	return formattedData
}

func convertStringToJSON(str string) []models.Categories {
	var categories []models.Categories

	if err := json.Unmarshal([]byte(str), &categories); err != nil {
		return []models.Categories{}
	}

	return categories
}
