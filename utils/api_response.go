package utils

import (
	"property-listing-api/models"

	beego "github.com/beego/beego/v2/server/web"
)

// API success and error response send to the client
func JSONResponse(c *beego.Controller, statusCode int, resp models.APIResponse) {
	c.Ctx.Output.SetStatus(statusCode)
	c.Data["json"] = resp
	c.ServeJSON()
}
