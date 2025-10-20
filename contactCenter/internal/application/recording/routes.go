package recording

import (
	"company/ipcc/aecbase/access"
	"company/ipcc/aecbase/middleware"
	"company/ipcc/contactCenter/config"

	"github.com/labstack/echo/v4"
)

// Routes routes of recording
func Routes(gp *echo.Group) {
	rec := gp.Group("/callcenter/recording", middleware.CheckPermissionByCasbin(!config.Get().TranslateIsDisable, access.IPCC.RecordingManagementRole))
	rec.POST("/insert", insert)
	rec.PUT("/update", update)
	rec.GET("/list", list)
	rec.GET("/load", get)
	rec.DELETE("/remove", delete)

}
