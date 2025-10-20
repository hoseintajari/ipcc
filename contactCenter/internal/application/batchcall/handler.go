package batchcall

import (
	"company/ipcc/aecbase/errors"
	"company/ipcc/aecbase/response"
	"company/ipcc/aecbase/validator"
	"company/ipcc/aecbase/web"

	"github.com/labstack/echo/v4"
)

func upsert(c echo.Context) error {

	form := new(form)

	if err := c.Bind(form); err != nil {
		return response.Response{
			HTTPStatusCode: 400,
			ErrorMessage:   errors.New(errors.Unprocessable),
			DebugMessage:   err,
		}.JSON(c)
	}

	if err := form.validate(); err != nil {
		return response.Response{
			HTTPStatusCode: 400,
			ErrorMessage:   errors.New(errors.Validation),
			DebugMessage:   err,
		}.JSON(c)
	}
	file, err := c.FormFile("file")
	if form.ID == "" {
		if err != nil {
			return response.Response{
				HTTPStatusCode: 400,
				ErrorMessage:   errors.New(errors.Unprocessable),
				DebugMessage:   err,
			}.JSON(c)
		}
	}

	if err := form.upsertBatchCall(c.Request().Context(), file); err != nil {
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

func list(c echo.Context) error {
	p := web.NewPagination(c)

	resp, err := listBatchCalls(c.Request().Context(), &p)
	if err != nil {
		return response.Response{
			HTTPStatusCode: 400,
			ErrorMessage:   errors.New(errors.NotFound),
			DebugMessage:   err,
		}.JSON(c)
	}

	return response.Response{
		HTTPStatusCode: 200,
		AdditionalInfo: echo.Map{"data": resp, "pagination": p},
	}.JSON(c)
}

func load(c echo.Context) error {
	p := web.NewPagination(c)
	idStr := c.QueryParam("id")
	id, err := validator.ValidatePrimitiveID(idStr)
	if err != nil {
		return response.Response{
			HTTPStatusCode: 400,
			ErrorMessage:   errors.New(errors.Validation),
			DebugMessage:   err,
		}.JSON(c)
	}
	resp, err := loadBatchCall(c.Request().Context(), id, &p)
	if err != nil {
		return response.Response{
			HTTPStatusCode: 400,
			ErrorMessage:   errors.New(errors.NotFound),
			DebugMessage:   err,
		}.JSON(c)
	}

	return response.Response{
		HTTPStatusCode: 200,
		AdditionalInfo: echo.Map{"data": resp, "pagination": p},
	}.JSON(c)
}

func remove(c echo.Context) error {
	idStr := c.QueryParam("id")
	id, err := validator.ValidatePrimitiveID(idStr)
	if err != nil {
		return response.Response{
			HTTPStatusCode: 400,
			ErrorMessage:   errors.New(errors.Validation),
			DebugMessage:   err,
		}.JSON(c)
	}

	if err := deleteBatchCall(c.Request().Context(), id); err != nil {
		return response.Response{
			HTTPStatusCode: 400,
			ErrorMessage:   errors.New(errors.DeleteData),
			DebugMessage:   err,
		}.JSON(c)
	}

	return response.Response{
		HTTPStatusCode: 200,
		AdditionalInfo: echo.Map{"msg": "Done"},
	}.JSON(c)

}
