package application

import (
	"company/ipcc/AAA/internal/application/healthcheck"
	"company/ipcc/AAA/internal/application/role"
	"company/ipcc/AAA/internal/application/user"

	"github.com/labstack/echo/v4"
)

// Routes registers the routes for the application.
// It takes an echo.Group as a parameter and registers the routes for user and auth modules.
func Routes(gp *echo.Group) {
	v1 := gp.Group("/v1")
	user.Routes(v1)
	healthcheck.Routes(v1)
	role.Routes(v1)
}
