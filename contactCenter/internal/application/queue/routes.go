package queue

import (
	"company/ipcc/aecbase/access"
	"company/ipcc/aecbase/middleware"
	"company/ipcc/contactCenter/config"

	"github.com/labstack/echo/v4"
)

// Routes :
func Routes(gp *echo.Group) {
	queue := gp.Group("/callcenter/queue")
	queue.POST("/upsert", upsert, middleware.CheckPermissionByCasbin(!config.Get().TranslateIsDisable, access.IPCC.QueueManagementRole))
	queue.GET("/strategy", strategy, middleware.CheckPermissionByCasbin(!config.Get().TranslateIsDisable, access.IPCC.QueueManagementRole))
	queue.DELETE("/remove", delete, middleware.CheckPermissionByCasbin(!config.Get().TranslateIsDisable, access.IPCC.QueueManagementRole))
	queue.GET("/list-all", list, middleware.CheckPermissionByCasbin(!config.Get().TranslateIsDisable, access.IPCC.QueueManagementRole))
	queue.GET("/load", get, middleware.CheckPermissionByCasbin(!config.Get().TranslateIsDisable, access.IPCC.QueueManagementRole))
	queue.GET("/my-queue", myQueue, middleware.CheckPermissionByCasbin(!config.Get().TranslateIsDisable, access.IPCC.CallCenterAgentRole))
	queue.GET("/logged-in", myLoggedInQueue, middleware.CheckPermissionByCasbin(!config.Get().TranslateIsDisable, access.IPCC.CallCenterAgentRole))

	ivr := gp.Group("/callcenter/ivr-menu", middleware.CheckPermissionByCasbin(!config.Get().TranslateIsDisable, access.IPCC.IVRManagementRole))
	ivr.POST("/upsert", upsertIVRHandler)
	ivr.DELETE("/remove", deleteIVRHandler)
	ivr.GET("/list", listIVRHandler)
	ivr.GET("/load", getIVRHandler)
}
