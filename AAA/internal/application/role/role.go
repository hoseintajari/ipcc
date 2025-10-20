package role

import (
	"company/ipcc/AAA/internal/domain/role"
	"company/ipcc/aecbase/web"
	"context"
)

func (f *form) upsertRole(ctx context.Context) error {
	r := new(role.Role)
	r.Name = f.Name
	r.ID = f.ID
	for _, p := range f.Permissions {
		r.Permissions = append(r.Permissions, role.Permission{Name: p.Name, Actions: p.Actions})
	}
	return r.UpsertRole(ctx)
}

func deleteRole(ctx context.Context, roleID string) error {
	r := new(role.Role)
	r.ID = roleID
	return r.DeleteRole(ctx)
}

func loadRole(ctx context.Context, roleID string) (*role.Role, error) {
	r := new(role.Role)
	r.ID = roleID
	return r, r.Load(ctx)
}

func listRole(ctx context.Context, p *web.Pagination, search string) (*role.Roles, error) {
	rs := new(role.Roles)
	return rs, rs.List(ctx, p, search)
}

func userRoles(ctx context.Context, userID string) (*role.Roles, error) {
	rs := new(role.Roles)
	return rs, rs.UserRoles(ctx, userID)
}

func availableRoles(ctx context.Context, userID string) (role.Roles, role.Roles, error) {

	return role.UserAvailableRoles(ctx, userID)
}

func assigneeRoleToUser(ctx context.Context, userID string, roleID string) error {
	return role.AssigneeRoleToUser(ctx, userID, []string{roleID})
}

func unAssigneeFromUser(ctx context.Context, userID string, roleID string) error {
	return role.UnAssigneeRole(ctx, userID, roleID)
}
