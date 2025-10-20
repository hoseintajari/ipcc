package client

import (
	"company/ipcc/contactCenter/internal/integration/grpc/pb"
	"context"
)

func GetSupervisors(ctx context.Context, ccAgents []string) (*pb.GetSupervisorResponse, error) {
	client := pb.NewUserServiceClient(Client.AAAConn)
	req := &pb.GetSupervisorRequest{
		CcAgents: ccAgents,
	}

	resp, err := client.GetSupervisor(ctx, req)
	return resp, replaceGRPCError(err)
}

func GetAllUser(ctx context.Context, userID string, hasExtension bool, limit, offset int64) (*pb.GetAllUserResponse, error) {

	client := pb.NewUserServiceClient(Client.AAAConn)
	req := pb.GetAllUserRequest{
		UserIds:      []string{userID},
		HasExtension: hasExtension,
		Limit:        limit,
		Offset:       offset,
	}
	resp, err := client.GetAllUser(ctx, &req)

	return resp, replaceGRPCError(err)
}
