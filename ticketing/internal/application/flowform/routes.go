package flowform

import (
	"company/ipcc/aecbase/access"
	"company/ipcc/aecbase/middleware"
	"company/ipcc/ticketing/config"

	"github.com/labstack/echo/v4"
)

// Routes : routes of flow form
func Routes(gp *echo.Group) {
	flow := gp.Group("/flowform", middleware.CheckPermissionByCasbin(!config.Get().TranslateIsDisable, access.IPCC.FlowFormRole))
	flow.POST("/upsert", upsertFlow)
	flow.GET("/list", listFlow)
	flow.DELETE("/delete", deleteFlow)

}
