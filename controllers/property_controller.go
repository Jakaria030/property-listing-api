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
		utils.JSONResponse(&c.Controller, http.StatusBadRequest, models.APIResponse{StatusCode: http.StatusBadRequest, Message: "Location parameter is required", Data: nil})
		return
	}

	// check items query parameter is true or not
	items, itemErr := c.GetBool("items")
	if itemErr != nil || items != true {
		utils.JSONResponse(&c.Controller, http.StatusBadRequest, models.APIResponse{StatusCode: http.StatusBadRequest, Message: "Items query parameter is required and must be true", Data: nil})
		return
	}

	// call PropertyIDs function
	ids, err := services.PropertyIDs(location)
	if err != nil {
		utils.JSONResponse(&c.Controller, err.StatusCode, models.APIResponse{StatusCode: err.StatusCode, Message: err.Err.Error(), Data: nil})
		return
	}

	if len(ids) == 0 {
		utils.JSONResponse(&c.Controller, http.StatusOK, models.APIResponse{StatusCode: http.StatusOK, Message: fmt.Sprintf("No data found for the location: %s", location), Data: nil})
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
		StatusCode: http.StatusOK,
		Message:    "Data fetched successfully",
		Data:       formatResponseData,
	})
}
