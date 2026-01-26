package controllers

import (
	"fmt"
	"net/http"
	"property-listing-api/models"
	"property-listing-api/services"
	"property-listing-api/utils"
	"sync"

	beego "github.com/beego/beego/v2/server/web"
)

type PropertyController struct {
	beego.Controller
}

func (c *PropertyController) GetAllProperties() {
	// grab location and check exist
	location := c.Ctx.Input.Param(":location")
	if location == "" {
		utils.JSONResponse(&c.Controller, http.StatusBadRequest, models.APIResponse{Success: false, Message: "Location parameter is required", StatusCode: http.StatusBadRequest})
		return
	}

	// check items query parameter is true or not
	items, itemErr := c.GetBool("items")
	if itemErr != nil || items != true {
		utils.JSONResponse(&c.Controller, http.StatusBadRequest, models.APIResponse{Success: false, Message: "Items query parameter is required and must be true", StatusCode: http.StatusBadRequest})
		return
	}

	// call PropertyIDs function
	ids, err := services.PropertyIDs(location)
	if err != nil {
		utils.JSONResponse(&c.Controller, err.StatusCode, models.APIResponse{Success: false, Message: err.Err.Error(), StatusCode: err.StatusCode})
		return
	}

	if len(ids) == 0 {
		utils.JSONResponse(&c.Controller, http.StatusOK, models.APIResponse{Success: true, Message: fmt.Sprintf("No data found for the location: %s", location), StatusCode: http.StatusOK, Data: ids})
		return
	}

	// conrurrent property fetch api call
	requestedProperties := make([]models.PropertyRequestStruct, len(ids))
	var wg sync.WaitGroup

	for index, id := range ids {
		wg.Add(1)

		go func(id string) {
			defer wg.Done()

			property, err := services.Property(id)

			if err != nil {
				requestedProperties[index] = models.PropertyRequestStruct{Id: id}
			} else {
				requestedProperties[index] = property
			}

		}(id)
	}

	wg.Wait()

	// data format for response
	formatResponseData := utils.FormatPropertyData(requestedProperties)

	// send json response to the client
	utils.JSONResponse(&c.Controller, http.StatusOK, models.APIResponse{
		Success:    true,
		Message:    "Data fetched successfully",
		StatusCode: http.StatusOK,
		Data:       formatResponseData,
	})
}
