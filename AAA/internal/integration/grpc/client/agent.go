package client

import (
	"company/ipcc/AAA/internal/integration/grpc/pb"
	"context"
)

func CreateAgent(ctx context.Context, fullname, userID, extension string) (*pb.CreateAgentResponse, error) {
	client := pb.NewAgentServiceClient(Client.ContactCenterConn)
	req := &pb.CreateAgentRequest{
		AgentName: fullname,
		Extension: extension,
		UserId:    userID,
	}
	resp, err := client.CreateAgent(ctx, req)
	return resp, replaceGRPCError(err)
}

func UpsertAgent(ctx context.Context, fullname, userID, extension string) (*pb.UpsertAgentResponse, error) {
	client := pb.NewAgentServiceClient(Client.ContactCenterConn)
	req := &pb.UpsertAgentRequest{
		AgentName: fullname,
		Extension: extension,
		UserId:    userID,
	}
	resp, err := client.UpsertAgent(ctx, req)
	return resp, replaceGRPCError(err)

}

func RemoveAgent(ctx context.Context, uuid string) (*pb.RemoveAgentResponse, error) {
	client := pb.NewAgentServiceClient(Client.ContactCenterConn)
	req := &pb.RemoveAgentRequest{
		AgentUUID: uuid,
	}
	resp, err := client.RemoveAgent(ctx, req)
	return resp, replaceGRPCError(err)

}

func LoginToQueue(ctx context.Context, userID, extensionNumber string) error {
	client := pb.NewAgentServiceClient(Client.ContactCenterConn)
	req := &pb.LoginToMyQueuesRequest{
		UserId:          userID,
		ExtensionNumber: extensionNumber,
	}

	_, err := client.LoginToMyQueues(ctx, req)
	return replaceGRPCError(err)
}
