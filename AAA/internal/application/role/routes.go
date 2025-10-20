package role

import (
	"company/ipcc/AAA/config"
	"company/ipcc/aecbase/access"
	"company/ipcc/aecbase/middleware"

	"github.com/labstack/echo/v4"
)

// Routes : Role routes
func Routes(gp *echo.Group) {
	permission := gp.Group("/permission", middleware.CheckPermissionByCasbin(!config.Get().TranslateIsDisable, access.IPCC.RoleManagementRole))
	role := gp.Group("/role")

	permission.GET("/list", listPermission)
	permission.GET("/action/list", listAction)

	role.POST("/upsert", upsert, middleware.CheckPermissionByCasbin(!config.Get().TranslateIsDisable, access.IPCC.RoleManagementRole))
	role.GET("/list", list, middleware.CheckPermissionByCasbin(!config.Get().TranslateIsDisable, access.IPCC.RoleManagementRole, access.IPCC.UserManagementRole))
	role.GET("/load", load, middleware.CheckPermissionByCasbin(!config.Get().TranslateIsDisable, access.IPCC.RoleManagementRole))
	role.DELETE("/delete", delete, middleware.CheckPermissionByCasbin(!config.Get().TranslateIsDisable, access.IPCC.RoleManagementRole))
	role.GET("/assignee/user", assigneeUser, middleware.CheckPermissionByCasbin(!config.Get().TranslateIsDisable, access.IPCC.RoleManagementRole))
	role.DELETE("/unassignee/user", unAssigneeUser, middleware.CheckPermissionByCasbin(!config.Get().TranslateIsDisable, access.IPCC.RoleManagementRole))
	role.GET("/user/available/roles", availableUserRoles, middleware.CheckPermissionByCasbin(!config.Get().TranslateIsDisable, access.IPCC.RoleManagementRole))
}
