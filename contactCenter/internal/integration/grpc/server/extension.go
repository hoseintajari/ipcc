package server

import (
	"company/ipcc/contactCenter/internal/domain/extension"
	"company/ipcc/contactCenter/internal/integration/grpc/pb"
	"context"

	"google.golang.org/protobuf/types/known/timestamppb"
)

// GetExtensionByID get extension by id
func (s *server) GetExtensionByID(ctx context.Context, in *pb.ExtensionRequest) (*pb.Extension, error) {
	ex := new(extension.Extension)
	ex.UUID = in.GetUuid()
	if err := ex.LoadByExtensionOrUUID(ctx); err != nil {
		return nil, err
	}
	return &pb.Extension{Uuid: ex.UUID, Number: ex.Extension, Password: ex.Password}, nil
}

// GetExtensionByID get extension by id
func (s *server) UserOpenStatus(ctx context.Context, in *pb.UserOpenStatusRequest) (*pb.UserOpenStatusResponse, error) {
	ahs := new(extension.UserStatusHistories)

	if err := ahs.LastStatus(ctx, in.UserIds); err != nil {
		return nil, err
	}
	statuses := []*pb.UserOpenStatusResponse_UserOpenStatus{}

	for i := 0; i < len(*ahs); i++ {
		statuses = append(statuses, &pb.UserOpenStatusResponse_UserOpenStatus{
			UserId:      (*ahs)[i].UserID,
			Reason:      (*ahs)[i].Reason,
			Type:        (*ahs)[i].Type,
			RequestTime: timestamppb.New((*ahs)[i].RequestTime),
			Start:       timestamppb.New((*ahs)[i].Start),
			End:         timestamppb.New((*ahs)[i].End),
		})
	}

	resp := &pb.UserOpenStatusResponse{
		UserOpenStatuses: statuses,
	}
	return resp, nil

}

// CloseLastOpenStatus close leave or busy status
func (s *server) CloseLastOpenStatus(ctx context.Context, in *pb.CloseLastOpenStatusRequest) (*pb.ColseLastOpenStatusResponse, error) {

	err := extension.CloseLastStatusIfExist(ctx, in.UserId)
	return &pb.ColseLastOpenStatusResponse{}, err

}

func (s *server) LoginStaff(ctx context.Context, in *pb.LoginStaffRequest) (*pb.LoginStaffResponse, error) {

	if err := extension.Login(ctx, in.GetExtension()); err != nil {
		return nil, err
	}
	return &pb.LoginStaffResponse{}, nil
}

func (s *server) LogoutAndEndBreak(ctx context.Context, in *pb.LogoutAndEndBreakRequest) (*pb.LogoutAndBreakResponse, error) {
	err := extension.CloseLastStatusIfExist(ctx, in.UserId)
	if err != nil {
		return nil, err
	}
	if err = extension.LogoutFromAllQueueIfExist(ctx, in.Extension); err != nil {
		return nil, err
	}
	if err := extension.Logout(ctx, in.GetExtension()); err != nil {
		return nil, err
	}
	return &pb.LogoutAndBreakResponse{}, nil
}

func (s *server) LoginStaffIfNotLogin(ctx context.Context, in *pb.LoginStaffRequest) (*pb.LoginStaffResponse, error) {
	if err := extension.LoginIfNot(ctx, in.GetExtension()); err != nil {
		return nil, err
	}
	return &pb.LoginStaffResponse{}, nil
}
