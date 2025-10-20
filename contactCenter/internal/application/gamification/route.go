package gamification

import (
	"company/ipcc/aecbase/access"
	"company/ipcc/aecbase/middleware"
	"company/ipcc/contactCenter/config"

	"github.com/labstack/echo/v4"
)

// Routes : gamification routes
func Routes(gp *echo.Group) {
	gam := gp.Group("/callcenter/gamification")

	gam.GET("", gamificationHandler, middleware.CheckPermissionByCasbin(!config.Get().TranslateIsDisable, access.IPCC.CallCenterAgentRole))
}
