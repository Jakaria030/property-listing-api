package controllers

import (
	"property-listing-api/models"
	"property-listing-api/utils"

	beego "github.com/beego/beego/v2/server/web"
)

type ErrorController struct {
	beego.Controller
}

func (c *ErrorController) Error404() {
	utils.JSONResponse(&c.Controller, 404, models.APIResponse{StatusCode: 404, Message: "Route not found", Data: nil})
}

func (c *ErrorController) Error500() {
	utils.JSONResponse(&c.Controller, 500, models.APIResponse{StatusCode: 500, Message: "Internal server error", Data: nil})
}
