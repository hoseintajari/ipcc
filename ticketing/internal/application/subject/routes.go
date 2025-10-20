package subject

import (
	"company/ipcc/aecbase/access"
	"company/ipcc/aecbase/middleware"
	"company/ipcc/ticketing/config"

	"github.com/labstack/echo/v4"
)

// Routes registers the subject routes to the provided echo.Group.
// It creates a sub-group under the given group for handling subject-related endpoints.
func Routes(gp *echo.Group) {
	subject := gp.Group("/subject", middleware.LoginRequired(!config.Get().TranslateIsDisable))
	subject.POST("/l1", saveL1, middleware.CheckPermissionByCasbin(!config.Get().TranslateIsDisable, access.IPCC.SubjectManagementRole))
	subject.POST("/l2", saveL2, middleware.CheckPermissionByCasbin(!config.Get().TranslateIsDisable, access.IPCC.SubjectManagementRole))
	subject.POST("/l3", saveL3, middleware.CheckPermissionByCasbin(!config.Get().TranslateIsDisable, access.IPCC.SubjectManagementRole))
	subject.DELETE("/l1", removeL1, middleware.CheckPermissionByCasbin(!config.Get().TranslateIsDisable, access.IPCC.SubjectManagementRole))
	subject.DELETE("/l2", removeL2, middleware.CheckPermissionByCasbin(!config.Get().TranslateIsDisable, access.IPCC.SubjectManagementRole))
	subject.DELETE("/l3", removeL3, middleware.CheckPermissionByCasbin(!config.Get().TranslateIsDisable, access.IPCC.SubjectManagementRole))
	subject.GET("/load", loadAllSubject)
}
