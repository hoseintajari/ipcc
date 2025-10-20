package healthcheck

import (
	"company/ipcc/aecbase/response"
	"net/http"

	"github.com/labstack/echo/v4"
)

func getHealthCheck(c echo.Context) error {

	data := healthcheckService()
	return response.Response{
		HTTPStatusCode: http.StatusOK,
		AdditionalInfo: echo.Map{"data": data},
	}.JSON(c)
}
