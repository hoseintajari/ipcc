package queue

import (
	"company/ipcc/aecbase/web"
	"company/ipcc/contactCenter/internal/domain/queue"
	"company/ipcc/contactCenter/internal/domain/recording"
	"context"

	"github.com/labstack/echo/v4"
)

func restOfRecording(r recording.Recording) echo.Map {
	return echo.Map{
		"uuid":                  r.UUID,
		"recording_name":        r.RecordingName,
		"recording_description": r.RecordingDescription,
		"full_path":             r.FullPath,
		"play_voice_path":       r.PlayVoicePath,
	}
}

func restOfQueue(q *queue.Queue) echo.Map {
	greetingObj := restOfRecording(q.QueueGreetingObject)

	mohObject := restOfRecording(q.QueueMohSoundObject)
	return echo.Map{
		"queueName":                   q.QueueName,
		"queueExtension":              q.QueueExtension,
		"queueStrategy":               q.QueueStrategy,
		"queueGreeting":               q.QueueGreeting,
		"queueGreetingObj":            greetingObj,
		"queueMohSound":               q.QueueMohSound,
		"queueMohSoundObj":            mohObject,
		"queueMaxWaitTime":            q.QueueMaxWaitTime,
		"queueMaxWaitTimeWithNoAgent": q.QueueMaxWaitTimeWithNoAgent,
		"queueCCExitKeys":             q.QueueCCExitKeys,
		"queueExtraConfig":            q.QueueExtraConfig,
		"teirs":                       restOfTeirs(q.Tier),
		"id":                          q.ID,
		"state":                       q.State,
		"outboundCallNumber":          q.OutboundNumber,
	}

}

func restOfTeirs(t []queue.Tier) []echo.Map {
	teirs := make([]echo.Map, len(t))
	for i, v := range t {
		teirs[i] = echo.Map{
			"agentUUID": v.AgentUUID,
			"agentName": v.AgentName,
			"level":     v.TierLevel,
			"position":  v.TierPosition,
		}
	}
	return teirs
}

func (f *form) upsertQueue(ctx context.Context) error {
	q := new(queue.Queue)
	q.ID = f.ID
	q.QueueName = f.QueueName
	q.QueueExtension = f.QueueExtension
	q.QueueStrategy = f.QueueStrategy
	q.QueueGreeting = f.QueueGreeting
	q.QueueMohSound = f.QueueMohSound
	q.QueueMaxWaitTime = f.QueueMaxWaitTime
	q.QueueMaxWaitTimeWithNoAgent = f.QueueMaxWaitTimeWithNoAgent
	q.QueueCCExitKeys = f.QueueCCExitKeys
	q.OutboundNumber = f.OutboundCallNumber
	if f.QueueExtraConfig != "" {
		q.QueueExtraConfig = &f.QueueExtraConfig
	}
	q.Tier = make([]queue.Tier, len(f.Tiers))
	for i, v := range f.Tiers {
		q.Tier[i] = queue.Tier{
			AgentUUID:    v.AgentUUID,
			AgentName:    v.AgentName,
			TierLevel:    int(v.Level),
			TierPosition: int(v.Position),
		}
	}
	return q.Upsert(ctx)
}

func listQueue(ctx context.Context, p *web.Pagination, search string) ([]echo.Map, error) {
	qs := new(queue.Queues)
	if err := qs.List(ctx, p, search); err != nil {
		return nil, err
	}

	queues := make([]echo.Map, len(*qs))
	for i, v := range *qs {
		queues[i] = restOfQueue(&v)
	}
	return queues, nil
}

func loadQueue(ctx context.Context, id string) (echo.Map, error) {
	q := new(queue.Queue)
	q.ID = id
	if err := q.Load(ctx); err != nil {
		return nil, err
	}
	return restOfQueue(q), nil
}

func deleteQueue(ctx context.Context, id string) error {

	return queue.RemoveQueue(ctx, id)
}

func queueStrategy(ctx context.Context) any {
	return queue.StrategyList(ctx)
}

func getMyQueue(ctx context.Context) ([]echo.Map, error) {
	qs := new(queue.Queues)

	if err := qs.MyQueue(ctx, true); err != nil {
		return nil, err
	}

	queues := make([]echo.Map, len(*qs))
	for i, v := range *qs {
		queues[i] = restOfQueue(&v)
	}
	return queues, nil
}

func getMyLoggedInQueue(ctx context.Context) (any, error) {
	resp, err := queue.MyLoggedInQueues(ctx)
	return resp, err
}
