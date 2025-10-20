package report

import (
	"bytes"
	"company/ipcc/aecbase/validator"
	"company/ipcc/aecbase/web"
	"company/ipcc/contactCenter/internal/domain/callback"
	"context"
	"encoding/json"
	"time"
)

// CallbackReport :
type CallbackReport struct {
	Start    string `json:"start"`
	FileName string `json:"fileName"`
	End      string `json:"end"`
	QueueID  string `json:"queueId"`
}

// GenerateReport : generate call back report
func (f *CallbackReport) GenerateReport(ctx context.Context, p *web.Pagination) (any, *bytes.Buffer, string, error) {
	var start, end time.Time
	if f.Start != "" {
		start, _ = time.ParseInLocation("2006-01-02", f.Start, time.Local)
	}
	if f.End != "" {
		end, _ = time.ParseInLocation("2006-01-02", f.End, time.Local)
	}

	return callback.Report(ctx, f.QueueID, start, end.Add(24*time.Hour), p, f.FileName)
}

// Validate : validate callback  report
func (f *CallbackReport) Validate(ctx context.Context) error {
	if err := validator.ValidateStruct(f); err != nil {
		return err
	}
	if f.Start != "" {
		_, err := time.ParseInLocation("2006-01-02", f.Start, time.Local)
		if err != nil {
			return err
		}
	}
	if f.End != "" {
		_, err := time.ParseInLocation("2006-01-02", f.End, time.Local)
		if err != nil {
			return err
		}
	}

	return nil
}

// FromMap : convert filter map to struct
func (f *CallbackReport) FromMap(ctx context.Context, filterMap map[string]interface{}, fileName string) error {
	b, err := json.Marshal(filterMap)
	if err != nil {
		return err
	}

	if err := json.Unmarshal(b, f); err != nil {
		return err
	}

	f.FileName = fileName
	return nil

}
