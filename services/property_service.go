package services

import (
	"encoding/json"
	"fmt"
	"property-listing-api/models"
	"property-listing-api/utils"

	"github.com/beego/beego/v2/client/httplib"
	beego "github.com/beego/beego/v2/server/web"
)

// Fetch property details by id
func Properties(id string) (models.PropertyRequestStruct, *utils.APIError) {
	// base api url get from app config
	api, err := beego.AppConfig.String("api")
	if err != nil {
		return models.PropertyRequestStruct{}, utils.NewAPIError(500, "Invalid API configuration")
	}

	// fetch property details by its id
	fetchURL := fmt.Sprintf("%s/%s", api, id)
	req := httplib.Get(fetchURL)
	respStr, err := req.String()

	if err != nil {
		return models.PropertyRequestStruct{}, utils.NewAPIError(502, "Failed to fetch data from API")
	}

	// parse json response into the Property Request Strucutre
	var property models.PropertyRequestStruct
	if err := json.Unmarshal([]byte(respStr), &property); err != nil {
		return models.PropertyRequestStruct{}, utils.NewAPIError(500, "Failed to parse API response")
	}

	// Return the property struct
	return property, nil
}
