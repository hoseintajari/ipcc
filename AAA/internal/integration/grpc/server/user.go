package server

import (
	"company/ipcc/AAA/internal/domain/user"
	"company/ipcc/AAA/internal/integration/grpc/pb"
	"context"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

func (server) GetSupervisor(ctx context.Context, input *pb.GetSupervisorRequest) (*pb.GetSupervisorResponse, error) {
	users := new(user.Users)

	if err := users.GetSupervisors(ctx, input.CcAgents); err != nil {
		return nil, err
	}
	resp := []*pb.SupervisorInfo{}
	for _, u := range *users {
		resp = append(resp, &pb.SupervisorInfo{
			SupervisorID:       u.SupervisorUserID.Hex(),
			SupervisorFullname: u.SupervisorFullName,
			UserID:             u.ID.Hex(),
			UserFullname:       u.FullName,
			AgentUUID:          u.AgentUUID,
		})
	}

	return &pb.GetSupervisorResponse{
		Supervisors: resp,
	}, nil

}

func (server) GetAllUser(ctx context.Context, input *pb.GetAllUserRequest) (*pb.GetAllUserResponse, error) {
	users := new(user.Users)

	userIDs := []primitive.ObjectID{}
	for _, idStr := range input.UserIds {
		id, err := primitive.ObjectIDFromHex(idStr)
		if err == nil {
			userIDs = append(userIDs, id)
		}
	}
	totalCount, err := users.ListForContactCenter(ctx, userIDs, input.HasExtension, input.Limit, input.Offset)
	if err != nil {
		return nil, err
	}

	resp := []*pb.User{}

	for _, u := range *users {
		resp = append(resp, &pb.User{
			Fullname:           u.FullName,
			Id:                 u.ID.Hex(),
			ExtensionUUID:      u.ExtensionUUID,
			SupervisorUserID:   u.SupervisorUserID.Hex(),
			SupervisorFullname: u.SupervisorFullName,
			AgentUUID:          u.AgentUUID,
			Extension:          u.ExtensionNumber,
		})
	}

	return &pb.GetAllUserResponse{
		Users:      resp,
		TotalCount: totalCount,
	}, nil
}
