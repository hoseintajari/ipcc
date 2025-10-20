package user

import (
	"company/ipcc/AAA/config"
	"company/ipcc/aecbase/access"
	"company/ipcc/aecbase/middleware"

	"github.com/labstack/echo/v4"
)

// Routes registers the user routes to the provided echo.Group.
func Routes(gp *echo.Group) {
	user := gp.Group("/user", middleware.LoginRequired(!config.Get().TranslateIsDisable))
	user.POST("/create", createUser, middleware.CheckPermissionByCasbin(!config.Get().TranslateIsDisable, access.IPCC.UserManagementRole))
	user.PUT("/update", updateUser, middleware.CheckPermissionByCasbin(!config.Get().TranslateIsDisable, access.IPCC.UserManagementRole))
	user.GET("/list", userList, middleware.LoginRequired(!config.Get().TranslateIsDisable))
	user.GET("/load", loadByID, middleware.CheckPermissionByCasbin(!config.Get().TranslateIsDisable, access.IPCC.UserManagementRole))
	user.GET("/info", userInfo)
	user.DELETE("/delete", deleteUser, middleware.CheckPermissionByCasbin(!config.Get().TranslateIsDisable, access.IPCC.UserManagementRole))
	user.PUT("/change-password", changePasswordByAdmin, middleware.CheckPermissionByCasbin(!config.Get().TranslateIsDisable, access.IPCC.UserManagementRole))
	user.PUT("/toggle-screen-record", toggleIsScreenRecord, middleware.CheckPermissionByCasbin(!config.Get().TranslateIsDisable, access.IPCC.UserManagementRole))
	user.PUT("/change/password", userChangePassword, middleware.LoginRequired(!config.Get().TranslateIsDisable))

	auth := gp.Group("/auth")
	auth.POST("/login", login)
	auth.GET("/logout", logout, middleware.LoginRequired(!config.Get().TranslateIsDisable))
	auth.GET("/refresh", refreshToken, middleware.NotLoginRequired(!config.Get().TranslateIsDisable))

}
