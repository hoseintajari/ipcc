package agentreport

import (
	"company/ipcc/aecbase/errors"
	agentreport "company/ipcc/contactCenter/internal/domain/agentReport"
)

func generateReport(f *reportForm) (agentreport.Report, error) {
	rep, ok := agentreport.Generators(f.ReportID)
	if !ok {
		return nil, errors.New(errors.WrongReportId)
	}
	return rep, nil
}
