package subject

import (
	"company/ipcc/aecbase/errors"
	"company/ipcc/aecbase/jwt"
	"company/ipcc/ticketing/internal/domain/subject"
	"context"

	"github.com/labstack/echo/v4"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func restSubject(list *subject.L1Slice, user *jwt.UserToken) []echo.Map {
	resp := make([]echo.Map, 0)

	for _, l := range *list {
		if userHasAccessToSubject(l.RolesCode, user.Roles) {
			resp = append(resp, restL1(l, user.Roles))

		}
	}

	return resp
}

func restL1(l1 subject.L1, userRoles []string) echo.Map {
	return echo.Map{
		"id":          l1.ID,
		"title":       l1.Title,
		"description": l1.Description,
		"type":        l1.Type,
		"attachment":  l1.Attachment,
		"icon":        l1.Icon,
		"code":        l1.Code,
		"priority":    l1.Priority,
		"rolesCode":   l1.RolesCode,
		"children":    restSliceL2(l1.Children, l1.ID, userRoles),
		"level":       1,
	}
}

func restSliceL2(l2 subject.L2Slice, parentID primitive.ObjectID, userRoles []string) []echo.Map {
	resp := make([]echo.Map, 0)

	for _, l := range l2 {
		if userHasAccessToSubject(l.RolesCode, userRoles) {
			resp = append(resp, restL2(l, parentID, userRoles))

		}
	}

	return resp
}

func restL2(l2 subject.L2, parentID primitive.ObjectID, userRoles []string) echo.Map {
	return echo.Map{
		"id":              l2.ID,
		"title":           l2.Title,
		"description":     l2.Description,
		"issueTypeId":     l2.IssueTypeID,
		"agentRole":       l2.AgentRoleCode,
		"attachment":      l2.Attachment,
		"icon":            l2.Icon,
		"code":            l2.Code,
		"priority":        l2.Priority,
		"children":        restSliceL3(l2.Children, parentID, l2.ID),
		"level":           2,
		"parentL1":        parentID,
		"rolesCode":       l2.RolesCode,
		"actionGroup":     l2.ActionGroups,
		"isGeneralTicket": l2.IsGeneralTicket,
	}
}

func restSliceL3(l3 subject.L3Slice, parentL1ID, parentL2ID primitive.ObjectID) []echo.Map {
	resp := make([]echo.Map, 0)

	for _, l := range l3 {
		resp = append(resp, restL3(l, parentL1ID, parentL2ID))

	}

	return resp
}

func restL3(l3 subject.L3, parentL1ID, parentL2ID primitive.ObjectID) echo.Map {
	return echo.Map{
		"id":          l3.ID,
		"title":       l3.Title,
		"code":        l3.Code,
		"description": l3.Description,
		"attachment":  l3.Attachment,
		"icon":        l3.Icon,
		"level":       3,
		"priority":    l3.Priority,
		"parentL1":    parentL1ID,
		"parentL2":    parentL2ID,
	}
}

func userHasAccessToSubject(subjectRoles, userRoles []string) bool {
	if len(subjectRoles) == 0 {
		return true
	}

	for _, r := range subjectRoles {
		if checkArray(r, userRoles) {
			return true
		}
	}

	return false
}

func checkArray(key string, keys []string) bool {
	for _, k := range keys {
		if k == key {
			return true
		}
	}
	return false
}
func (f *subjectForm) saveL1(ctx context.Context) error {
	s := new(subject.L1)
	id, err := primitive.ObjectIDFromHex(f.ID)

	if err == nil {
		if err := s.LoadByID(ctx, id); err != nil {
			return err
		}
	}

	if f.Type == "" {
		return errors.New(errors.TicketRequired)
	}

	s.Title = f.Title
	s.Description = f.Description
	s.Type = f.Type
	s.Icon = f.Icon
	s.Attachment = subject.Attachment{Description: f.Attachment.Description, Files: f.Attachment.Files}
	s.Priority = f.Priority
	s.RolesCode = f.RolesCode

	return s.Save(ctx)
}

func deleteL1(ctx context.Context, idstr string) error {
	id, err := primitive.ObjectIDFromHex(idstr)
	if err != nil {
		return err
	}

	return subject.DeleteL1(ctx, id)
}

func (f *subjectForm) saveL2(ctx context.Context, parentl1 string) error {
	parentL1ID, err := primitive.ObjectIDFromHex(parentl1)
	if err != nil {
		return err
	}
	if f.IssueTypeID == "" {
		return errors.New(errors.IssueTypeRequired)
	}

	id, err := primitive.ObjectIDFromHex(f.ID)
	s := new(subject.L2)

	if err == nil {
		if err := s.LoadByID(ctx, parentL1ID, id); err != nil {
			return err
		}
	}

	s.Title = f.Title
	s.Description = f.Description
	s.IssueTypeID = f.IssueTypeID
	s.Icon = f.Icon
	s.Attachment = subject.Attachment{Description: f.Attachment.Description, Files: f.Attachment.Files}
	s.AgentRoleCode = f.AgentRoleCode
	s.RolesCode = f.RolesCode
	s.Priority = f.Priority
	s.ActionGroups = f.ActionGroups
	s.IsGeneralTicket = f.IsGeneralTicket

	return s.Save(ctx, parentL1ID)
}

func deleteL2(ctx context.Context, parentidstr, idstr string) error {
	id, err := primitive.ObjectIDFromHex(idstr)
	if err != nil {
		return err
	}
	parentID, err := primitive.ObjectIDFromHex(parentidstr)
	if err != nil {
		return err
	}

	return subject.DeleteL2(ctx, parentID, id)
}

func (f *subjectForm) saveL3(ctx context.Context, parentl1, parentl2 string) error {
	parentL1ID, err := primitive.ObjectIDFromHex(parentl1)
	if err != nil {
		return err
	}
	parentL2ID, err := primitive.ObjectIDFromHex(parentl2)
	if err != nil {
		return err
	}

	id, err := primitive.ObjectIDFromHex(f.ID)
	s := new(subject.L3)

	if err == nil {
		if err := s.LoadByID(ctx, parentL1ID, parentL2ID, id); err != nil {
			return err
		}
	}

	s.Title = f.Title
	s.Description = f.Description
	s.Icon = f.Icon
	s.Attachment = subject.Attachment{Description: f.Attachment.Description, Files: f.Attachment.Files}
	s.Priority = f.Priority

	return s.Save(ctx, parentL1ID, parentL2ID)
}

func deleteL3(ctx context.Context, parentl1str, parentl2str, idstr string) error {
	id, err := primitive.ObjectIDFromHex(idstr)
	if err != nil {
		return err
	}
	parentl1ID, err := primitive.ObjectIDFromHex(parentl1str)
	if err != nil {
		return err
	}
	parentl2ID, err := primitive.ObjectIDFromHex(parentl2str)
	if err != nil {
		return err
	}

	return subject.DeleteL3(ctx, parentl1ID, parentl2ID, id)
}

func subjectList(ctx context.Context, user *jwt.UserToken, typ string) ([]echo.Map, error) {
	list := new(subject.L1Slice)

	if err := list.LoadAll(ctx, typ); err != nil {
		return nil, err
	}

	return restSubject(list, user), nil
}
