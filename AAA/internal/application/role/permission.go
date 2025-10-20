package role

import (
	"company/ipcc/AAA/internal/domain/role"
	"context"
)

func getPermission(ctx context.Context) []string {
	return role.PermissionList(ctx)
}

func getAction(ctx context.Context) []string {
	return role.ActionList(ctx)
}
