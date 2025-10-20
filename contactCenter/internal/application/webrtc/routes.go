package webrtc

import (
	"company/ipcc/aecbase/access"
	"company/ipcc/aecbase/middleware"
	"company/ipcc/contactCenter/config"

	"github.com/labstack/echo/v4"
)

// Routes :
func Routes(ep *echo.Group) {

	gp := ep.Group("/callcenter/webrtc")
	gp.GET("", webRtc, middleware.CheckPermissionByCasbin(!config.Get().TranslateIsDisable, access.IPCC.CallCenterAgentRole))
	gp.GET("/serial-number", serialNumber, middleware.CheckPermissionByCasbin(!config.Get().TranslateIsDisable, access.IPCC.CallCenterAgentRole))
	gp.GET("/hold", holdCall, middleware.CheckPermissionByCasbin(!config.Get().TranslateIsDisable, access.IPCC.CallCenterAgentRole))
	gp.GET("/transfer-out", transferOut, middleware.CheckPermissionByCasbin(!config.Get().TranslateIsDisable, access.IPCC.CallCenterAgentRole))

}
