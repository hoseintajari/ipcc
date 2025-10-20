package formmaker

import (
	"company/ipcc/aecbase/access"
	"company/ipcc/aecbase/middleware"
	"company/ipcc/ticketing/config"

	"github.com/labstack/echo/v4"
)

// Routes :
func Routes(gp *echo.Group) {
	blanlForm := gp.Group("/blankform", middleware.LoginRequired(!config.Get().TranslateIsDisable))
	blanlForm.POST("/save", saveBlankForm, middleware.CheckPermissionByCasbin(!config.Get().TranslateIsDisable, access.IPCC.FormMakerManagementRole))
	blanlForm.POST("/update", updateBlankForm, middleware.CheckPermissionByCasbin(!config.Get().TranslateIsDisable, access.IPCC.FormMakerManagementRole))
	blanlForm.DELETE("/remove", removeBlankForm, middleware.CheckPermissionByCasbin(!config.Get().TranslateIsDisable, access.IPCC.FormMakerManagementRole))
	blanlForm.GET("/load", loadBlankFormByID, middleware.CheckPermissionByCasbin(!config.Get().TranslateIsDisable, access.IPCC.FormMakerManagementRole))
	blanlForm.GET("/list", loadBlankForm)

	formResult := gp.Group("/formresult", middleware.LoginRequired(!config.Get().TranslateIsDisable))
	formResult.POST("/save", saveFormResult)
	formResult.DELETE("/remove", removeFormResult, middleware.CheckPermissionByCasbin(!config.Get().TranslateIsDisable, access.IPCC.FormResultReportRole))
	formResult.GET("/load", loadFormResultByID)
	formResult.GET("/list", loadFormResults, middleware.CheckPermissionByCasbin(!config.Get().TranslateIsDisable, access.IPCC.FormResultReportRole))

}
