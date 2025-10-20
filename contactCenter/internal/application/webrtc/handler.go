package webrtc

import (
	"company/ipcc/aecbase/errors"
	"company/ipcc/aecbase/response"

	"github.com/labstack/echo/v4"
)

func webRtc(c echo.Context) error {
	domain, context := getWebrtc(c.Request().Context())

	return response.Response{
		HTTPStatusCode: 200,
		AdditionalInfo: echo.Map{"data": domain, "domain": domain, "context": context},
	}.JSON(c)

}

func serialNumber(c echo.Context) error {
	destination := c.QueryParam("destination")
	resp, err := getSerialNumber(c.Request().Context(), destination)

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

func holdCall(c echo.Context) error {
	isHold := c.QueryParam("isHold") == "true"

	err := hold(c.Request().Context(), isHold)
	if err != nil {
		return response.Response{
			HTTPStatusCode: 400,
			ErrorMessage:   errors.New(errors.NotFound),
			DebugMessage:   err,
		}.JSON(c)
	}
	return response.Response{
		HTTPStatusCode: 200,
		AdditionalInfo: echo.Map{"msg": "Done"},
	}.JSON(c)
}

func transferOut(c echo.Context) error {

	if err := transferCallOut(c.Request().Context()); err != nil {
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
