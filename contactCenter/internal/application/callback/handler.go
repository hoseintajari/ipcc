package callback

import (
	"company/ipcc/aecbase/errors"
	"company/ipcc/aecbase/response"

	"github.com/labstack/echo/v4"
)

func upsert(c echo.Context) error {
	f := new(form)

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

	if err := f.upsertCallBack(c.Request().Context()); err != nil {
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

func load(c echo.Context) error {

	resp, err := getCallBack(c.Request().Context())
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
