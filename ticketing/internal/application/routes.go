package application

import (
	"company/ipcc/ticketing/internal/application/flowform"
	"company/ipcc/ticketing/internal/application/formmaker"
	"company/ipcc/ticketing/internal/application/healthcheck"
	"company/ipcc/ticketing/internal/application/subject"
	"company/ipcc/ticketing/internal/application/ticket"
	"company/ipcc/ticketing/internal/application/upload"

	"github.com/labstack/echo/v4"
)

// Routes :
func Routes(gp *echo.Group) {
	v1 := gp.Group("/v1")
	subject.Routes(v1)
	formmaker.Routes(v1)
	upload.Routes(v1)
	ticket.Routes(v1)
	flowform.Routes(v1)
	healthcheck.Routes(v1)
}
