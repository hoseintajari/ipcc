package report

import (
	"bytes"
	"company/ipcc/aecbase/errors"
	"company/ipcc/aecbase/validator"
	"company/ipcc/aecbase/web"
	"company/ipcc/contactCenter/internal/domain/extension"
	"context"
	"encoding/json"
	"time"
)

type AgentQueueLoginDuration struct {
	Start           string    `json:"start"`
	End             string    `json:"end"`
	UserID          string    `json:"userId"`
	FileName        string    `json:"fileName"`
	ExtensionNumber string    `json:"-"`
	AgentUUID       string    `json:"-"`
	StartDate       time.Time `json:"-"`
	EndDate         time.Time `json:"-"`
	QueueExtension  string    `json:"queueExtension"`
}

type AgentQueueLoginDailyLeaving struct {
	Start           string    `json:"start"`
	End             string    `json:"end"`
	UserID          string    `json:"userId"`
	FileName        string    `json:"fileName"`
	ExtensionNumber string    `json:"-"`
	AgentUUID       string    `json:"-"`
	StartDate       time.Time `json:"-"`
	EndDate         time.Time `json:"-"`
	QueueExtension  string    `json:"queueExtension"`
}

// Validate : validate wait time in date
func (f *AgentQueueLoginDuration) Validate(ctx context.Context) error {
	if err := validator.ValidateStruct(f); err != nil {
		return err
	}

	start, err := time.ParseInLocation("2006-01-02 15:04", f.Start, time.Local)
	if err != nil {
		return errors.NewByError(err)
	}
	f.StartDate = start
	end, err := time.ParseInLocation("2006-01-02 15:04", f.End, time.Local)
	if err != nil {
		return errors.NewByError(err)
	}
	f.EndDate = end.Add(1 * time.Minute)
	f.End = f.EndDate.Format("2006-01-02 15:04")

	return nil
}

// FromMap : convert filter map to struct
func (f *AgentQueueLoginDuration) FromMap(ctx context.Context, filterMap map[string]interface{}, fileName string) error {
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

func (f *AgentQueueLoginDuration) GenerateReport(ctx context.Context, p *web.Pagination) (any, *bytes.Buffer, string, error) {

	return extension.AgentLoginDurationReport(ctx, p, f.StartDate, f.EndDate, f.UserID, f.FileName, f.QueueExtension)
}

// Validate : validate wait time in date
func (f *AgentQueueLoginDailyLeaving) Validate(ctx context.Context) error {
	if err := validator.ValidateStruct(f); err != nil {
		return err
	}

	start, err := time.ParseInLocation("2006-01-02 15:04", f.Start, time.Local)
	if err != nil {
		return errors.NewByError(err)
	}
	f.StartDate = start
	end, err := time.ParseInLocation("2006-01-02 15:04", f.End, time.Local)
	if err != nil {
		return errors.NewByError(err)
	}
	f.EndDate = end.Add(1 * time.Minute)
	f.End = f.EndDate.Format("2006-01-02 15:04")

	return nil
}

// FromMap : convert filter map to struct
func (f *AgentQueueLoginDailyLeaving) FromMap(ctx context.Context, filterMap map[string]interface{}, fileName string) error {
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

func (f *AgentQueueLoginDailyLeaving) GenerateReport(ctx context.Context, p *web.Pagination) (any, *bytes.Buffer, string, error) {

	return extension.AgentQueueLoginDailyReport(ctx, p, f.StartDate, f.EndDate, f.UserID, f.FileName, f.QueueExtension)
}
