package subject

import (
	"company/ipcc/aecbase/errors"
	"company/ipcc/aecbase/jwt"
	"company/ipcc/aecbase/response"

	"github.com/labstack/echo/v4"
)

func saveL1(c echo.Context) error {
	form := new(subjectForm)
	if err := c.Bind(form); err != nil {
		return response.Response{
			HTTPStatusCode: 400,
			ErrorMessage:   errors.New(errors.Validation),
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

	if err := form.saveL1(c.Request().Context()); err != nil {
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

func removeL1(c echo.Context) error {
	idstr := c.QueryParam("id")

	if err := deleteL1(c.Request().Context(), idstr); err != nil {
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

func saveL2(c echo.Context) error {
	parentL1 := c.QueryParam("l1")
	form := new(subjectForm)
	if err := c.Bind(form); err != nil {
		return response.Response{
			HTTPStatusCode: 400,
			ErrorMessage:   errors.New(errors.Validation),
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

	if err := form.saveL2(c.Request().Context(), parentL1); err != nil {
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

func removeL2(c echo.Context) error {
	idStr := c.QueryParam("id")
	parentIDStr := c.QueryParam("parent")

	if err := deleteL2(c.Request().Context(), parentIDStr, idStr); err != nil {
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

func saveL3(c echo.Context) error {
	parentL1 := c.QueryParam("l1")
	parentL2 := c.QueryParam("l2")
	form := new(subjectForm)
	if err := c.Bind(form); err != nil {
		return response.Response{
			HTTPStatusCode: 400,
			ErrorMessage:   (errors.New(errors.Validation)),
			DebugMessage:   err,
		}.JSON(c)
	}

	if err := form.validate(); err != nil {
		return response.Response{
			HTTPStatusCode: 400,
			ErrorMessage:   (errors.New(errors.Validation)),
			DebugMessage:   err,
		}.JSON(c)
	}

	if err := form.saveL3(c.Request().Context(), parentL1, parentL2); err != nil {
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

func removeL3(c echo.Context) error {
	idStr := c.QueryParam("id")
	parentl1IDStr := c.QueryParam("l1")
	parentl2IDStr := c.QueryParam("l2")

	if err := deleteL3(c.Request().Context(), parentl1IDStr, parentl2IDStr, idStr); err != nil {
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

func loadAllSubject(c echo.Context) error {
	typ := c.QueryParam("type")

	user, ok := c.Get("user-token").(*jwt.UserToken)
	if !ok {
		return response.Response{
			HTTPStatusCode: 400,
			ErrorMessage:   errors.New(errors.Unauthorized),
			DebugMessage:   errors.New(errors.UserNotLogin),
		}.JSON(c)
	}

	subjectList, err := subjectList(c.Request().Context(), user, typ)

	if err != nil {
		return response.Response{
			HTTPStatusCode: 400,
			ErrorMessage:   errors.New(errors.NotFound),
			DebugMessage:   err,
		}.JSON(c)
	}

	return response.Response{
		HTTPStatusCode: 200,
		AdditionalInfo: echo.Map{"data": subjectList},
	}.JSON(c)

}
