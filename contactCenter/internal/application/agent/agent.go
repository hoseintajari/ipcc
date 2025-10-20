package agent

import (
	"bytes"
	"company/ipcc/aecbase/web"
	"company/ipcc/contactCenter/internal/domain/agent"
	calldata "company/ipcc/contactCenter/internal/domain/callData"
	"context"
	"mime/multipart"
	"time"

	"github.com/labstack/echo/v4"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func restofAgentLastCall(resp *agent.AgentDailyState, holdTime int) echo.Map {
	return echo.Map{
		"holdTime":          holdTime,
		"callCount":         resp.CallCount,
		"callDuration":      resp.CallDuration,
		"acwDuration":       resp.AcwDuration,
		"destinationNumber": resp.DestinationNumber,
	}
}

func restOfAgent(a *agent.Agent) echo.Map {
	return echo.Map{
		"fullname":      a.AgentName,
		"userId":        a.UserID,
		"agent_contact": a.AgentContact,
		"uuid":          a.UUID,
	}
}

func (f *form) upsert(ctx context.Context) error {
	a := new(agent.Agent)
	a.AgentName = f.Fullname
	a.UserID = f.UserID
	a.AgentContact = f.AgentContact
	a.UUID = f.UUID
	return a.Upsert(ctx)
}

func list(ctx context.Context, p *web.Pagination, name string) ([]echo.Map, error) {
	var as agent.Agents
	err := as.List(ctx, p, name)
	if err != nil {
		return nil, err
	}
	var list []echo.Map
	for _, a := range as {
		list = append(list, restOfAgent(&a))
	}
	return list, nil
}

func load(ctx context.Context, uuid string) (echo.Map, error) {
	a := new(agent.Agent)
	err := a.GetByUUID(ctx, uuid)
	if err != nil {
		return nil, err
	}
	return restOfAgent(a), nil
}

func delete(ctx context.Context, uuid string) error {
	a := new(agent.Agent)
	a.UUID = uuid
	return a.DeleteByUUID(ctx)
}

func insertByExcel(ctx context.Context, f *multipart.FileHeader) (*bytes.Buffer, bool, error) {
	return agent.InsertByExcel(ctx, f)
}

func (f *agentGroupForm) upsert(ctx context.Context) error {
	r := new(agent.AgentGroup)
	r.Value = f.Value
	r.ID = f.ID

	return r.Upsert(ctx)
}

func loadAgentGroupByID(ctx context.Context, id primitive.ObjectID) (echo.Map, error) {
	r := new(agent.AgentGroup)
	r.ID = id
	if err := r.Load(ctx); err != nil {
		return nil, err
	}

	return restOfAgentGroup(*r), nil
}

func deleteAgentGroupByID(ctx context.Context, id primitive.ObjectID) error {
	r := new(agent.AgentGroup)
	r.ID = id
	return r.Remove(ctx)
}

func agentGroupList(ctx context.Context, p *web.Pagination, search string) ([]echo.Map, error) {
	rs := new(agent.AgentGroups)

	if err := rs.List(ctx, search, p); err != nil {
		return nil, err
	}

	return restOfAgentGroups(*rs), nil
}

func agentLastCall(ctx context.Context) (echo.Map, error) {
	//it's temporary => it's should be handle in frontend
	time.Sleep(500 * time.Millisecond)
	holdTime, err := calldata.TodayCallDateCount(ctx, calldata.HoldCall)
	if err != nil {
		return nil, err
	}

	resp, err := agent.LastCall(ctx)
	if err != nil {
		return nil, err
	}

	return restofAgentLastCall(resp, holdTime), nil
}
