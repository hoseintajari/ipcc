package agent

import (
	"bytes"
	"company/ipcc/aecbase/errors"
	"company/ipcc/aecbase/response"
	"company/ipcc/aecbase/validator"
	"company/ipcc/aecbase/web"
	"net/http"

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

	if err := f.upsert(c.Request().Context()); err != nil {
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

func listHandler(c echo.Context) error {
	p := web.NewPagination(c)
	name := c.QueryParam("search")
	list, err := list(c.Request().Context(), &p, name)

	if err != nil {
		return response.Response{
			HTTPStatusCode: 400,
			ErrorMessage:   errors.New(errors.NotFound),
			DebugMessage:   err,
		}.JSON(c)
	}

	return response.Response{
		HTTPStatusCode: 200,
		AdditionalInfo: echo.Map{"data": list, "pagination": p},
	}.JSON(c)
}

func loadHandler(c echo.Context) error {
	uuid := c.QueryParam("uuid")

	if err := validator.Validate(uuid); err != nil {
		return response.Response{
			HTTPStatusCode: 400,
			ErrorMessage:   errors.New(errors.Validation),
			DebugMessage:   err,
		}.JSON(c)
	}

	data, err := load(c.Request().Context(), uuid)

	if err != nil {
		return response.Response{
			HTTPStatusCode: 400,
			ErrorMessage:   errors.New(errors.NotFound),
			DebugMessage:   err,
		}.JSON(c)
	}

	return response.Response{
		HTTPStatusCode: 200,
		AdditionalInfo: echo.Map{"data": data},
	}.JSON(c)
}

func deleteHandler(c echo.Context) error {
	uuid := c.QueryParam("uuid")

	if err := validator.Validate(uuid); err != nil {
		return response.Response{
			HTTPStatusCode: 400,
			ErrorMessage:   errors.New(errors.Validation),
			DebugMessage:   err,
		}.JSON(c)
	}

	if err := delete(c.Request().Context(), uuid); err != nil {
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

func insertByExcelHandler(c echo.Context) error {
	f, err := c.FormFile("file")
	if err != nil {
		return response.Response{
			HTTPStatusCode: 400,
			ErrorMessage:   errors.New(errors.Unprocessable),
			DebugMessage:   err,
		}.JSON(c)
	}

	b, hasError, err := insertByExcel(c.Request().Context(), f)

	if err != nil {
		return response.Response{
			HTTPStatusCode: 400,
			ErrorMessage:   errors.New(errors.SaveData),
			DebugMessage:   err,
		}.JSON(c)
	}

	if hasError {
		c.Response().Header().Set("Content-Disposition", "attachment; filename=errors.xlsx")
		return c.Stream(http.StatusUnprocessableEntity, "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", b)
	}

	file, err := f.Open()
	if err != nil {
		return response.Response{
			HTTPStatusCode: 400,
			ErrorMessage:   errors.New(errors.Unprocessable),
			DebugMessage:   err,
		}.JSON(c)
	}

	defer file.Close()

	buf := new(bytes.Buffer)
	if _, err := buf.ReadFrom(file); err != nil {
		return response.Response{
			HTTPStatusCode: 400,
			ErrorMessage:   errors.New(errors.Unprocessable),
			DebugMessage:   err,
		}.JSON(c)
	}

	return response.Response{
		HTTPStatusCode: 200,
		AdditionalInfo: echo.Map{"msg": "Done"},
	}.JSON(c)
}

func agentLastCallHandler(c echo.Context) error {
	resp, err := agentLastCall(c.Request().Context())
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
