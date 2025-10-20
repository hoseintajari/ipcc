package agentreport

import (
	"bytes"
	"company/ipcc/aecbase/errors"
	"company/ipcc/aecbase/jwt"
	"company/ipcc/aecbase/validator"
	"company/ipcc/aecbase/web"
	"company/ipcc/contactCenter/internal/domain/extension"
	"context"
	"encoding/json"
	"time"
)

type AgentLeavingReport struct {
	StartStr string    `json:"start"`
	EndStr   string    `json:"end"`
	Start    time.Time `json:"-"`
	End      time.Time `json:"-"`
	FileName string    `json:"fileName"`
}

// Validate : validate
func (f *AgentLeavingReport) Validate(ctx context.Context) error {
	if err := validator.ValidateStruct(f); err != nil {
		return errors.NewByError(err)
	}

	tmp, err := time.ParseInLocation("2006-01-02 15:04", f.StartStr, time.Local)
	if err != nil {
		return errors.NewByError(err)
	}
	f.Start = tmp
	tmp, err = time.ParseInLocation("2006-01-02 15:04", f.EndStr, time.Local)
	if err != nil {
		return errors.NewByError(err)
	}
	f.End = tmp

	return nil
}

// FromMap : convert filter map to struct
func (f *AgentLeavingReport) FromMap(ctx context.Context, filterMap map[string]interface{}, fileName string) error {
	b, err := json.Marshal(filterMap)
	if err != nil {
		return errors.NewByError(err)
	}

	if err := json.Unmarshal(b, f); err != nil {
		return errors.NewByError(err)
	}

	f.FileName = fileName
	return nil

}

func (f *AgentLeavingReport) GenerateReport(ctx context.Context, p *web.Pagination) (any, *bytes.Buffer, string, error) {
	user, ok := ctx.Value("user-token").(*jwt.UserToken)
	if !ok {
		return nil, nil, "", errors.New(errors.UserNotLogin)
	}
	return extension.LeaveDurationReport(ctx, p, f.Start, f.End, user.ID, f.FileName, []string{extension.LeaveType})

}
