package role

import (
	"company/ipcc/aecbase/casbin"
	"company/ipcc/aecbase/errors"
	"company/ipcc/aecbase/web"
	"context"

	"strings"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// Role :Role struct
type Role struct {
	Name        string       `json:"name"`
	ID          string       `json:"id"`
	Permissions []Permission `json:"permissions"`
}

// Permission :Permission struct
type Permission struct {
	Name    string   `json:"name"`
	Actions []string `json:"actions"`
}

// Roles : array of Role
type Roles []Role

// UpsertRole : Upsert role
func (r *Role) UpsertRole(ctx context.Context) error {

	if r.isDuplicate() {
		return errors.New(errors.DuplicateRoleName)
	}

	if r.ID != "" {
		if err := r.DeleteRole(ctx); err != nil {
			return errors.NewByError(err)
		}

	}
	if r.ID == "" {
		r.ID = primitive.NewObjectID().Hex()

	}

	for _, p := range r.Permissions {
		for _, a := range p.Actions {
			_, err := casbin.GetCasbin().AddPolicy(r.ID, p.Name, a, r.Name)
			if err != nil {
				return errors.NewByError(err)
			}
		}

	}

	return nil
}

// DeleteRole : Delete role
func (r *Role) DeleteRole(ctx context.Context) error {
	ps := casbin.GetCasbin().GetFilteredPolicy(0, r.ID)
	if len(ps) > 0 {
		for _, p := range ps {
			if _, err := casbin.GetCasbin().RemovePolicy(p); err != nil {
				return errors.NewByError(err)
			}
		}

	}

	return nil
}

// Load : load role by name
func (r *Role) Load(ctx context.Context) error {
	roles := casbin.GetCasbin().GetFilteredPolicy(0, r.ID)
	permissionMap := make(map[string]*Permission)
	for _, role := range roles {
		if len(role) < 4 {
			continue
		}

		r.Name = role[3]
		r.ID = role[0]

		perm, exists := permissionMap[role[1]]
		if !exists {
			perm = &Permission{Name: role[1]}
			permissionMap[role[1]] = perm
		}

		// Add the action to the permission
		perm.Actions = append(perm.Actions, role[2])
	}

	for _, perm := range permissionMap {
		r.Permissions = append(r.Permissions, *perm)
	}

	if len(r.Permissions) == 0 {
		return errors.New(errors.RoleNotFound)
	}

	return nil
}

// List : list all roles
func (rs *Roles) List(ctx context.Context, p *web.Pagination, search string) error {
	policies := casbin.GetCasbin().GetPolicy()
	roleMap := make(map[string]Role)

	for _, policy := range policies {
		if len(policy) < 4 {
			continue
		}

		if search != "" && !strings.Contains(policy[3], search) {
			continue
		}

		// Get the role from the map, or create a new one if it doesn't exist
		role, exists := roleMap[policy[0]]
		if !exists {
			role = Role{Name: policy[3], ID: policy[0]}
		}

		// Get the permission from the role, or create a new one if it doesn't exist

		perm := Permission{Name: policy[1]}

		// Add the action to the permission
		perm.Actions = append(perm.Actions, policy[2])
		isExist := false
		for i := range role.Permissions {
			if role.Permissions[i].Name == policy[1] {
				role.Permissions[i].Actions = append(role.Permissions[i].Actions, policy[2])
				isExist = true
				break
			}
		}

		if !isExist {
			role.Permissions = append(role.Permissions, perm)
		}

		roleMap[policy[0]] = role

	}

	for _, role := range roleMap {
		*rs = append(*rs, role)
	}

	p.TotalCount = int64(len(*rs))
	// Pagination logic
	endIndex := p.Offset + p.PageSize
	if endIndex > len(*rs) {
		endIndex = len(*rs)
	}
	if p.Offset > endIndex {
		p.Offset = endIndex
	}
	*rs = (*rs)[p.Offset:endIndex]

	return nil
}

// AssigneeRoleToUser : Assignee role to user
func AssigneeRoleToUser(ctx context.Context, userID string, roleIDs []string) error {
	for _, r := range roleIDs {
		tmp := new(Role)
		tmp.ID = r
		if err := tmp.Load(ctx); err != nil {
			return errors.New(errors.RoleNotExist)
		}
		_, err := casbin.GetCasbin().AddGroupingPolicy(userID, r)
		if err != nil {
			return errors.NewByError(err)
		}
	}
	return nil
}

// UpsertUserRoles : Upsert user roles
func UpsertUserRoles(ctx context.Context, userID string, roleIDs []string) error {
	rs := new(Roles)

	if err := rs.UserRoles(ctx, userID); err != nil {
		return errors.NewByError(err)
	}

	for _, r := range *rs {
		casbin.GetCasbin().RemoveGroupingPolicy(userID, r.ID)
	}

	if len(roleIDs) == 0 {
		return nil
	}
	if err := AssigneeRoleToUser(ctx, userID, roleIDs); err != nil {
		return errors.NewByError(err)

	}
	return nil
}

// UnAssigneeRole : Remove role from user
func UnAssigneeRole(ctx context.Context, userID, roleID string) error {
	tmp := new(Role)
	tmp.ID = roleID
	if err := tmp.Load(ctx); err != nil {
		return errors.New(errors.RoleNotExist)
	}
	_, err := casbin.GetCasbin().RemoveGroupingPolicy(userID, roleID)
	if err != nil {
		return errors.NewByError(err)
	}
	return nil

}

// UserRoles : Get user roles
func (rs *Roles) UserRoles(ctx context.Context, userID string) error {
	roleIDs, err := casbin.GetCasbin().GetRolesForUser(userID)
	if err != nil {
		return errors.NewByError(err)
	}

	for _, id := range roleIDs {
		if id == "" {
			continue
		}
		policies := casbin.GetCasbin().GetFilteredPolicy(0, id)
		roleMap := make(map[string]Role)
		for _, policy := range policies {
			if len(policy) < 4 {
				continue
			}

			// Get the role from the map, or create a new one if it doesn't exist
			role, exists := roleMap[policy[0]]
			if !exists {
				role = Role{Name: policy[3], ID: policy[0]}
			}

			// Get the permission from the role, or create a new one if it doesn't exist

			perm := Permission{Name: policy[1]}

			// Add the action to the permission
			perm.Actions = append(perm.Actions, policy[2])
			isExist := false
			for i := range role.Permissions {
				if role.Permissions[i].Name == policy[1] {
					role.Permissions[i].Actions = append(role.Permissions[i].Actions, policy[2])
					isExist = true
					break
				}
			}

			if !isExist {
				role.Permissions = append(role.Permissions, perm)
			}

			roleMap[policy[0]] = role

		}
		for _, role := range roleMap {
			*rs = append(*rs, role)
		}
	}

	return nil
}

// UserAvailableRoles : Get user roles and can has roles
func UserAvailableRoles(ctx context.Context, userID string) (Roles, Roles, error) {

	var availableRoles Roles
	var userRoles Roles

	if err := userRoles.UserRoles(ctx, userID); err != nil {
		return nil, nil, errors.NewByError(err)
	}

	policies := casbin.GetCasbin().GetPolicy()
	roleMap := make(map[string]Role)

	for _, policy := range policies {
		if len(policy) < 4 {
			continue
		}

		if roleExist(userRoles, policy[0]) {
			continue
		}

		// Get the role from the map, or create a new one if it doesn't exist
		role, exists := roleMap[policy[0]]
		if !exists {
			role = Role{Name: policy[3], ID: policy[0]}
		}

		// Get the permission from the role, or create a new one if it doesn't exist

		perm := Permission{Name: policy[1]}

		// Add the action to the permission
		perm.Actions = append(perm.Actions, policy[2])
		isExist := false
		for i := range role.Permissions {
			if role.Permissions[i].Name == policy[1] {
				role.Permissions[i].Actions = append(role.Permissions[i].Actions, policy[2])
				isExist = true
				break
			}
		}

		if !isExist {
			role.Permissions = append(role.Permissions, perm)
		}

		roleMap[policy[0]] = role

	}

	for _, role := range roleMap {
		availableRoles = append(availableRoles, role)
	}

	return userRoles, availableRoles, nil
}

func roleExist(roles Roles, roleID string) bool {
	for _, role := range roles {
		if role.ID == roleID {
			return true
		}
	}
	return false
}

func (r *Role) isDuplicate() bool {
	roles := casbin.GetCasbin().GetFilteredPolicy(3, r.Name)

	for _, role := range roles {
		if role[0] != r.ID {
			return true
		}
	}

	return false
}
