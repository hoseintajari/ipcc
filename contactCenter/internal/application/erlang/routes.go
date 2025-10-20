package erlang

import (
	"company/ipcc/aecbase/access"
	"company/ipcc/aecbase/middleware"
	"company/ipcc/contactCenter/config"

	"github.com/labstack/echo/v4"
)

// Routes :
func Routes(gp *echo.Group) {

	erlang := gp.Group("/callcenter/erlang/report", middleware.CheckPermissionByCasbin(config.Get().TranslateIsDisable, access.IPCC.ErlangReportRole))

	erlang.POST("/service-level", serviceLevelHandler)
	erlang.POST("/agent-count", agentCountHandler)
	erlang.POST("", reportHandler)
}
