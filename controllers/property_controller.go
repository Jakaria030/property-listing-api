package controllers

import (
	"net/http"
	"property-listing-api/models"
	"property-listing-api/services"
	"property-listing-api/utils"

	beego "github.com/beego/beego/v2/server/web"
)

type PropertyController struct {
	beego.Controller
}

func (c *PropertyController) GetAllProperties() {
	// grab location and check exist
	location := c.Ctx.Input.Param(":location")
	if location == "" {
		utils.JSONResponse(&c.Controller, 400, models.APIResponse{StatusCode: 400, Message: "Location parameter is required", Data: nil})
		return
	}

	// check items query parameter is true or not
	items, itemErr := c.GetBool("items")
	if itemErr != nil || items != true {
		utils.JSONResponse(&c.Controller, 400, models.APIResponse{StatusCode: 400, Message: "Items query parameter is required and must be true", Data: nil})
		return
	}

	// call PropertyIDs function
	ids, err := services.PropertyIDs(location)
	if err != nil {
		utils.JSONResponse(&c.Controller, err.StatusCode, models.APIResponse{StatusCode: err.StatusCode, Message: err.Err.Error(), Data: nil})
		return
	}

	// call Properties function by id and store detail in
	var requestedProperties []models.PropertyRequestStruct
	for _, id := range ids {
		property, err := services.Properties(id)

		if err != nil {
			requestedProperties = append(requestedProperties, models.PropertyRequestStruct{Id: id})
		} else {
			requestedProperties = append(requestedProperties, property)
		}
	}

	// data format for response
	formatResponseData := utils.FormatPropertyData(requestedProperties)

	// send json response to the client
	utils.JSONResponse(&c.Controller, http.StatusOK, models.APIResponse{
		StatusCode: http.StatusOK,
		Message:    "Data fetched successfully",
		Data:       formatResponseData,
	})
}
