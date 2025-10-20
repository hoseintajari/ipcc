package extension

import (
	"bytes"
	"company/ipcc/aecbase/web"
	"company/ipcc/contactCenter/internal/domain/extension"
	"context"
	"mime/multipart"

	"github.com/labstack/echo/v4"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func restOfAgentState(e *extension.AgentState) echo.Map {
	return echo.Map{
		"leavingDuration":   e.LeaveDuration,
		"overLeaveTime":     e.OverLeaveTime,
		"overLeaveDuration": e.OverLeaveDuration,
		"loginDuration":     e.LoginDuration,
	}
}

func (f *form) upsertExtension(ctx context.Context) error {
	e := new(extension.Extension)
	e.UUID = f.UUID
	e.Extension = f.Extension
	e.Password = f.Password
	if e.UUID != "" {
		tmp := new(extension.Extension)
		tmp.UUID = f.UUID
		if err := tmp.LoadByExtensionOrUUID(ctx); err != nil {
			return err
		}
		if e.Password == "" {
			e.Password = tmp.Password
		}
	}

	e.CallTimeout = f.CallTimeout
	e.HoldMusic = f.HoldMusic
	e.Enabled = f.Enabled
	e.Description = f.Description
	return e.Upsert(ctx)
}

func deleteExtension(ctx context.Context, uuid string) error {
	e := new(extension.Extension)
	e.UUID = uuid
	return e.Delete(ctx)
}

func getExtension(ctx context.Context, uuid string) (echo.Map, error) {
	e := new(extension.Extension)
	e.UUID = uuid
	if err := e.LoadByExtensionOrUUID(ctx); err != nil {
		return nil, err
	}

	return restExtension(e), nil
}

func listExtensions(ctx context.Context, p *web.Pagination, number string) ([]echo.Map, error) {
	es := new(extension.Extensions)
	err := es.List(ctx, p, number)
	if err != nil {
		return nil, err
	}

	var res []echo.Map
	for _, e := range *es {
		res = append(res, restExtension(&e))
	}

	return res, nil
}

func toggleExtensionStatus(ctx context.Context, uuid string) error {
	e := new(extension.Extension)
	e.UUID = uuid
	return e.ToggleStatus(ctx)
}

func insertMany(ctx context.Context, f *multipart.FileHeader) (*bytes.Buffer, bool, error) {
	return extension.InsertMany(ctx, f)
}

func (f *doBusyForm) insertHistory(ctx context.Context) error {
	us := new(extension.UserStatusHistory)

	us.Reason = f.Reason
	us.ReasonID = f.ReasonID
	us.Type = f.Type
	return us.InsertLeaveOrBusy(ctx)
}

func idleUser(ctx context.Context) error {

	return extension.EndBusyStatus(ctx)
}

func getLastStatus(ctx context.Context) (echo.Map, bool, error) {
	us := new(extension.UserStatusHistory)

	ok, err := us.UserOpenBusyOrLeaveHistory(ctx)

	return restOfHistory(us), ok, err

}

func (f *reasonForm) upsert(ctx context.Context) error {
	r := new(extension.Reason)
	r.Type = f.Type
	r.Value = f.Value
	r.ID = f.ID

	return r.Upsert(ctx)
}

func loadReasonByID(ctx context.Context, id primitive.ObjectID) (echo.Map, error) {
	r := new(extension.Reason)
	r.ID = id
	if err := r.Load(ctx); err != nil {
		return nil, err
	}

	return restOfReason(*r), nil
}

func deleteReasonByID(ctx context.Context, id primitive.ObjectID) error {
	r := new(extension.Reason)
	r.ID = id
	return r.Remove(ctx)
}

func reasonList(ctx context.Context, p *web.Pagination, search, tYpe string) ([]echo.Map, error) {
	rs := new(extension.Reasons)

	if err := rs.List(ctx, search, tYpe, p); err != nil {
		return nil, err
	}

	return restOfReasons(*rs), nil
}

func userRemainingLeavingTime(ctx context.Context) (echo.Map, error) {

	resp, err := extension.UserRemainingLeavingTime(ctx)
	if err != nil {
		return nil, err
	}

	return restOfAgentState(resp), nil
}

func (f *doBusyFormByAdmin) insertHistoryByAdmin(ctx context.Context) error {
	us := new(extension.UserStatusHistory)

	us.Reason = f.Reason
	us.ReasonID = f.ReasonID
	us.Type = f.Type
	return us.InsertLeaveOrBusyByAdmin(ctx, f.UserExtension)
}

func idleByAdmin(ctx context.Context, userExtension string) error {

	return extension.EndBusyStatusByAdmin(ctx, userExtension)
}

func userWorkingDuration(ctx context.Context) (int64, bool, error) {

	duration, isLogin, err := extension.UserWorkingDuration(ctx)
	if err != nil {
		return 0, false, err
	}

	return duration, isLogin, nil
}
