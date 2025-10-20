package client

import (
	"company/ipcc/AAA/internal/integration/grpc/pb"
	"context"
)

// HealthCheck check health
func HealthCheck(ctx context.Context, in *pb.HealthCheckRequest) error {
	client := pb.NewHealthClient(Client.ContactCenterConn)
	_, err := client.Check(ctx, in)
	if err != nil {
		return err
	}
	return nil
}
