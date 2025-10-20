package application

import (
	"company/ipcc/contactCenter/internal/application/agent"
	agentreport "company/ipcc/contactCenter/internal/application/agentReport"
	agentstate "company/ipcc/contactCenter/internal/application/agentState"
	"company/ipcc/contactCenter/internal/application/batchcall"
	"company/ipcc/contactCenter/internal/application/callback"
	"company/ipcc/contactCenter/internal/application/callforward"
	"company/ipcc/contactCenter/internal/application/core"
	"company/ipcc/contactCenter/internal/application/download"
	"company/ipcc/contactCenter/internal/application/erlang"
	"company/ipcc/contactCenter/internal/application/extension"
	"company/ipcc/contactCenter/internal/application/gamification"
	"company/ipcc/contactCenter/internal/application/healthcheck"
	"company/ipcc/contactCenter/internal/application/longpolling"
	"company/ipcc/contactCenter/internal/application/queue"
	"company/ipcc/contactCenter/internal/application/recording"
	"company/ipcc/contactCenter/internal/application/report"
	"company/ipcc/contactCenter/internal/application/screenRecording"
	"company/ipcc/contactCenter/internal/application/webrtc"

	"github.com/labstack/echo/v4"
)

// Routes :
func Routes(ep *echo.Group) {
	v1 := ep.Group("/v1")
	core.Routes(v1)
	report.Routes(v1)
	download.Routes(v1)
	healthcheck.Routes(v1)
	batchcall.Routes(v1)
	callback.Routes(v1)
	erlang.Routes(v1)
	gamification.Routes(v1)
	extension.Routes(v1)
	recording.Routes(v1)
	agent.Routes(v1)
	screenRecording.Routes(v1)
	queue.Routes(v1)
	webrtc.Routes(v1)
	agentstate.Routes(v1)
	callforward.Routes(v1)
	agentreport.Routes(v1)
	longpolling.Routes(v1)
}
