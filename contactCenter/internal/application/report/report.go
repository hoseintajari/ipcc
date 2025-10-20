package report

import (
	"company/ipcc/aecbase/errors"
	"company/ipcc/contactCenter/internal/domain/report"
)

func generateReport(f *reportForm) (report.Report, error) {
	rep, ok := report.Generators(f.ReportID)
	if !ok {
		return nil, errors.New(errors.WrongReportId)
	}
	return rep, nil
}
