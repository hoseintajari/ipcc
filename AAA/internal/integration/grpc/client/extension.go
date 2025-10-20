package client

import (
	"company/ipcc/AAA/internal/integration/grpc/pb"
	"context"
)

// GetExtensionByID get extension by id
func GetExtensionByID(ctx context.Context, uuid string) (*pb.Extension, error) {
	client := pb.NewContactCenterClient(Client.ContactCenterConn)

	pbEx, err := client.GetExtensionByID(ctx, &pb.ExtensionRequest{Uuid: uuid})

	if err != nil {
		return nil, replaceGRPCError(err)
	}
	return &pb.Extension{
		Uuid:     pbEx.Uuid,
		Number:   pbEx.Number,
		Password: pbEx.Password,
	}, nil
}

func GetUserOpenStatus(ctx context.Context, usersIDs []string) (*pb.UserOpenStatusResponse, error) {
	client := pb.NewContactCenterClient(Client.ContactCenterConn)

	pbUserOpenStatus, err := client.UserOpenStatus(ctx, &pb.UserOpenStatusRequest{UserIds: usersIDs})

	if err != nil {
		return nil, replaceGRPCError(err)
	}
	return &pb.UserOpenStatusResponse{
		UserOpenStatuses: pbUserOpenStatus.UserOpenStatuses,
	}, nil
}

// func CloseLastOpenStatus(ctx context.Context, userID string) error {
// 	client := pb.NewContactCenterClient(Client.ContactCenterConn)

// 	_, err := client.CloseLastOpenStatus(ctx, &pb.CloseLastOpenStatusRequest{UserId: userID})

// 	if err != nil {
// 		return replaceGRPCError(err)
// 	}
// 	return nil
// }

func LoginStaff(ctx context.Context, extension string) error {
	client := pb.NewContactCenterClient(Client.ContactCenterConn)

	_, err := client.LoginStaff(ctx, &pb.LoginStaffRequest{Extension: extension})

	if err != nil {
		return replaceGRPCError(err)
	}
	return nil
}

func LogoutAndEndBreak(ctx context.Context, extension, userID string) error {
	client := pb.NewContactCenterClient(Client.ContactCenterConn)

	_, err := client.LogoutAndEndBreak(ctx, &pb.LogoutAndEndBreakRequest{Extension: extension, UserId: userID})

	if err != nil {
		return replaceGRPCError(err)
	}
	return nil
}

func LoginStaffIfNotLogin(ctx context.Context, extension string) error {
	client := pb.NewContactCenterClient(Client.ContactCenterConn)

	_, err := client.LoginStaffIfNotLogin(ctx, &pb.LoginStaffRequest{Extension: extension})

	if err != nil {
		return replaceGRPCError(err)
	}
	return nil
}
