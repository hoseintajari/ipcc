package agentreport

import (
	"company/ipcc/aecbase/errors"
	"company/ipcc/aecbase/response"
	"company/ipcc/aecbase/web"
	"net/http"

	"github.com/labstack/echo/v4"
)

func reportHandler(c echo.Context) error {
	p := web.NewPagination(c)
	f := new(reportForm)

	if err := c.Bind(f); err != nil {
		return response.Response{
			HTTPStatusCode: 400,
			ErrorMessage:   errors.New(errors.Unprocessable),
			DebugMessage:   err,
		}.JSON(c)
	}
	if f.FileName != "" {
		p.Limit = 0
		p.Offset = 0
		p.PageSize = 0
	}
	rep, err := generateReport(f)
	if err != nil {
		return response.Response{
			HTTPStatusCode: 400,
			ErrorMessage:   errors.New(errors.Validation),
			DebugMessage:   err,
		}.JSON(c)
	}

	if err := rep.FromMap(c.Request().Context(), f.Filters, f.FileName); err != nil {
		return response.Response{
			HTTPStatusCode: 400,
			ErrorMessage:   errors.New(errors.Unprocessable),
			DebugMessage:   err,
		}.JSON(c)
	}

	if err := rep.Validate(c.Request().Context()); err != nil {
		return response.Response{
			HTTPStatusCode: 400,
			ErrorMessage:   errors.New(errors.Validation),
			DebugMessage:   err,
		}.JSON(c)
	}

	resp, buff, fileType, err := rep.GenerateReport(c.Request().Context(), &p)
	if err != nil {
		return response.Response{
			HTTPStatusCode: 400,
			ErrorMessage:   errors.New(errors.NotFound),
			DebugMessage:   err,
		}.JSON(c)
	}

	if f.FileName != "" {
		if fileType == "xlsx" {
			c.Response().Header().Set("Content-Disposition", "attachment; filename="+f.FileName+".xlsx")
			return c.Stream(http.StatusOK, "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", buff)

		}
		c.Response().Header().Set("Content-Disposition", "attachment; filename="+f.FileName+".csv")
		return c.Stream(200, "text/csv;charset=UTF-8", buff)
	}

	return response.Response{
		HTTPStatusCode: 200,
		AdditionalInfo: echo.Map{"data": resp, "pagination": p},
	}.JSON(c)

}
