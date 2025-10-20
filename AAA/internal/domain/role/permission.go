package role

import (
	"company/ipcc/aecbase/access"
	"context"
)

// PermissionList returns the list of permissions.
func PermissionList(ctx context.Context) []string {
	return access.IPCCPermissionList()
}

// ActionList returns the list of actions.
func ActionList(ctx context.Context) []string {
	return access.IPCCActionList()
}
