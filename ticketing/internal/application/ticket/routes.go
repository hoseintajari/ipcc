package ticket

import (
	"company/ipcc/aecbase/access"
	"company/ipcc/aecbase/middleware"
	"company/ipcc/ticketing/config"

	"github.com/labstack/echo/v4"
)

// Routes :
func Routes(gp *echo.Group) {
	ticket := gp.Group("/ticket", middleware.LoginRequired(!config.Get().TranslateIsDisable))

	ticket.GET("/issuetypes", getIssueTypes)
	ticket.GET("/priority", getProjectPriority)
	ticket.GET("/transition", getTicketTransition)
	ticket.POST("/create", createTicket, middleware.CheckPermissionByCasbin(!config.Get().TranslateIsDisable, access.IPCC.TicketManagementRole))
	ticket.GET("/load", getOneTicket, middleware.CheckPermissionByCasbin(!config.Get().TranslateIsDisable, access.IPCC.TicketManagementRole))
	ticket.POST("/list", ticketList, middleware.CheckPermissionByCasbin(!config.Get().TranslateIsDisable, access.IPCC.TicketManagementRole))
	ticket.PUT("/update", updateTicket, middleware.CheckPermissionByCasbin(!config.Get().TranslateIsDisable, access.IPCC.TicketManagementRole))
	ticket.PUT("/attach", attachFile, middleware.CheckPermissionByCasbin(!config.Get().TranslateIsDisable, access.IPCC.TicketManagementRole))
	ticket.GET("/status", getProjectStatus)

	sla := gp.Group("/sla", middleware.CheckPermissionByCasbin(!config.Get().TranslateIsDisable, access.IPCC.SLAManagementRole))

	sla.GET("/calendar", getCalendars)
	sla.POST("/upsert", upsertSLA)
	sla.GET("/list", listSLA)
	sla.DELETE("/delete", removeSLA)
}
