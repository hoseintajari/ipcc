package server

import (
	"company/ipcc/contactCenter/internal/integration/grpc/pb"
	"context"
)

func (s *server) Check(context.Context, *pb.HealthCheckRequest) (*pb.HealthCheckResponse, error) {
	return &pb.HealthCheckResponse{Status: "up"}, nil
}
