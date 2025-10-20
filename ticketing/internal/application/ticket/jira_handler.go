package ticket

import (
	"company/ipcc/aecbase/errors"
	"company/ipcc/aecbase/response"
	"net/http"

	"github.com/labstack/echo/v4"
)

func getIssueTypes(c echo.Context) error {
	resp, err := issueTypes(c.Request().Context())
	if err != nil {
		return response.Response{
			HTTPStatusCode: http.StatusBadRequest,
			ErrorMessage:   errors.New(errors.NotFound),
			DebugMessage:   err,
		}.JSON(c)
	}
	return response.Response{
		HTTPStatusCode: http.StatusOK,
		AdditionalInfo: echo.Map{"data": resp},
	}.JSON(c)
}

func getProjectPriority(c echo.Context) error {
	resp, err := projectPriority(c.Request().Context())
	if err != nil {
		return response.Response{
			HTTPStatusCode: http.StatusBadRequest,
			ErrorMessage:   errors.New(errors.NotFound),
			DebugMessage:   err,
		}.JSON(c)
	}
	return response.Response{
		HTTPStatusCode: http.StatusOK,
		AdditionalInfo: echo.Map{"data": resp},
	}.JSON(c)
}

func getTicketTransition(c echo.Context) error {
	key := c.QueryParam("key")

	if err := validateKey(key); err != nil {
		return response.Response{
			HTTPStatusCode: http.StatusBadRequest,
			ErrorMessage:   errors.New(errors.Validation),
			DebugMessage:   err,
		}.JSON(c)
	}
	resp, err := ticketTransition(c.Request().Context(), key)

	if err != nil {
		return response.Response{
			HTTPStatusCode: http.StatusBadRequest,
			ErrorMessage:   errors.New(errors.NotFound),
			DebugMessage:   err,
		}.JSON(c)
	}
	return response.Response{
		HTTPStatusCode: http.StatusOK,
		AdditionalInfo: echo.Map{"data": resp},
	}.JSON(c)
}

func getProjectStatus(c echo.Context) error {
	issueType := c.QueryParam("issueType")

	resp, err := projectStatus(c.Request().Context(), issueType)
	if err != nil {
		return response.Response{
			HTTPStatusCode: http.StatusBadRequest,
			ErrorMessage:   errors.New(errors.NotFound),
			DebugMessage:   err,
		}.JSON(c)
	}
	return response.Response{
		HTTPStatusCode: http.StatusOK,
		AdditionalInfo: echo.Map{"data": resp},
	}.JSON(c)
}

func getCalendars(c echo.Context) error {

	resp, err := calendars(c.Request().Context())
	if err != nil {
		return response.Response{
			HTTPStatusCode: http.StatusBadRequest,
			ErrorMessage:   errors.New(errors.NotFound),
			DebugMessage:   err,
		}.JSON(c)
	}

	return response.Response{
		HTTPStatusCode: http.StatusOK,
		AdditionalInfo: echo.Map{"data": resp},
	}.JSON(c)
}

func upsertSLA(c echo.Context) error {

	form := new(slaForm)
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

	err := form.upsertSLA(c.Request().Context())
	if err != nil {
		return response.Response{
			HTTPStatusCode: 400,
			ErrorMessage:   errors.New(errors.SaveData),
			DebugMessage:   err,
		}.JSON(c)
	}
	return response.Response{
		HTTPStatusCode: 200,
		AdditionalInfo: echo.Map{"msg": "done"},
	}.JSON(c)
}

func listSLA(c echo.Context) error {

	resp, err := slaList(c.Request().Context())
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
