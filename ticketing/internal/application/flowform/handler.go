package flowform

import (
	"company/ipcc/aecbase/errors"
	"company/ipcc/aecbase/response"
	"net/http"

	"github.com/labstack/echo/v4"
)

func upsertFlow(c echo.Context) error {

	form := new(form)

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

	err1, err2 := form.upsert(c.Request().Context())
	if err1 != nil {
		return response.Response{
			HTTPStatusCode: http.StatusBadRequest,
			ErrorMessage:   err1,
			DebugMessage:   err2,
		}.JSON(c)
	}

	return response.Response{
		HTTPStatusCode: http.StatusOK,
		AdditionalInfo: echo.Map{
			"msg": "Done",
		},
	}.JSON(c)
}

func deleteFlow(c echo.Context) error {
	idStr := c.QueryParam("id")

	id, err := validateID(idStr)
	if err != nil {
		return response.Response{
			HTTPStatusCode: http.StatusBadRequest,
			ErrorMessage:   errors.New(errors.Validation),
			DebugMessage:   err,
		}.JSON(c)
	}

	if err := removeFlow(c.Request().Context(), id); err != nil {
		return response.Response{
			HTTPStatusCode: http.StatusBadRequest,
			ErrorMessage:   errors.New(errors.DeleteData),
			DebugMessage:   err,
		}.JSON(c)
	}

	return response.Response{
		HTTPStatusCode: http.StatusOK,
		AdditionalInfo: echo.Map{
			"msg": "Done",
		},
	}.JSON(c)
}

func listFlow(c echo.Context) error {
	issueType := c.QueryParam("issueType")
	statusID := c.QueryParam("statusId")

	flows, err := list(c.Request().Context(), statusID, issueType)
	if err != nil {
		return response.Response{
			HTTPStatusCode: http.StatusBadRequest,
			ErrorMessage:   errors.New(errors.NotFound),
			DebugMessage:   err,
		}.JSON(c)
	}

	return response.Response{
		HTTPStatusCode: http.StatusOK,
		AdditionalInfo: echo.Map{
			"data": flows,
		},
	}.JSON(c)
}
