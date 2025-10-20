package healthcheck

import "github.com/labstack/echo/v4"

// Routes :
func Routes(gp *echo.Group) {
	gp.GET("/healthcheck", getHealthCheck)
}
