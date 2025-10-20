package longpolling

import (
	"company/ipcc/aecbase/middleware"
	"company/ipcc/contactCenter/config"

	"github.com/labstack/echo/v4"
)

func Routes(gp *echo.Group) {
	longpollingRoutes := gp.Group("/callcenter/longpolling", middleware.LoginRequired(!config.Get().TranslateIsDisable))
	longpollingRoutes.GET("/get", longPollingHandler, middleware.UserHasRefreshToken(!config.Get().TranslateIsDisable))

}
