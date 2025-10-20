package download

import (
	"company/ipcc/aecbase/middleware"
	"company/ipcc/contactCenter/config"

	"github.com/labstack/echo/v4"
)

// Routes :
func Routes(gp *echo.Group) {
	gp.GET("/play", playVoice, middleware.LoginRequired(!config.Get().TranslateIsDisable))
}
