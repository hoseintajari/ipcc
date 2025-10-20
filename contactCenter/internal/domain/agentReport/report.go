package agentreport

import (
	"bytes"
	"company/ipcc/aecbase/web"
	"context"
)

// Report : report interface
type Report interface {
	GenerateReport(ctx context.Context, p *web.Pagination) (any, *bytes.Buffer, string, error)
	Validate(ctx context.Context) error
	FromMap(ctx context.Context, m map[string]interface{}, fileName string) error
}

var (
	reportGenerators = map[uint]Report{
		1: &ContactHistoryReport{},
		2: &AgentLeavingReport{},
	}
)

// Generators : report generators
func Generators(id uint) (Report, bool) {
	rep, ok := reportGenerators[id]
	return rep, ok
}
