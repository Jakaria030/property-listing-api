package main

import (
	"net/http"
	_ "property-listing-api/routers"

	beego "github.com/beego/beego/v2/server/web"
	"github.com/beego/beego/v2/server/web/context"
)

// GO main function - entry point
func main() {
	beego.Get("/", func(c *context.Context) {
		c.Output.SetStatus(http.StatusOK)
		c.Output.JSON(map[string]interface{}{
			"statusCode": http.StatusOK,
			"message":    "Welcome to Property Listing API",
		}, false, false)
	})

	beego.Run()
}
