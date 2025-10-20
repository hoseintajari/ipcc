package agentstate

import (
	"company/ipcc/aecbase/access"
	"company/ipcc/aecbase/middleware"
	"company/ipcc/contactCenter/config"

	"github.com/labstack/echo/v4"
)

// Routes :
func Routes(gp *echo.Group) {
	state := gp.Group("/callcenter/agent-state")
	state.PUT("/toggle", toggleSate, middleware.CheckPermissionByCasbin(!config.Get().TranslateIsDisable, access.IPCC.CallCenterAgentRole))
	state.PUT("/logout-from-queue", logoutFromQueue, middleware.CheckPermissionByCasbin(!config.Get().TranslateIsDisable, access.IPCC.CallCenterLogoutFromQueueRole))
}
