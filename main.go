package main

import (
	_ "property-listing-api/routers"

	beego "github.com/beego/beego/v2/server/web"
)

// GO main function - entry point
func main() {
	beego.Run()
}
