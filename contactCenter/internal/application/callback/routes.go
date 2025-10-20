package callback

import (
	"company/ipcc/aecbase/access"
	"company/ipcc/aecbase/middleware"
	"company/ipcc/contactCenter/config"

	"github.com/labstack/echo/v4"
)

// Routes : callback routes
func Routes(gp *echo.Group) {
	callbackGP := gp.Group("/callcenter/callback", middleware.CheckPermissionByCasbin(!config.Get().TranslateIsDisable, access.IPCC.CallbackRole))

	callbackGP.POST("/setting/upsert", upsert)
	callbackGP.GET("/setting/load", load)
}
