package server

import (
	"company/ipcc/contactCenter/internal/domain/agent"
	"company/ipcc/contactCenter/internal/integration/grpc/pb"
	"context"
)

func (server) CreateAgent(ctx context.Context, input *pb.CreateAgentRequest) (*pb.CreateAgentResponse, error) {
	a := new(agent.Agent)
	a.AgentName = input.AgentName
	a.AgentContact = input.Extension
	a.UserID = input.UserId

	err := a.Upsert(ctx)

	return &pb.CreateAgentResponse{AgentUUID: a.UUID}, err
}

func (server) UpsertAgent(ctx context.Context, input *pb.UpsertAgentRequest) (*pb.UpsertAgentResponse, error) {
	a := new(agent.Agent)
	a.LoadAgentByExtension(ctx, input.Extension)
	a.AgentName = input.AgentName
	a.AgentContact = input.Extension
	a.UserID = input.UserId
	a.RemoveOldUserID(ctx)
	err := a.Upsert(ctx)
	if err != nil {
		return nil, err
	}

	return &pb.UpsertAgentResponse{AgentUUID: a.UUID}, err
}

func (server) RemoveAgent(ctx context.Context, input *pb.RemoveAgentRequest) (*pb.RemoveAgentResponse, error) {

	a := new(agent.Agent)
	a.UUID = input.AgentUUID

	err := a.DeleteByUUID(ctx)

	return &pb.RemoveAgentResponse{}, err
}
