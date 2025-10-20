package extension

import (
	"company/ipcc/aecbase/access"
	"company/ipcc/aecbase/middleware"
	"company/ipcc/contactCenter/config"

	"github.com/labstack/echo/v4"
)

// Routes :
func Routes(gp *echo.Group) {
	reason := gp.Group("/callcenter/reason")
	extension := gp.Group("/callcenter/extension")
	extension.GET("/load", get, middleware.CheckPermissionByCasbin(!config.Get().TranslateIsDisable, access.IPCC.ExtensionManagementRole))
	extension.POST("/upsert", upsert, middleware.CheckPermissionByCasbin(!config.Get().TranslateIsDisable, access.IPCC.ExtensionManagementRole))
	extension.GET("/list", list, middleware.CheckPermissionByCasbin(!config.Get().TranslateIsDisable, access.IPCC.ExtensionManagementRole, access.IPCC.UserManagementRole))
	extension.PUT("/toggle-status", toggleStatus, middleware.CheckPermissionByCasbin(!config.Get().TranslateIsDisable, access.IPCC.ExtensionManagementRole))
	extension.DELETE("/remove", delete, middleware.CheckPermissionByCasbin(!config.Get().TranslateIsDisable, access.IPCC.ExtensionManagementRole))
	extension.POST("/insert-by-excel", insertManyExtension, middleware.CheckPermissionByCasbin(!config.Get().TranslateIsDisable, access.IPCC.ExtensionManagementRole))
	extension.POST("/busy-by-admin", doBusyByAdminHandler, middleware.CheckPermissionByCasbin(!config.Get().TranslateIsDisable, access.IPCC.UserManagementRole))
	extension.POST("/busy", doBusy, middleware.CheckPermissionByCasbin(!config.Get().TranslateIsDisable, access.IPCC.CallCenterAgentRole))
	extension.PUT("/idle", idle, middleware.CheckPermissionByCasbin(!config.Get().TranslateIsDisable, access.IPCC.CallCenterAgentRole))
	extension.PUT("/idle-by-admin", idleByAdminHandler, middleware.CheckPermissionByCasbin(!config.Get().TranslateIsDisable, access.IPCC.UserManagementRole))
	extension.GET("/last-status", userLastStatus, middleware.CheckPermissionByCasbin(!config.Get().TranslateIsDisable, access.IPCC.CallCenterAgentRole))
	extension.GET("/leaving-time", userLeavingTime, middleware.CheckPermissionByCasbin(!config.Get().TranslateIsDisable, access.IPCC.CallCenterAgentRole))
	extension.GET("/working-duration", userWorkingDurationHandler, middleware.CheckPermissionByCasbin(!config.Get().TranslateIsDisable, access.IPCC.CallCenterAgentRole))

	reason.POST("/upsert", upsertReason, middleware.CheckPermissionByCasbin(!config.Get().TranslateIsDisable, access.IPCC.ReasonManagementRole))
	reason.GET("/list", listReason, middleware.LoginRequired(!config.Get().TranslateIsDisable))
	reason.GET("/load", loadReason, middleware.CheckPermissionByCasbin(!config.Get().TranslateIsDisable, access.IPCC.ReasonManagementRole))
	reason.DELETE("/remove", removeReason, middleware.CheckPermissionByCasbin(!config.Get().TranslateIsDisable, access.IPCC.ReasonManagementRole))
}
