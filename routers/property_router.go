package routers

import (
	"property-listing-api/controllers"

	beego "github.com/beego/beego/v2/server/web"
)

func init() {
	apiV1 := beego.NewNamespace("/api/v1", 
		beego.NSRouter("/properties/:location", &controllers.PropertyController{}, "get:GetAllProperties"),
	)

	beego.AddNamespace(apiV1)
}