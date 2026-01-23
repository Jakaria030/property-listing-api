package services

import (
	"encoding/json"
	"fmt"
	"property-listing-api/utils"

	"github.com/beego/beego/v2/client/httplib"
	beego "github.com/beego/beego/v2/server/web"
)

// Fetch all property ids by colon seperated location
func PropertyIDs(location string) ([]string, *utils.APIError) {
	// base api url get from app config
	api, err := beego.AppConfig.String("api")

	if err != nil {
		return nil, utils.NewAPIError(500, "Invalid API configuration")
	}

	// fetch ids
	fetchURL := fmt.Sprintf("%s/%s", api, location)
	req := httplib.Get(fetchURL)
	respStr, err := req.String()

	if err != nil {
		return nil, utils.NewAPIError(502, "Failed to fetch data from API")
	}

	// convert in json
	var ids []string
	if err := json.Unmarshal([]byte(respStr), &ids); err != nil {
		return nil, utils.NewAPIError(500, "Failed to parse API response")
	}

	// if data is not found
	if len(ids) == 0 {
		ids = []string{}
	}

	return ids, nil
}
