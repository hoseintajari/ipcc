package core

import (
	"company/ipcc/aecbase/access"
	"company/ipcc/aecbase/middleware"
	"company/ipcc/contactCenter/config"

	"github.com/labstack/echo/v4"
)

// Routes :
func Routes(ep *echo.Group) {
	gp := ep.Group("/callcenter")

	dashboard := gp.Group("/dashboard", middleware.CheckPermissionByCasbin(!config.Get().TranslateIsDisable, access.IPCC.CallCenterDashboardRole))
	dashboard.GET("/queue-info", queueInfo)
	dashboard.GET("/member-info", memberInfo)
	dashboard.GET("/agent-info", agentInfo)
	dashboard.GET("/avg-graph", averageGraph)
	dashboard.GET("/call-count", getCallCount)
	dashboard.GET("/kpi", callcenterKPI)

	gp.GET("/voice", voiceInfo, middleware.CheckPermissionByCasbin(!config.Get().TranslateIsDisable, access.IPCC.CallCenterVoiceReportRole))
	gp.GET("/queue/list", queueList, middleware.LoginRequired(!config.Get().TranslateIsDisable))
	gp.GET("/agent/drop", agentDrop, middleware.CheckPermissionByCasbin(!config.Get().TranslateIsDisable, access.IPCC.EavesdropRole))
	gp.GET("/hangup-call", hangupCallHandler, middleware.CheckPermissionByCasbin(!config.Get().TranslateIsDisable, access.IPCC.HangupCallRole))

}
