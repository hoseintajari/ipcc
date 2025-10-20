package client

import (
	"company/ipcc/contactCenter/internal/integration/grpc/pb"
	"context"
)

// HealthCheck check health
func HealthCheck(ctx context.Context, in *pb.HealthCheckRequest) error {
	client := pb.NewHealthClient(Client.AAAConn)
	_, err := client.Check(ctx, in)
	if err != nil {
		return err
	}
	return nil
}
