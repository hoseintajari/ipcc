package formmaker

import (
	"company/ipcc/aecbase/errors"
	"company/ipcc/aecbase/jwt"
	"company/ipcc/aecbase/response"
	"company/ipcc/aecbase/web"
	"net/http"

	"github.com/labstack/echo/v4"
)

func saveFormResult(c echo.Context) error {
	user, ok := c.Get("user-token").(*jwt.UserToken)
	if !ok {
		return response.Response{
			HTTPStatusCode: http.StatusUnauthorized,
			ErrorMessage:   errors.New(errors.Unauthorized),
			DebugMessage:   errors.New(errors.UserNotLogin),
		}.JSON(c)
	}

	fullname := user.Fullname

	form := make(map[string]interface{})

	if err := c.Bind(&form); err != nil {
		return response.Response{
			HTTPStatusCode: http.StatusBadRequest,
			ErrorMessage:   errors.New(errors.Unprocessable),
			DebugMessage:   err,
		}.JSON(c)
	}
	form["user_id"] = fullname
	_, found := form["unique_code"]
	if !found {
		return response.Response{
			HTTPStatusCode: http.StatusBadRequest,
			ErrorMessage:   errors.New(errors.RequiredValue),
			DebugMessage:   errors.New(errors.UniqueCodeRequired),
		}.JSON(c)

	}

	err := saveResult(c.Request().Context(), form)
	if err != nil {
		return response.Response{
			HTTPStatusCode: http.StatusBadRequest,
			ErrorMessage:   errors.New(errors.SaveData),
			DebugMessage:   err,
		}.JSON(c)
	}

	return response.Response{
		HTTPStatusCode: http.StatusOK,
		AdditionalInfo: echo.Map{"msg": "Done"},
	}.JSON(c)
}

func removeFormResult(c echo.Context) error {

	id := c.QueryParam("id")

	err := deleteFormResult(c.Request().Context(), id)
	if err != nil {
		return response.Response{
			HTTPStatusCode: http.StatusBadRequest,
			ErrorMessage:   errors.New(errors.DeleteData),
			DebugMessage:   err,
		}.JSON(c)
	}

	return response.Response{
		HTTPStatusCode: http.StatusOK,
		AdditionalInfo: echo.Map{"msg": "Done"},
	}.JSON(c)

}

func loadFormResultByID(c echo.Context) error {

	id := c.QueryParam("id")

	form, err := loadResultByID(c.Request().Context(), id)
	if err != nil {
		return response.Response{
			HTTPStatusCode: http.StatusBadRequest,
			ErrorMessage:   errors.New(errors.NotFound),
			DebugMessage:   err,
		}.JSON(c)
	}

	return response.Response{
		HTTPStatusCode: http.StatusOK,
		AdditionalInfo: echo.Map{"data": form},
	}.JSON(c)

}

func saveBlankForm(c echo.Context) error {

	form := make(map[string]interface{})

	if err := c.Bind(&form); err != nil {
		return response.Response{
			HTTPStatusCode: http.StatusBadRequest,
			ErrorMessage:   errors.New(errors.Unprocessable),
			DebugMessage:   err,
		}.JSON(c)
	}
	err := insertBlankForm(c.Request().Context(), form)
	if err != nil {
		return response.Response{
			HTTPStatusCode: http.StatusBadRequest,
			ErrorMessage:   errors.New(errors.SaveData),
			DebugMessage:   err,
		}.JSON(c)
	}

	return response.Response{
		HTTPStatusCode: http.StatusOK,
		AdditionalInfo: echo.Map{"msg": "Done"},
	}.JSON(c)
}

func updateBlankForm(c echo.Context) error {

	form := make(map[string]interface{})
	id := c.QueryParam("id")

	if err := c.Bind(&form); err != nil {
		return response.Response{
			HTTPStatusCode: http.StatusBadRequest,
			ErrorMessage:   errors.New(errors.Unprocessable),
			DebugMessage:   err,
		}.JSON(c)
	}

	err := updateForm(c.Request().Context(), form, id)
	if err != nil {
		return response.Response{
			HTTPStatusCode: http.StatusBadRequest,
			ErrorMessage:   errors.New(errors.UpdateData),
			DebugMessage:   err,
		}.JSON(c)
	}

	return response.Response{
		HTTPStatusCode: http.StatusOK,
		AdditionalInfo: echo.Map{"msg": "Done"},
	}.JSON(c)
}

func removeBlankForm(c echo.Context) error {

	id := c.QueryParam("id")

	err := removeForm(c.Request().Context(), id)
	if err != nil {
		return response.Response{
			HTTPStatusCode: http.StatusBadRequest,
			ErrorMessage:   errors.New(errors.DeleteData),
			DebugMessage:   err,
		}.JSON(c)
	}

	return response.Response{
		HTTPStatusCode: http.StatusOK,
		AdditionalInfo: echo.Map{"msg": "Done"},
	}.JSON(c)

}

func loadBlankFormByID(c echo.Context) error {

	id := c.QueryParam("id")

	form, err := loadFormByID(c.Request().Context(), id)
	if err != nil {
		return response.Response{
			HTTPStatusCode: http.StatusBadRequest,
			ErrorMessage:   errors.New(errors.NotFound),
			DebugMessage:   err,
		}.JSON(c)
	}

	return response.Response{
		HTTPStatusCode: http.StatusOK,
		AdditionalInfo: echo.Map{"data": form},
	}.JSON(c)

}

func loadBlankForm(c echo.Context) error {
	code := c.QueryParam("code")
	search := c.QueryParam("search")
	forms, err := loadAllForm(c.Request().Context(), code, search)
	if err != nil {
		return response.Response{
			HTTPStatusCode: http.StatusBadRequest,
			ErrorMessage:   errors.New(errors.NotFound),
			DebugMessage:   err,
		}.JSON(c)
	}

	return response.Response{
		HTTPStatusCode: http.StatusOK,
		AdditionalInfo: echo.Map{"data": forms},
	}.JSON(c)
}

func loadFormResults(c echo.Context) error {

	form := new(formResultList)

	pagination := web.NewPagination(c)

	if err := c.Bind(form); err != nil {
		return response.Response{
			HTTPStatusCode: http.StatusBadRequest,
			ErrorMessage:   errors.New(errors.Unprocessable),
			DebugMessage:   err,
		}.JSON(c)
	}

	if err := form.validate(); err != nil {
		return response.Response{
			HTTPStatusCode: http.StatusBadRequest,
			ErrorMessage:   errors.New(errors.Validation),
			DebugMessage:   err,
		}.JSON(c)
	}

	res, err := loadFormResultList(c.Request().Context(), form, &pagination)
	if err != nil {
		return response.Response{
			HTTPStatusCode: http.StatusBadRequest,
			ErrorMessage:   errors.New(errors.NotFound),
			DebugMessage:   err,
		}.JSON(c)
	}

	if form.Excel {
		buff, err := dataInToExcel(c.Request().Context(), res)
		if err != nil {
			return response.Response{
				HTTPStatusCode: http.StatusBadRequest,
				ErrorMessage:   errors.New(errors.NotFound),
				DebugMessage:   err,
			}.JSON(c)
		}

		c.Response().Header().Set("Content-Disposition", "attachment; filename=result.xlsx")

		return c.Stream(http.StatusOK, "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", buff)
	}

	return c.JSON(http.StatusOK, echo.Map{
		"data":       res,
		"pagination": pagination,
	})

}
