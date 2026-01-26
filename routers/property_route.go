package routers

import (
	"property-listing-api/controllers"
	"property-listing-api/middlewares"

	beego "github.com/beego/beego/v2/server/web"
)

func init() {
	apiV1 := beego.NewNamespace("/api/v1/properties",
		// middleware
		beego.NSBefore(middlewares.VerifyToken),

		// routes
		beego.NSRouter("/:location", &controllers.PropertyController{}, "get:GetAllProperties"),
	)

	beego.AddNamespace(apiV1)
}
