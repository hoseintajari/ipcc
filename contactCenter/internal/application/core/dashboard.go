package core

import (
	"company/ipcc/aecbase/web"
	"company/ipcc/contactCenter/internal/domain/core"
	"context"
	"time"
)

func getQueueInfo(ctx context.Context, date time.Time) ([]map[string]interface{}, error) {
	return core.GetQueueDetails(ctx, date)
}

func getMemberInfo(ctx context.Context, queue string) ([]map[string]interface{}, error) {
	return core.GetMemberDetails(ctx, queue)
}

func getAgentInfo(ctx context.Context, queue string, p *web.Pagination) (*core.AgentDetails, error) {
	return core.GetAgentDetail(ctx, queue, p)
}

func getGraph(ctx context.Context, queue string, t time.Time) ([]map[string]interface{}, error) {
	return core.GetAverageCallGraph(ctx, t, queue)
}

func getCallCenterGraph(ctx context.Context, queue string, t time.Time) (interface{}, error) {
	return core.GetCallCountGraph(ctx, t, queue)
}

func getCallCenterKPI(ctx context.Context, queue string, t time.Time) (map[string]string, error) {
	return core.GetKPI(ctx, t, queue)
}

func doAgentDrop(ctx context.Context, extension, spyExtension, uuid, dest string, option uint) error {
	return core.AgentDrop(ctx, extension, spyExtension, uuid, dest, option)
}

func hangupCall(ctx context.Context, uuid, userExtension string) error {
	return core.HangupTheCall(ctx, uuid, userExtension)
}
