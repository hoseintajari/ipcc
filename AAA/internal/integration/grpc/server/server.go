package server

import (
	"company/ipcc/AAA/config"
	"company/ipcc/AAA/internal/integration/grpc/pb"
	"fmt"
	"net"

	"google.golang.org/grpc"
)

type server struct {
	pb.UnimplementedUserServiceServer
	pb.UnimplementedHealthServer
}

// InitGRPCServer starts the gRPC server
func InitGRPCServer() {
	lis, err := net.Listen("tcp", fmt.Sprintf(":%s", config.Get().GRPCPort))
	if err != nil {
		panic("start tcp grpc server error: " + err.Error())
	}
	s := grpc.NewServer()
	pb.RegisterUserServiceServer(s, &server{})
	pb.RegisterHealthServer(s, &server{})
	if err := s.Serve(lis); err != nil {
		panic("start serve grpc server error: " + err.Error())
	}

	return
}
