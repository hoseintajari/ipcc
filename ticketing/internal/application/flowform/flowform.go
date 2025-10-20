package flowform

import (
	"company/ipcc/aecbase/errors"
	"company/ipcc/ticketing/internal/domain/flowform"
	"context"

	"github.com/labstack/echo/v4"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func restFlow(flows *flowform.FlowForms) []echo.Map {
	resp := make([]echo.Map, 0)
	for _, f := range *flows {
		resp = append(resp, echo.Map{
			"id":         f.ID.Hex(),
			"issue_type": f.IssueType,
			"status":     f.Status,
			"status_id":  f.StatusID,
			"forms":      f.Forms,
		})
	}
	return resp
}

func (f *form) upsert(ctx context.Context) (error, error) {
	forms := []flowform.Form{}
	flow := new(flowform.FlowForm)
	for _, f := range f.Forms {
		forms = append(flow.Forms, flowform.Form{
			Code: f.Code,
			Name: f.Name,
		})
	}
	count, err := flowform.LoadTicketFormCount(ctx, f.ID, f.StatusID, f.IssueType, forms)
	if err != nil {
		return errors.New(errors.SaveData), err
	}
	if count > 0 {
		return errors.New(errors.DuplicateEntity), errors.New(errors.DuplicateFlow)
	}

	flow.Forms = forms
	flow.IssueType = f.IssueType
	flow.Status = f.Status
	flow.StatusID = f.StatusID
	flow.ID = f.ID
	if flow.ID.IsZero() {
		err := flow.Save(ctx)
		if err != nil {
			return errors.New(errors.SaveData), err
		}
		return nil, nil
	}
	err = flow.Update(ctx)
	if err != nil {
		return errors.New(errors.UpdateData), err
	}

	return nil, nil
}

func removeFlow(ctx context.Context, id primitive.ObjectID) error {
	return flowform.RemoveForm(ctx, id)
}

func list(ctx context.Context, statusID, issueType string) ([]echo.Map, error) {

	flows := new(flowform.FlowForms)
	err := flows.LoadFormByStatus(ctx, statusID, issueType)
	return restFlow(flows), err
}
