package user

import (
	"company/ipcc/aecbase/errors"
	"company/ipcc/aecbase/response"
	"strings"

	"github.com/labstack/echo/v4"
)

func login(c echo.Context) error {
	form := new(Login)

	if err := c.Bind(form); err != nil {
		return response.Response{
			HTTPStatusCode: 400,
			ErrorMessage:   errors.New(errors.Unprocessable),
			DebugMessage:   errors.New(err.Error()),
		}.JSON(c)
	}

	if err := form.validate(); err != nil {
		return response.Response{
			HTTPStatusCode: 400,
			ErrorMessage:   errors.New(errors.Validation),
			DebugMessage:   err,
		}.JSON(c)
	}

	accessToken, refreshToken, err := form.login(c.Request().Context())
	if err != nil {
		return response.Response{
			HTTPStatusCode: 400,
			ErrorMessage:   errors.New(errors.UnableLogin),
			DebugMessage:   err,
		}.JSON(c)
	}

	return response.Response{
		HTTPStatusCode: 200,
		AdditionalInfo: echo.Map{"data": echo.Map{"accessToken": accessToken, "refreshToken": refreshToken}},
	}.JSON(c)
}

func logout(c echo.Context) error {

	logoutUser(c.Request().Context())

	return response.Response{
		HTTPStatusCode: 200,
		AdditionalInfo: echo.Map{"msg": "Done"},
	}.JSON(c)
}

func refreshToken(c echo.Context) error {
	refreshToken := c.Request().Header.Get("RefreshToken")
	path := c.QueryParam("path")

	//it's temporary solution until frontend fix send refresh token on login page
	if strings.Contains(path, "/auth/sign-in") {
		return response.Response{
			HTTPStatusCode: 401,
			ErrorMessage:   errors.New(errors.WrongRefreshToken),
		}.JSON(c)
	}
	accessToken, refreshToken, err := refreshUserToken(c.Request().Context(), refreshToken)
	if err != nil {
		return response.Response{
			HTTPStatusCode: 401,
			ErrorMessage:   errors.New(errors.WrongRefreshToken),
			DebugMessage:   err,
		}.JSON(c)
	}
	return response.Response{
		HTTPStatusCode: 200,
		AdditionalInfo: echo.Map{"data": echo.Map{"accessToken": accessToken, "refreshToken": refreshToken}},
	}.JSON(c)
}
