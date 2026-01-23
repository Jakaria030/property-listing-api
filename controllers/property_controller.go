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
	location := c.Ctx.Input.Param(":location")

	resp, err := services.PropertyIDs(location)

	if err != nil {
		utils.JSONResponse(&c.Controller, err.StatusCode, models.APIResponse{StatusCode: err.StatusCode, Message: err.Err.Error(), Data: nil})
		return
	}

	utils.JSONResponse(&c.Controller, http.StatusOK, models.APIResponse{StatusCode: http.StatusOK, Message: "Data fetched successfully", Data: resp})
}
