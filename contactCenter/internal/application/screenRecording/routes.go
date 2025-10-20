package screenRecording

import (
	"company/ipcc/aecbase/middleware"
	"company/ipcc/contactCenter/config"

	"github.com/labstack/echo/v4"
)

// Routes :
func Routes(gp *echo.Group) {
	scr := gp.Group("/callcenter/screen-recording", middleware.LoginRequired(!config.Get().TranslateIsDisable))
	scr.POST("/upload", uploadRecord)
	scr.GET("/play", playScreenRecord)
}
