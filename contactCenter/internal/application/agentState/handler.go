package agentstate

import (
	"company/ipcc/aecbase/errors"
	"company/ipcc/aecbase/response"
	"company/ipcc/aecbase/validator"

	"github.com/labstack/echo/v4"
)

func toggleSate(c echo.Context) error {
	queueExtension := c.QueryParam("queueExtension")
	queueName := c.QueryParam("queueName")

	if err := validator.Validate(queueExtension); err != nil {
		return response.Response{
			HTTPStatusCode: 400,
			ErrorMessage:   errors.New(errors.Validation),
			DebugMessage:   err,
		}.JSON(c)
	}

	if err := doToggleState(c.Request().Context(), queueExtension, queueName); err != nil {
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

func logoutFromQueue(c echo.Context) error {
	queueExtension := c.QueryParam("queueExtension")
	queueName := c.QueryParam("queueName")
	userExtension := c.QueryParam("userExtension")

	if err := validator.Validate(queueExtension); err != nil {
		return response.Response{
			HTTPStatusCode: 400,
			ErrorMessage:   errors.New(errors.Validation),
			DebugMessage:   err,
		}.JSON(c)
	}

	if err := validator.Validate(userExtension); err != nil {
		return response.Response{
			HTTPStatusCode: 400,
			ErrorMessage:   errors.New(errors.Validation),
			DebugMessage:   err,
		}.JSON(c)
	}

	if err := doLogoutFromQueue(c.Request().Context(), userExtension, queueExtension, queueName); err != nil {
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
