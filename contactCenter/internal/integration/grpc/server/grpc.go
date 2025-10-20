package server

import (
	"company/ipcc/contactCenter/config"
	"company/ipcc/contactCenter/internal/integration/grpc/pb"
	"fmt"
	"net"

	"google.golang.org/grpc"
)

type server struct {
	pb.UnimplementedContactCenterServer
	pb.UnimplementedHealthServer
	pb.UnimplementedAgentServiceServer
}

// InitGRPCServer starts the gRPC server
func InitGRPCServer() error {
	lis, err := net.Listen("tcp", fmt.Sprintf(":%s", config.Get().GRPCPort))
	if err != nil {
		panic("start tcp grpc server error: " + err.Error())
	}
	s := grpc.NewServer()
	pb.RegisterContactCenterServer(s, &server{})
	pb.RegisterHealthServer(s, &server{})
	pb.RegisterAgentServiceServer(s, &server{})
	if err := s.Serve(lis); err != nil {
		panic("start serve grpc server error: " + err.Error())
	}

	return nil
}
