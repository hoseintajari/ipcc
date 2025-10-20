package batchcall

import (
	"company/ipcc/aecbase/access"
	"company/ipcc/aecbase/middleware"
	"company/ipcc/contactCenter/config"

	"github.com/labstack/echo/v4"
)

// Routes : batch call routes
func Routes(gp *echo.Group) {
	batchCall := gp.Group("/callcenter/batchcall")
	batchCall.POST("/upsert", upsert, middleware.CheckPermissionByCasbin(!config.Get().TranslateIsDisable, access.IPCC.BatchCallRole))
	batchCall.GET("/list", list, middleware.LoginRequired(!config.Get().TranslateIsDisable))
	batchCall.GET("/load", load, middleware.CheckPermissionByCasbin(!config.Get().TranslateIsDisable, access.IPCC.BatchCallRole))
	batchCall.DELETE("/delete", remove, middleware.CheckPermissionByCasbin(!config.Get().TranslateIsDisable, access.IPCC.BatchCallRole))
}
