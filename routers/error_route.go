package routers

import (
	"property-listing-api/controllers"

	beego "github.com/beego/beego/v2/server/web"
)

func init() {
	// global error controller
	beego.ErrorController(&controllers.ErrorController{})
}
