package erlang

import (
	"bytes"
	"company/ipcc/aecbase/db"
	"company/ipcc/aecbase/errors"
	"company/ipcc/aecbase/translate"
	"company/ipcc/aecbase/web"
	"company/ipcc/contactCenter/config"
	"company/ipcc/contactCenter/internal/domain/consts"
	"context"
	"encoding/csv"
	"fmt"
	"time"
)

// CallDetailRecord : CallDetailRecord struct
type CallDetailRecord struct {
	TotalCount int64
	Sum        float64
	AgentCount int64
	Date       time.Time
}

// ReportFilter : ReportFilter struct
type ReportFilter struct {
	PeriodOfTimeMin     int
	TargetAnswerTimeSec int
	Start               time.Time
	End                 time.Time
	QueueIDs            []string
	FileName            string
}

// Report : Report erlang
func (f *ReportFilter) Report(ctx context.Context, p *web.Pagination) ([]map[string]interface{}, *bytes.Buffer, error) {

	dbConn := db.GetSQLDB(ctx, config.Get().FreeSwitchDB.DBName).Table(consts.CDRTableName)

	if !f.Start.IsZero() {
		dbConn = dbConn.Where("start_stamp >= ?", f.Start)
	}
	if !f.End.IsZero() {
		dbConn = dbConn.Where("start_stamp <= ?", f.End)
	}

	if len(f.QueueIDs) > 0 {
		dbConn = dbConn.Where("cc_queue in ? ", f.QueueIDs)
	}
	selectDate := fmt.Sprintf("date_trunc('hour', start_stamp) + INTERVAL '%d minutes' * (EXTRACT(minute FROM start_stamp)::integer / %d)", f.PeriodOfTimeMin, f.PeriodOfTimeMin)
	dbConn = dbConn.Where("cc_cause = ? ", "answered")

	if f.FileName == "" {
		err := dbConn.Select(fmt.Sprintf("count( distinct( %s ) ) as total_count", selectDate)).Find(&p.TotalCount).Error
		if err != nil {
			return nil, nil, errors.NewByError(err)
		}

		dbConn = dbConn.Offset(p.Offset).Limit(p.Limit)

	}

	answerSelect := `CASE 
	WHEN cc_queue_answered_epoch != 0 AND  (cc_queue_terminated_epoch = 0 OR cc_queue_terminated_epoch is null ) THEN (EXTRACT(EPOCH FROM end_stamp) - cc_queue_answered_epoch )
	WHEN cc_queue_answered_epoch != 0 AND cc_queue_terminated_epoch != 0 THEN (cc_queue_terminated_epoch - cc_queue_answered_epoch) 
	WHEN cc_cause = 'answered' AND cc_queue_answered_epoch = 0 THEN (EXTRACT(EPOCH FROM end_stamp) - EXTRACT(EPOCH FROM answer_stamp))
	ELSE 0 END `
	cdrs := []CallDetailRecord{}
	err := dbConn.Select(fmt.Sprintf("%s as date,count(uuid) as total_count , sum(%s) as sum ,count(distinct (cc_agent)) as agent_count", selectDate, answerSelect)).
		Group("date").Scan(&cdrs).Error

	if err != nil {
		return nil, nil, errors.NewByError(err)
	}

	results := make([]map[string]interface{}, 0)

	dateList := timeIntervalList(f.Start, f.End, f.PeriodOfTimeMin)
	for _, dt := range dateList {

		cdr, ok := findCDR(cdrs, dt)
		if !ok { //don't have data
			continue
		}

		if cdr.Sum == 0 {
			continue
		}
		AvgTalkTime := int64(cdr.Sum) / cdr.TotalCount

		// Erlang analysis
		e := Erlang{
			NumberOFCalls:          int(cdr.TotalCount),
			PeriodOfTimeMin:        f.PeriodOfTimeMin,
			AverageHandlingTimeSec: float64(AvgTalkTime),
			TargetAnswerTimeSec:    float64(f.TargetAnswerTimeSec),
			Shrinkage:              0,
			MaxOccupancy:           1,
			ServiceLevelPercent:    0.8,
		} // replace with actual Erlang struct
		rs, err := e.agentsReq()
		if err != nil {
			return nil, nil, errors.NewByError(err)
		}

		e.NumberOfAgent = int(cdr.AgentCount)

		minOperator := rs
		sl := e.serviceLevel()
		pc := e.probCallWaits()
		PCallWaitsP := pc[1]
		serviceLevelP := sl[1]
		maxOccupancy := fmt.Sprintf("%.2f", (float64(e.Intensity)/float64(e.NumberOfAgent))*100)

		rl := map[string]interface{}{
			"time":                dt,
			"number_of_call":      cdr.TotalCount,
			"avg_talk_time":       int64(cdr.Sum) / cdr.TotalCount,
			"agent_count":         cdr.AgentCount,
			"minimum_operator":    minOperator,
			"operator_occupancy":  maxOccupancy,
			"waiting_probability": PCallWaitsP,
			"service_level":       fmt.Sprint(serviceLevelP),
		}
		results = append(results, rl)
	}

	if f.FileName != "" {
		buffer, err := exportToCSV(ctx, results)
		if err != nil {
			return nil, nil, err
		}
		return nil, &buffer, nil

	}

	return results, nil, nil
}

func timeIntervalList(start time.Time, end time.Time, intervalMin int) []string {
	interval := time.Duration(intervalMin) * time.Minute
	times := []string{}

	for t := start; t.Before(end) || t.Equal(end); t = t.Add(interval) {
		times = append(times, t.Format("2006-01-02 15:04"))
	}

	return times
}

func findCDR(cdrs []CallDetailRecord, dt string) (CallDetailRecord, bool) {
	for _, cdr := range cdrs {
		if cdr.Date.Format("2006-01-02 15:04") == dt {
			return cdr, true
		}
	}
	return CallDetailRecord{}, false
}

// exportToCSV : export to csv
func exportToCSV(ctx context.Context, datas []map[string]interface{}) (bytes.Buffer, error) {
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
			return buffer, errors.NewByError(err)
		}
	}

	csvWriter.Flush()
	return buffer, nil
}
