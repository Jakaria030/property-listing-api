package controllers

import (
	"fmt"

	beego "github.com/beego/beego/v2/server/web"
)

type PropertyController struct {
	beego.Controller
}

func (c *PropertyController) GetAllProperties() {
	location := c.Ctx.Input.Param(":location")

	fmt.Println(location)
}
