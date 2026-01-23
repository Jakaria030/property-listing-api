package controllers

import (
	"net/http"
	"property-listing-api/services"

	beego "github.com/beego/beego/v2/server/web"
)

type PropertyController struct {
	beego.Controller
}

func (c *PropertyController) GetAllProperties() {
	location := c.Ctx.Input.Param(":location")

	resp, err := services.PropertyIDs(location)

	if err != nil {
		c.Ctx.Output.SetStatus(err.StatusCode)
		c.Data["json"] = map[string]interface{}{
			"statusCode": err.StatusCode,
			"message":    err.Err.Error(),
		}
		c.ServeJSON()
		return
	}

	c.Ctx.Output.SetStatus(http.StatusOK)
	c.Data["json"] = map[string]interface{}{
		"statusCode": http.StatusOK,
		"message":    "Data fetched successfully",
		"data":       resp,
	}
	c.ServeJSON()
}
