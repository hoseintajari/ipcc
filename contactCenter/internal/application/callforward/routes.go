package callforward

import (
	"company/ipcc/aecbase/access"
	"company/ipcc/aecbase/middleware"
	"company/ipcc/contactCenter/config"

	"github.com/labstack/echo/v4"
)

// Routes :
func Routes(gp *echo.Group) {
	c := gp.Group("/callcenter/callforward")

	c.POST("/upsert", upsert, middleware.CheckPermissionByCasbin(!config.Get().TranslateIsDisable, access.IPCC.CallForwardManagementRole))
	c.GET("/load", load, middleware.CheckPermissionByCasbin(!config.Get().TranslateIsDisable, access.IPCC.CallForwardManagementRole))
	c.GET("/list", list, middleware.CheckPermissionByCasbin(!config.Get().TranslateIsDisable, access.IPCC.CallForwardManagementRole))
	c.DELETE("/delete", remove, middleware.CheckPermissionByCasbin(!config.Get().TranslateIsDisable, access.IPCC.CallForwardManagementRole))
	c.GET("/transfer", transfer, middleware.CheckPermissionByCasbin(!config.Get().TranslateIsDisable, access.IPCC.CallCenterAgentRole))
}
