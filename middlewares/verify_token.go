package middlewares

import (
	"net/http"

	beego "github.com/beego/beego/v2/server/web"
	"github.com/beego/beego/v2/server/web/context"
)

func VerifyToken(c *context.Context) {
	apiKey, _ := beego.AppConfig.String("x-api-key")
	xApiKey := c.Input.Header("x-api-key")

	if xApiKey == "" || xApiKey != apiKey {
		c.Output.SetStatus(http.StatusUnauthorized)
		c.Output.JSON(map[string]interface{}{
			"success": false,
			"message":    "Unauthorized: invalid API key",
			"statusCode": http.StatusUnauthorized,
		}, false, false)
	}
}
