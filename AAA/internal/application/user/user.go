package user

import (
	"company/ipcc/AAA/internal/domain/role"
	"company/ipcc/AAA/internal/domain/user"
	"company/ipcc/aecbase/web"
	"context"
	"time"

	"github.com/labstack/echo/v4"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// ToEntity converts the CreateUser struct to a user entity.
// It returns a pointer to the user entity.
func (f *CreateUser) ToEntity() *user.User {
	return &user.User{
		FullName:             f.FullName,
		Email:                f.Email,
		MobileNumber:         f.MobileNumber,
		Password:             f.Password,
		ExtensionUUID:        f.ExtensionUUID,
		IsScreenRecordEnable: f.IsScreenRecordEnable,
		SupervisorFullName:   f.SupervisorFullName,
		SupervisorUserID:     f.SuperVisorUserID,
		AgentGroupID:         f.AgentGroupID,
		AgentGroup:           f.AgentGroup,
	}
}

// ToEntity converts the UpdateUser struct to a user entity.
// It returns a pointer to the user entity.
func (f *UpdateUser) ToEntity(v *user.User) {
	v.FullName = f.FullName
	v.Email = f.Email
	v.MobileNumber = f.MobileNumber
	v.Password = f.Password
	v.ExtensionUUID = f.ExtensionUUID
	if f.IsScreenRecordEnable != nil {
		v.IsScreenRecordEnable = *f.IsScreenRecordEnable
	}
	v.SupervisorFullName = f.SupervisorFullName
	v.SupervisorUserID = f.SuperVisorUserID
	v.AgentGroup = f.AgentGroup
	v.AgentGroupID = f.AgentGroupID

}

func usersRest(vs *user.Users, statuses []user.AgentOpenStatus) []echo.Map {
	resp := make([]echo.Map, 0)
	for _, v := range *vs {
		statues := findStatus(v.ID.Hex(), statuses)
		resp = append(resp, userRest(v, statues))
	}
	return resp
}

func userRest(v user.User, status *user.AgentOpenStatus) echo.Map {
	resp := echo.Map{
		"email":                v.Email,
		"id":                   v.ID,
		"mobileNumber":         v.MobileNumber,
		"createdAt":            v.CreatedAt,
		"lastLogin":            v.LastLogin,
		"isAdmin":              v.IsAdmin,
		"fullname":             v.FullName,
		"extensionUUID":        v.ExtensionUUID,
		"isScreenRecordEnable": v.IsScreenRecordEnable,
		"supervisorFullname":   v.SupervisorFullName,
		"supervisorUserId":     v.SupervisorUserID,
		"agentGroup":           v.AgentGroup,
		"agentGroupId":         v.AgentGroupID,
		"agentUUID":            v.AgentUUID,
		"extensionNumber":      v.ExtensionNumber,
	}

	if status != nil {
		if status.Duration == 0 {
			status.Duration = int64(time.Since(status.Start).Seconds())
		}
	}

	resp["openStatus"] = status

	return resp
}
func findStatus(userID string, statuses []user.AgentOpenStatus) *user.AgentOpenStatus {
	for _, v := range statuses {
		if v.UserID == userID {
			return &v
		}
	}
	return nil
}
func (f *CreateUser) create(ctx context.Context) (string, error) {
	u := f.ToEntity()
	return u.Create(ctx)
}

func (f *UpdateUser) update(ctx context.Context) error {

	v := new(user.User)

	if err := v.FindByID(ctx, f.ID); err != nil {
		return err
	}

	f.ToEntity(v)

	if err := v.UpdateUser(ctx); err != nil {
		return err
	}

	return nil
}

func list(ctx context.Context, pagination *web.Pagination, search string) ([]echo.Map, error) {

	vs := new(user.Users)

	err := vs.List(ctx, pagination, search)
	if err != nil {
		return nil, err
	}

	openStatuses, err := vs.GetOpenStatus(ctx)
	if err != nil {
		return nil, err
	}

	return usersRest(vs, openStatuses), nil
}

func delete(ctx context.Context, id string) error {

	bsonID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return err
	}

	v := new(user.User)
	v.ID = bsonID

	return v.Delete(ctx)
}

func info(ctx context.Context, userID primitive.ObjectID) (echo.Map, error) {
	v := new(user.User)
	number, p, err := v.FindUserAndExtensionByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	rest := userRest(*v, nil)
	rest["extensionNumber"] = number
	rest["extensionP"] = p

	return rest, nil
}

func userRoles(ctx context.Context, userID string) (role.Roles, error) {
	roles := new(role.Roles)

	err := roles.UserRoles(ctx, userID)
	return *roles, err
}

func assigneRoleToUser(ctx context.Context, userID string, roleIDs []string) error {
	return role.UpsertUserRoles(ctx, userID, roleIDs)
}

func loadUserByID(ctx context.Context, id primitive.ObjectID) (*user.User, error) {
	v := new(user.User)
	err := v.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}

	return v, nil
}

func (f ChangePasswordByAdmin) changePassword(ctx context.Context, u *user.User) error {
	return u.ChangePassword(ctx, f.Password)
}

func toggleScreenRecord(ctx context.Context, id primitive.ObjectID) error {
	u := new(user.User)

	u.ID = id

	return u.UpdateScreenRecord(ctx)
}

func (f *ChangePassword) changePassword(ctx context.Context, id string) error {
	v := new(user.User)
	v.ID, _ = primitive.ObjectIDFromHex(id)

	return v.ChangePassword(ctx, f.Password)
}
