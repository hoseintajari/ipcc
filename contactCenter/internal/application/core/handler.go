package core

import (
	"company/ipcc/aecbase/errors"
	"company/ipcc/aecbase/response"
	"company/ipcc/aecbase/web"

	"github.com/labstack/echo/v4"
)

func voiceInfo(c echo.Context) error {
	p := web.NewPagination(c)
	form := new(voiceInfoForm)
	if err := c.Bind(form); err != nil {
		return response.Response{
			HTTPStatusCode: 400,
			ErrorMessage:   errors.New(errors.Unprocessable),
			DebugMessage:   err,
		}.JSON(c)
	}

	if err := form.validate(c.Request().Context()); err != nil {
		return response.Response{
			HTTPStatusCode: 400,
			ErrorMessage:   errors.New(errors.Validation),
			DebugMessage:   err,
		}.JSON(c)
	}

	buff, resp, err := form.getCallVoice(c.Request().Context(), &p)

	if err != nil {
		return response.Response{
			HTTPStatusCode: 400,
			ErrorMessage:   errors.New(errors.NotFound),
			DebugMessage:   err,
		}.JSON(c)
	}

	if form.FileName != "" {
		c.Response().Header().Set("Content-Disposition", "attachment; filename="+form.FileName+".csv")
		return c.Stream(200, "text/csv", buff)

	}

	return response.Response{
		HTTPStatusCode: 200,
		AdditionalInfo: echo.Map{"voices": resp, "pagination": p},
	}.JSON(c)
}

func queueList(c echo.Context) error {

	resp, err := getQueueList(c.Request().Context())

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
