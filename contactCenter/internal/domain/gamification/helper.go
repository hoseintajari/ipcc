package gamification

import (
	"company/ipcc/aecbase/db"
	"company/ipcc/aecbase/errors"
	"company/ipcc/contactCenter/config"
	"company/ipcc/contactCenter/internal/domain/consts"
	"context"
	"encoding/json"

	"github.com/redis/go-redis/v9"
)

type fusionAgents struct {
	CallCenterAgentUUID string
	AgentName           string
	AgentContact        string
}

func fusionAgentList(ctx context.Context, uuid []string, selectStr string) ([]fusionAgents, error) {
	dbConn := db.GetSQLDB(ctx, config.Get().FusionDB.DBName).Table(consts.FusionAgentTableName)

	if selectStr != "" {
		dbConn = dbConn.Select(selectStr)
	}

	if len(uuid) > 0 {
		dbConn = dbConn.Where("v_call_center_agent_uuid in ? ", uuid)
	}
	resp := []fusionAgents{}
	err := dbConn.Find(&resp).Error
	return resp, err
}

func ahtGamification(ctx context.Context, extension string) (any, error) {
	dbConn, err := db.GETRedisDB("gamification")
	if err != nil {
		return nil, errors.NewByError(err)
	}
	bestAHT, err := dbConn.Client.Get(ctx, bestAHTPrefix).Result()
	if errors.Is(err, redis.Nil) {
		return nil, nil
	}
	if err != nil {
		return nil, errors.NewByError(err)
	}

	best := []AHT{}

	if err = json.Unmarshal([]byte(bestAHT), &best); err != nil {
		return nil, errors.NewByError(err)
	}
	tmp := make(map[string]interface{})
	tmp["best"] = best
	if extension == "" {
		return tmp, nil
	}

	agentAHTs, err := dbConn.Client.Get(ctx, ahtPRefix).Result()
	if err != nil {
		return nil, errors.NewByError(err)
	}

	userAHTs := make(map[string]AHT)
	if err = json.Unmarshal([]byte(agentAHTs), &userAHTs); err != nil {
		return nil, errors.NewByError(err)
	}

	aht, ok := userAHTs[extension]
	if ok {
		tmp["user"] = aht
	}

	return tmp, nil

}

func accGamification(ctx context.Context, extension string) (any, error) {
	dbConn, err := db.GETRedisDB("gamification")
	if err != nil {
		return nil, errors.NewByError(err)
	}
	bestACC, err := dbConn.Client.Get(ctx, bestACCPrefix).Result()
	if errors.Is(err, redis.Nil) {
		return nil, nil
	}
	if err != nil {
		return nil, errors.NewByError(err)
	}

	best := []CallCount{}

	if err = json.Unmarshal([]byte(bestACC), &best); err != nil {
		return nil, errors.NewByError(err)
	}
	tmp := make(map[string]interface{})
	tmp["best"] = best
	if extension == "" {
		return tmp, nil
	}

	agentACCs, err := dbConn.Client.Get(ctx, accPrefix).Result()
	if err != nil {
		return nil, errors.NewByError(err)
	}

	userACCs := make(map[string]CallCount)
	if err = json.Unmarshal([]byte(agentACCs), &userACCs); err != nil {
		return nil, errors.NewByError(err)
	}

	acc, ok := userACCs[extension]
	if ok {
		tmp["user"] = acc
	}

	return tmp, nil

}

func agentPollGamification(ctx context.Context, extension string) (any, error) {
	dbConn, err := db.GETRedisDB("gamification")
	if err != nil {
		return nil, errors.NewByError(err)
	}
	bestPoll, err := dbConn.Client.Get(ctx, bestPollPrefix).Result()
	if errors.Is(err, redis.Nil) {
		return nil, nil
	}
	if err != nil {
		return nil, errors.NewByError(err)
	}

	best := []AgentPoll{}

	if err = json.Unmarshal([]byte(bestPoll), &best); err != nil {
		return nil, errors.NewByError(err)
	}
	tmp := make(map[string]interface{})
	tmp["best"] = best
	if extension == "" {
		return tmp, nil
	}

	agentPolls, err := dbConn.Client.Get(ctx, pollPrefix).Result()
	if err != nil {
		return nil, errors.NewByError(err)
	}

	userPolls := make(map[string]AgentPoll)
	if err = json.Unmarshal([]byte(agentPolls), &userPolls); err != nil {
		return nil, errors.NewByError(err)
	}

	poll, ok := userPolls[extension]
	if ok {
		tmp["user"] = poll
	}

	return tmp, nil

}
