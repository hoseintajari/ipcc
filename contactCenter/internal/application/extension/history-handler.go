package extension

import (
	"company/ipcc/aecbase/errors"
	"company/ipcc/aecbase/response"

	"github.com/labstack/echo/v4"
)

func doBusy(c echo.Context) error {
	f := new(doBusyForm)

	if err := c.Bind(f); err != nil {
		return response.Response{
			HTTPStatusCode: 400,
			ErrorMessage:   errors.New(errors.Unprocessable),
			DebugMessage:   err,
		}.JSON(c)
	}

	if err := f.validate(); err != nil {
		return response.Response{
			HTTPStatusCode: 400,
			ErrorMessage:   errors.New(errors.Validation),
			DebugMessage:   err,
		}.JSON(c)
	}

	if err := f.insertHistory(c.Request().Context()); err != nil {
		return response.Response{
			HTTPStatusCode: 400,
			ErrorMessage:   errors.New(errors.SaveData),
			DebugMessage:   err,
		}.JSON(c)
	}

	return response.Response{
		HTTPStatusCode: 200,
		AdditionalInfo: echo.Map{"msg": "Done"},
	}.JSON(c)
}

func idle(c echo.Context) error {

	if err := idleUser(c.Request().Context()); err != nil {
		return response.Response{
			HTTPStatusCode: 400,
			ErrorMessage:   errors.New(errors.UpdateData),
			DebugMessage:   err,
		}.JSON(c)
	}

	return response.Response{
		HTTPStatusCode: 200,
		AdditionalInfo: echo.Map{"msg": "Done"},
	}.JSON(c)
}

func userLastStatus(c echo.Context) error {

	status, ok, err := getLastStatus(c.Request().Context())

	if err != nil {
		return response.Response{
			HTTPStatusCode: 400,
			ErrorMessage:   errors.New(errors.NotFound),
			DebugMessage:   err,
		}.JSON(c)
	}

	if !ok {
		return response.Response{
			HTTPStatusCode: 200,
			AdditionalInfo: echo.Map{"data": nil},
		}.JSON(c)
	}

	return response.Response{
		HTTPStatusCode: 200,
		AdditionalInfo: echo.Map{"data": status},
	}.JSON(c)

}
