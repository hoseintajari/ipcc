package longpolling

import (
	"company/ipcc/aecbase/errors"
	"company/ipcc/aecbase/response"

	"github.com/labstack/echo/v4"
)

func longPollingHandler(c echo.Context) error {
	resp, err := longPolling(c.Request().Context())
	if err != nil {
		return response.Response{
			HTTPStatusCode: 400,
			ErrorMessage:   errors.New(errors.NotFound),
			DebugMessage:   err,
		}.JSON(c)
	}

	return response.Response{
		HTTPStatusCode: 200,
		AdditionalInfo: echo.Map{"data": resp},
	}.JSON(c)
}
