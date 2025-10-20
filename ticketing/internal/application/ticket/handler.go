package ticket

import (
	"company/ipcc/aecbase/errors"
	"company/ipcc/aecbase/response"
	"company/ipcc/aecbase/web"
	"net/http"

	"github.com/labstack/echo/v4"
)

func createTicket(c echo.Context) error {
	form := new(createTicketForm)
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
	fs, err := c.MultipartForm()
	if err != nil {
		return response.Response{
			HTTPStatusCode: 400,
			ErrorMessage:   errors.New(errors.Unprocessable),
			DebugMessage:   err,
		}.JSON(c)
	}
	files := fs.File["files"]

	key, err := form.createTicket(c.Request().Context())
	if err != nil {
		return response.Response{
			HTTPStatusCode: 400,
			ErrorMessage:   errors.New(errors.SaveData),
			DebugMessage:   err,
		}.JSON(c)
	}

	_, err = attach(c.Request().Context(), key, files)
	if err != nil {
		return response.Response{
			HTTPStatusCode: 400,
			ErrorMessage:   errors.New(errors.SaveData),
			DebugMessage:   err,
		}.JSON(c)
	}

	return response.Response{
		HTTPStatusCode: 200,
		AdditionalInfo: echo.Map{"data": echo.Map{"key": key}},
	}.JSON(c)
}

func getOneTicket(c echo.Context) error {
	key := c.QueryParam("key")

	if err := validateKey(key); err != nil {
		return response.Response{
			HTTPStatusCode: http.StatusBadRequest,
			ErrorMessage:   errors.New(errors.Validation),
			DebugMessage:   err,
		}.JSON(c)
	}

	resp, err := findOneTicket(c.Request().Context(), key)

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

func ticketList(c echo.Context) error {
	p := web.NewPagination(c)

	form := new(ticketListForm)
	if err := c.Bind(form); err != nil {
		return response.Response{
			HTTPStatusCode: 400,
			ErrorMessage:   errors.New(errors.Validation),
			DebugMessage:   err,
		}.JSON(c)
	}

	if form.CSV != "" {
		f, err := form.exportTickets(c.Request().Context(), &p)
		if err != nil {
			return response.Response{
				HTTPStatusCode: http.StatusBadRequest,
				ErrorMessage:   errors.New(errors.NotFound),
				DebugMessage:   err,
			}.JSON(c)
		}
		c.Response().Header().Set("Content-Disposition", "attachment; filename="+form.CSV+".csv")
		return c.Stream(200, "text/csv", f)

	}

	resp, err := form.listTicket(c.Request().Context(), &p)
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
			"data":       resp,
			"pagination": p,
		},
	}.JSON(c)
}

func updateTicket(c echo.Context) error {
	form := new(updateTicketForm)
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

	err := form.updateTicket(c.Request().Context())
	if err != nil {
		return response.Response{
			HTTPStatusCode: 400,
			ErrorMessage:   errors.New(errors.SaveData),
			DebugMessage:   err,
		}.JSON(c)
	}

	return response.Response{
		HTTPStatusCode: 200,
	}.JSON(c)
}

func attachFile(c echo.Context) error {
	ticketKey := c.QueryParam("key")

	if err := validateKey(ticketKey); err != nil {
		return response.Response{
			HTTPStatusCode: http.StatusBadRequest,
			ErrorMessage:   errors.New(errors.Validation),
			DebugMessage:   err,
		}.JSON(c)
	}

	fs, err := c.MultipartForm()
	if err != nil {
		return response.Response{
			HTTPStatusCode: 400,
			ErrorMessage:   errors.New(errors.Unprocessable),
			DebugMessage:   err,
		}.JSON(c)
	}

	files := fs.File["files"]

	resp, err := attach(c.Request().Context(), ticketKey, files)
	if err != nil {
		return response.Response{
			HTTPStatusCode: 400,
			ErrorMessage:   errors.New(errors.SaveData),
			DebugMessage:   err,
		}.JSON(c)
	}

	return response.Response{
		HTTPStatusCode: 200,
		AdditionalInfo: echo.Map{"msg": "Done", "data": resp},
	}.JSON(c)
}

func removeSLA(c echo.Context) error {
	idStr := c.QueryParam("id")

	id, err := validateID(idStr)
	if err != nil {
		return response.Response{
			HTTPStatusCode: http.StatusBadRequest,
			ErrorMessage:   errors.New(errors.Validation),
			DebugMessage:   err,
		}.JSON(c)
	}

	err = deleteSLA(c.Request().Context(), id)
	if err != nil {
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
