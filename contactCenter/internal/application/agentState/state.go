package agentstate

import (
	"company/ipcc/contactCenter/internal/domain/extension"
	"context"
)

func doToggleState(ctx context.Context, queueExtension, queueName string) error {
	return extension.ToggleState(ctx, queueExtension, queueName)
}

func doLogoutFromQueue(ctx context.Context, userExtension, queueExtension, queueName string) error {
	return extension.LogoutFromQueue(ctx, userExtension, queueExtension, queueName)
}
