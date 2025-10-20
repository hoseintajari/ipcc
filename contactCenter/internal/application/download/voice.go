package download

import (
	"company/ipcc/aecbase/errors"
	"company/ipcc/aecbase/response"
	"company/ipcc/aecbase/validator"
	"company/ipcc/contactCenter/internal/domain/core"
	"net/http"

	"github.com/labstack/echo/v4"
)

func playVoice(c echo.Context) error {
	fileName := c.QueryParam("fileName")

	if err := validator.Validate(fileName); err != nil {
		return response.Response{
			HTTPStatusCode: http.StatusBadRequest,
			ErrorMessage:   errors.New(errors.Validation),
			DebugMessage:   err,
		}.JSON(c)
	}

	resp, err := core.PlayVoice(c.Request().Context(), fileName)
	if err != nil {
		return response.Response{
			HTTPStatusCode: http.StatusBadRequest,
			ErrorMessage:   errors.New(errors.Validation),
			DebugMessage:   err,
		}.JSON(c)
	}

	// Set the headers
	c.Response().Header().Set(echo.HeaderContentType, resp.Header.Get(echo.HeaderContentType))
	c.Response().Header().Set(echo.HeaderContentDisposition, resp.Header.Get(echo.HeaderContentDisposition))

	return c.Stream(http.StatusOK, resp.Header.Get(echo.HeaderContentType), resp.Body)
}
