package client

import (
	"company/ipcc/AAA/config"
	"company/ipcc/aecbase/errors"
	"strings"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

// Client is a grpc client
type client struct {
	ContactCenterConn *grpc.ClientConn
}

// Client is a grpc client
var Client *client

// NewClient creates a new grpc client
func NewClient() error {
	conn, err := grpc.NewClient(config.Get().ContactCenterGRPC, grpc.WithBlock(), grpc.WithTransportCredentials(insecure.NewCredentials()))

	if err != nil {
		return err
	}

	Client = &client{
		ContactCenterConn: conn,
	}

	return nil

}

func replaceGRPCError(err error) error {
	if err == nil {
		return nil
	}

	return errors.New(strings.ReplaceAll(err.Error(), "rpc error: code = Unknown desc = ", ""))
}
