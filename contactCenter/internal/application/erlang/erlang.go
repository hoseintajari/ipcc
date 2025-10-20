package erlang

import (
	"bytes"
	"company/ipcc/aecbase/web"
	"company/ipcc/contactCenter/internal/domain/erlang"
	"context"
	"time"
)

func (f *serviceLevel) get(ctx context.Context) any {
	e := &erlang.Erlang{
		AverageHandlingTimeSec: float64(f.AverageHandlingTimeSec),
		NumberOFCalls:          f.NumberOFCalls,
		PeriodOfTimeMin:        f.PeriodOfTimeMin,
		TargetAnswerTimeSec:    float64(f.TargetAnswerTimeSec),
		NumberOfAgent:          f.NumberOfAgent,
		ServiceLevelPercent:    0.8,
		Shrinkage:              0.3,
		MaxOccupancy:           0,
	}

	return e.ServiceLevel(ctx)
}

func (f agentCount) get(ctx context.Context) (any, error) {

	e := &erlang.Erlang{
		AverageHandlingTimeSec: float64(f.AverageHandlingTimeSec),
		NumberOFCalls:          f.NumberOFCalls,
		PeriodOfTimeMin:        f.PeriodOfTimeMin,
		TargetAnswerTimeSec:    float64(f.TargetAnswerTimeSec),
		NumberOfAgent:          f.NumberOfAgent,
		ServiceLevelPercent:    float64(f.ServiceLevelPercent) / 100,
		Shrinkage:              float64(f.AbsencePercent) / 100,
		MaxOccupancy:           float64(f.MaxOccupancyPercent) / 100,
	}

	return e.CalculateNumberOfAgent(ctx)
}

func (f report) get(ctx context.Context, p *web.Pagination) (any, *bytes.Buffer, error) {
	start, _ := time.Parse("2006-01-02", f.Start)
	end, _ := time.Parse("2006-01-02", f.End)
	r := &erlang.ReportFilter{
		PeriodOfTimeMin:     f.PeriodOfTimeMin,
		TargetAnswerTimeSec: f.TargetAnswerTimeSec,
		QueueIDs:            f.QueueIDs,
		FileName:            f.FileName,
		Start:               start,
		End:                 end.Add(time.Hour * 24),
	}
	return r.Report(ctx, p)
}
