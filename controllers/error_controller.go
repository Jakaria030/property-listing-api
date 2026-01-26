package controllers

import (
	"net/http"
	"property-listing-api/models"
	"property-listing-api/utils"

	beego "github.com/beego/beego/v2/server/web"
)

type ErrorController struct {
	beego.Controller
}

func (c *ErrorController) Error404() {
	utils.JSONResponse(&c.Controller, http.StatusNotFound, models.APIResponse{StatusCode: http.StatusNotFound, Message: "Route not found", Success: false})
}

func (c *ErrorController) Error500() {
	utils.JSONResponse(&c.Controller, http.StatusInternalServerError, models.APIResponse{StatusCode: http.StatusInternalServerError, Message: "Internal server error", Success: false})
}
