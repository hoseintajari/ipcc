package upload

import (
	"company/ipcc/aecbase/middleware"
	"company/ipcc/ticketing/config"

	"github.com/labstack/echo/v4"
)

// Routes :
func Routes(gp *echo.Group) {
	file := gp.Group("/file", middleware.LoginRequired(!config.Get().TranslateIsDisable))
	file.POST("/upload", uploadFile)
	file.GET("/list", fileList)
	file.GET("/load", loadFileByPath)
	file.DELETE("/delete", removeFile)
	file.GET("/download", downloadFile)
	file.GET("/serve", serveFile)
}
