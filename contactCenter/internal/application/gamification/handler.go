package gamification

import (
	"company/ipcc/aecbase/errors"
	"company/ipcc/aecbase/jwt"
	"company/ipcc/aecbase/response"

	"github.com/labstack/echo/v4"
)

func gamificationHandler(c echo.Context) error {
	user, ok := c.Get("user-token").(*jwt.UserToken)

	if !ok {
		return response.Response{
			HTTPStatusCode: 401,
			ErrorMessage:   errors.New(errors.Unauthorized),
			DebugMessage:   errors.New(errors.UserNotLogin),
		}.JSON(c)
	}

	extension := user.Properties["extensionNumber"]

	resp, err := getGamificationData(c.Request().Context(), extension)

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
