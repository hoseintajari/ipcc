package report

import (
	"bytes"
	"company/ipcc/aecbase/errors"
	"company/ipcc/aecbase/translate"
	"company/ipcc/aecbase/web"
	"context"
	"encoding/csv"
	"fmt"
)

// Report : report interface
type Report interface {
	GenerateReport(ctx context.Context, p *web.Pagination) (any, *bytes.Buffer, string, error)
	Validate(ctx context.Context) error
	FromMap(ctx context.Context, m map[string]interface{}, fileName string) error
}

var (
	reportGenerators = map[uint]func() Report{
		1:  func() Report { return &WaitTimeInDate{} },
		2:  func() Report { return &AgentPoll{} },
		3:  func() Report { return &BatchCallReport{} },
		4:  func() Report { return &CallbackReport{} },
		5:  func() Report { return &AgentConnection{} },
		6:  func() Report { return &AgentStatus{} },
		7:  func() Report { return &AgentAbandonedCall{} },
		8:  func() Report { return &AgentOutbound{} },
		9:  func() Report { return &AgentLeaveDuration{} },
		10: func() Report { return &AgentDailyLeaving{} },
		11: func() Report { return &StaffDuration{} },
		12: func() Report { return &AgentQueueLoginDuration{} },
		13: func() Report { return &AgentQueueLoginDailyLeaving{} },
		14: func() Report { return &InboundCall{} },
		15: func() Report { return &PendingCallBack{} },
		16: func() Report { return &QueueCall{} },
		17: func() Report { return &AgentOutboundDaily{} },
		18: func() Report { return &AgentConnectionDaily{} },
	}
)

// Generators : report generators
func Generators(id uint) (Report, bool) {
	rep, ok := reportGenerators[id]
	if !ok {
		return nil, false
	}
	return rep(), ok
}

// ExportToCSV : export to csv
func ExportToCSV(ctx context.Context, datas []map[string]interface{}) (bytes.Buffer, error) {
	var buffer bytes.Buffer
	buffer.Write([]byte{0xEF, 0xBB, 0xBF}) //for unicode utf-8
	csvWriter := csv.NewWriter(&buffer)

	if len(datas) < 1 {
		return buffer, nil
	}

	keys := []string{}
	KeyTranslates := []string{}
	for k := range datas[0] {
		keys = append(keys, k)
		KeyTranslates = append(KeyTranslates, translate.Translate(ctx, k))
	}

	if err := csvWriter.Write(KeyTranslates); err != nil {
		return buffer, errors.NewByError(err)
	}

	for _, d := range datas {
		var row []string
		for _, k := range keys {
			v := fmt.Sprintf("%v", d[k])
			if d[k] == nil {
				v = ""
			}
			row = append(row, v)
		}
		if err := csvWriter.Write(row); err != nil {
			return buffer, err
		}
	}

	csvWriter.Flush()
	return buffer, nil
}
