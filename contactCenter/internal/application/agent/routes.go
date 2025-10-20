package agent

import (
	"company/ipcc/aecbase/access"
	"company/ipcc/aecbase/middleware"
	"company/ipcc/contactCenter/config"

	"github.com/labstack/echo/v4"
)

// Routes :
func Routes(gp *echo.Group) {
	agentHandlers := gp.Group("/callcenter/agent")
	agentGroupHandlers := gp.Group("/callcenter/agent-group")

	agentHandlers.POST("/upsert", upsert, middleware.CheckPermissionByCasbin(!config.Get().TranslateIsDisable, access.IPCC.AgentManagementRole))
	agentHandlers.GET("/list", listHandler, middleware.CheckPermissionByCasbin(!config.Get().TranslateIsDisable, access.IPCC.AgentManagementRole, access.IPCC.QueueManagementRole))
	agentHandlers.GET("/load", loadHandler, middleware.CheckPermissionByCasbin(!config.Get().TranslateIsDisable, access.IPCC.AgentManagementRole))
	agentHandlers.DELETE("/delete", deleteHandler, middleware.CheckPermissionByCasbin(!config.Get().TranslateIsDisable, access.IPCC.AgentManagementRole))
	agentHandlers.POST("/insert-by-excel", insertByExcelHandler, middleware.CheckPermissionByCasbin(!config.Get().TranslateIsDisable, access.IPCC.AgentManagementRole))
	agentHandlers.GET("/last-call", agentLastCallHandler, middleware.CheckPermissionByCasbin(!config.Get().TranslateIsDisable, access.IPCC.CallCenterAgentRole))

	agentGroupHandlers.POST("/upsert", upsertAgentGroup, middleware.CheckPermissionByCasbin(!config.Get().TranslateIsDisable, access.IPCC.AgentGroupManagementRole))
	agentGroupHandlers.GET("/list", listAgentGroup, middleware.LoginRequired(!config.Get().TranslateIsDisable))
	agentGroupHandlers.GET("/load", loadAgentGroup, middleware.CheckPermissionByCasbin(!config.Get().TranslateIsDisable, access.IPCC.AgentGroupManagementRole))
	agentGroupHandlers.DELETE("/remove", removeAgentGroup, middleware.CheckPermissionByCasbin(!config.Get().TranslateIsDisable, access.IPCC.AgentGroupManagementRole))

}
