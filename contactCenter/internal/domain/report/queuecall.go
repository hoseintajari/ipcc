package report

import (
	"bytes"
	"company/ipcc/aecbase/db"
	"company/ipcc/aecbase/errors"
	"company/ipcc/aecbase/translate"
	"company/ipcc/aecbase/validator"
	"company/ipcc/aecbase/web"
	"company/ipcc/contactCenter/config"
	"company/ipcc/contactCenter/internal/domain/consts"
	"company/ipcc/contactCenter/internal/domain/queue"
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"sync"
	"time"

	"github.com/xuri/excelize/v2"
)

type QueueCall struct {
	Start          string `json:"start"`
	End            string `json:"end"`
	FileName       string `json:"fileName"`
	QueueExtension string `json:"queueExtension"`
}

type QueueCallReport struct {
	QueueName              string        `json:"queueName"`
	AnswerRate             string        `json:"answerRate"`
	AvgSpeedOfAnswer       string        `json:"avgSpeedOfAnswer"`
	AvgAbandonedDuration   string        `json:"avgAbandonedDuration"`
	AvgRingingDuration     string        `json:"avgRingingDuration"`
	AvgTalkDuration        string        `json:"avgTalkDuration"`
	ServiceLevelRateIn30s  string        `json:"serviceLevelRateIn30s"`
	ServiceLevelRateIn60s  string        `json:"serviceLevelRateIn60s"`
	ServiceLevelRateIn90s  string        `json:"serviceLevelRateIn90s"`
	ServiceLevelRateIn120s string        `json:"serviceLevelRateIn120s"`
	CallOffered            CallOffered   `json:"callOffered"`
	CallAnswered           CallAnswered  `json:"callAnswered"`
	CallAbandoned          CallAbandoned `json:"callAbandoned"`
}

type CallAbandoned struct {
	DissuadedCall        int64 `json:"dissuadedCall"`
	CallAbandonedInQueue int64 `json:"callAbandonedInQueue"`
	RealCallAbandoned    int64 `json:"realCallAbandoned"`
}

type CallAnswered struct {
	TotalCall          int64 `json:"totalCall"`
	AnsweredByCallBack int64 `json:"answeredByCallback"`
	AnsweredByAgent    int64 `json:"answeredByAgent"`
}
type CallOffered struct {
	TotalCall                 int64 `json:"totalCall"`
	CallAbandonedInRinging    int64 `json:"callAbandonedInRinging"`
	CallAbandonedDuringPrompt int64 `json:"callAbandonedDuringPrompt"`
	RealCallOffered           int64 `json:"realCallOffered"`
}

type queueReport struct {
	CCQueue                string  `gorm:"column:cc_queue"`
	RealCallOffered        int64   `gorm:"column:real_call_offered"`
	AbandonedInRinging     int64   `gorm:"column:abandoned_in_ringing"`
	CallAbandonedInPrompt  int64   `gorm:"column:call_abandoned_in_prompt"`
	CallAnswered           int64   `gorm:"column:call_answered"`
	CallAnsweredByCallBack int64   `gorm:"column:call_answered_by_callBack"`
	CallAbandoned          int64   `gorm:"column:call_abandoned"`
	AvgAnswerSpeed         float64 `gorm:"column:avg_answer_speed"`
	AvgAbandonedDuration   float64 `gorm:"column:avg_abandoned_duration"`
	AvgRingingDuration     float64 `gorm:"column:avg_ringing_duration"`
	AvgTalkDuration        float64 `gorm:"column:avg_talk_duration"`
	AnsweredIn30Seconds    int64   `gorm:"column:answered_in_30_seconds"`
	AnsweredIn60Seconds    int64   `gorm:"column:answered_in_60_seconds"`
	AnsweredIn90Seconds    int64   `gorm:"column:answered_in_90_seconds"`
	AnsweredIn120Seconds   int64   `gorm:"column:answered_in_120_seconds"`
	TotalCountAnswered     int64   `gorm:"column:total_count_answered"`
	RealCallAbandoned      int64   `gorm:"column:real_call_abandoned"`
}

// Validate : validate wait time in date
func (f *QueueCall) Validate(ctx context.Context) error {
	if err := validator.ValidateStruct(f); err != nil {
		return err
	}

	_, err := time.ParseInLocation("2006-01-02 15:04", f.Start, time.Local)
	if err != nil {
		return errors.NewByError(err)
	}
	end, err := time.ParseInLocation("2006-01-02 15:04", f.End, time.Local)
	if err != nil {
		return errors.NewByError(err)
	}
	f.End = end.Format("2006-01-02 15:04")
	return nil
}

// FromMap : convert filter map to struct
func (f *QueueCall) FromMap(ctx context.Context, filterMap map[string]interface{}, fileName string) error {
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

func (f *QueueCall) GenerateReport(ctx context.Context, p *web.Pagination) (any, *bytes.Buffer, string, error) {

	var queues queue.Queues
	var err1 error
	wg := sync.WaitGroup{}
	wg.Add(1)

	go func() {
		err1 = queues.List(ctx, nil, f.QueueExtension)
		wg.Done()
	}()

	dbConn := db.GetSQLDB(ctx, config.Get().FreeSwitchDB.DBName).Table(consts.CDRTableName).Where("call_direction = ? ", "inbound")

	if f.Start != "" {
		dbConn.Where("start_stamp >= ? ", f.Start)
	}
	if f.End != "" {
		dbConn.Where("start_stamp <= ? ", f.End)
	}

	if f.QueueExtension != "" {
		queue := fmt.Sprintf("%s@%s", f.QueueExtension, config.Get().CallCenter.Context)
		dbConn.Where("cc_queue = ? ", queue)
	}
	dbConn.Where("cc_queue != ? OR cc_queue is not null", "")
	if f.FileName == "" {
		err := dbConn.Select("count(distinct(cc_queue)) as total_count").Find(&p.TotalCount).Error
		if err != nil {
			return nil, nil, "", err
		}
		dbConn.Offset(p.Offset).Limit(p.Limit)
	}

	dbConn.Group("cc_queue")

	tmp := []queueReport{}
	err := dbConn.Select(`
		cc_queue ,
		count( case when (cc_agent!= '' ) then 1 end ) as real_call_offered,
		count( case when (cc_agent!= '' AND hangup_cause = 'ORIGINATOR_CANCEL' ) then 1 end ) as abandoned_in_ringing ,
		count( case when (cc_agent is null AND current_application = 'playback')  then 1 end ) as call_abandoned_in_prompt,
		count( case when (cc_agent != '' AND record_ms != 0 AND call_back_id = '' ) then 1 end ) as call_answered,
		count( case when (cc_agent != '' AND record_ms != 0 AND call_back_id != '' ) then 1 end ) as call_answered_by_callBack,
		count( case when (cc_agent != '' AND hangup_cause in ('NO_USER_RESPONSE','NO_ANSWER','ORIGINATOR_CANCEL') ) then 1 end ) as call_abandoned,
		count( case when (hangup_cause in ('NO_USER_RESPONSE','NO_ANSWER','ORIGINATOR_CANCEL') ) then 1 end ) as real_call_abandoned,
		avg( case when (cc_agent != '' AND answer_stamp is not null )  then extract(EPOCH From answer_stamp) - extract(EPOCH From  start_stamp)  end ) as avg_answer_speed,
		avg( case when (hangup_cause in ('NO_USER_RESPONSE','NO_ANSWER','ORIGINATOR_CANCEL') and end_stamp is not null ) then extract(EPOCH From end_stamp) - extract(EPOCH From  start_stamp) end ) as avg_abandoned_duration,
		avg( case when (cc_agent != '' ) then duration -( waitsec+answersec) end ) as avg_ringing_duration,
		avg (record_ms) /1000 as avg_talk_duration,
		count (case when (record_ms != 0 AND ((record_ms/1000) + waitsec ) < 30 ) then 1 end) as answered_in_30_seconds ,
		count (case when (record_ms != 0 AND ((record_ms/1000) + waitsec ) < 60 ) then 1 end) as answered_in_60_seconds ,
		count (case when (record_ms != 0 AND ((record_ms/1000) + waitsec ) < 90 ) then 1 end) as answered_in_90_seconds ,
		count (case when (record_ms != 0 AND ((record_ms/1000) + waitsec ) < 120 ) then 1 end ) as answered_in_120_seconds ,
		count (case when (record_ms != 0 )  then 1 end) as total_count_answered  
	`).Scan(&tmp).Error

	wg.Wait()

	if err != nil {
		return nil, nil, "", errors.NewByError(err)
	}
	if err1 != nil {
		return nil, nil, "", err1
	}
	resp := []QueueCallReport{}

	for i := 0; i < len(tmp); i++ {
		queueName := ""
		q, ok := findQueue(tmp[i].CCQueue, queues)
		if ok {
			queueName = q.QueueName
		}
		totalCall := tmp[i].CallAbandonedInPrompt + tmp[i].AbandonedInRinging + tmp[i].RealCallOffered
		totalAnswer := tmp[i].CallAnswered + tmp[i].CallAnsweredByCallBack
		answerRate, serviceLevelRateIn30s, serviceLevelRateIn60s, serviceLevelRateIn90s, serviceLevelRateIn120s := "0", "0", "0", "0", "0"
		if totalCall > 0 {
			answerRate = strconv.FormatFloat(float64(totalAnswer)/float64(totalCall), 'f', 2, 64)
		}
		if tmp[i].TotalCountAnswered > 0 {
			serviceLevelRateIn30s = strconv.FormatFloat(float64(tmp[i].AnsweredIn30Seconds)/float64(tmp[i].TotalCountAnswered), 'f', 2, 64)
			serviceLevelRateIn60s = strconv.FormatFloat(float64(tmp[i].AnsweredIn60Seconds)/float64(tmp[i].TotalCountAnswered), 'f', 2, 64)
			serviceLevelRateIn90s = strconv.FormatFloat(float64(tmp[i].AnsweredIn90Seconds)/float64(tmp[i].TotalCountAnswered), 'f', 2, 64)
			serviceLevelRateIn120s = strconv.FormatFloat(float64(tmp[i].AnsweredIn120Seconds)/float64(tmp[i].TotalCountAnswered), 'f', 2, 64)
		}
		resp = append(resp, QueueCallReport{
			QueueName:              queueName,
			AnswerRate:             answerRate,
			AvgSpeedOfAnswer:       strconv.FormatFloat(tmp[i].AvgAnswerSpeed, 'f', 2, 64),
			AvgAbandonedDuration:   strconv.FormatFloat(tmp[i].AvgAbandonedDuration, 'f', 2, 64),
			AvgRingingDuration:     strconv.FormatFloat(tmp[i].AvgRingingDuration, 'f', 2, 64),
			AvgTalkDuration:        strconv.FormatFloat(tmp[i].AvgTalkDuration, 'f', 2, 64),
			ServiceLevelRateIn30s:  serviceLevelRateIn30s,
			ServiceLevelRateIn60s:  serviceLevelRateIn60s,
			ServiceLevelRateIn90s:  serviceLevelRateIn90s,
			ServiceLevelRateIn120s: serviceLevelRateIn120s,
			CallOffered: CallOffered{
				TotalCall:                 totalCall,
				CallAbandonedInRinging:    tmp[i].AbandonedInRinging,
				CallAbandonedDuringPrompt: tmp[i].CallAbandonedInPrompt,
				RealCallOffered:           tmp[i].RealCallOffered,
			},
			CallAnswered: CallAnswered{
				TotalCall:          totalAnswer,
				AnsweredByCallBack: tmp[i].CallAnsweredByCallBack,
				AnsweredByAgent:    tmp[i].CallAnswered,
			},
			CallAbandoned: CallAbandoned{
				DissuadedCall:        tmp[i].AbandonedInRinging,
				CallAbandonedInQueue: 0,
				RealCallAbandoned:    tmp[i].RealCallAbandoned,
			},
		})
	}

	if f.FileName != "" {
		buff, err := writeQueueCallToExcel(ctx, resp)
		return nil, buff, "xlsx", err

	}

	return resp, nil, "", nil

}

func writeQueueCallToExcel(ctx context.Context, data []QueueCallReport) (*bytes.Buffer, error) {
	f := excelize.NewFile()
	style, err := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{
			Family: "Tahoma",
			Size:   12,
			// Color:  "#0000FF",
		},
		Alignment: &excelize.Alignment{Horizontal: "center"},
		Fill:      excelize.Fill{Color: []string{"#0000FF"}, Pattern: 1, Type: "pattern"},
		Border: []excelize.Border{
			{Type: "left", Color: "FF0000", Style: 1},
			{Type: "top", Color: "FF0000", Style: 1},
			{Type: "bottom", Color: "FF0000", Style: 1},
			{Type: "right", Color: "FF0000", Style: 1},
		},
	})
	if err != nil {
		return nil, errors.NewByError(err)
	}
	defer f.Close()
	sheet := "Sheet1"
	_, err = f.NewSheet(sheet)
	if err != nil {
		return nil, errors.NewByError(err)
	}
	f.SetColWidth(sheet, "A", "T", 25)

	f.SetRowStyle(sheet, 1, 2, style)

	f.SetCellValue(sheet, "A1", translate.Translate(ctx, "queueName"))
	f.MergeCell(sheet, "A1", "A2")
	f.SetCellValue(sheet, "B1", translate.Translate(ctx, "callOffered"))
	f.MergeCell(sheet, "B1", "E1")

	f.SetCellValue(sheet, "B2", translate.Translate(ctx, "totalCallOffered"))
	f.SetCellValue(sheet, "C2", translate.Translate(ctx, "callsAbandonedInRinging"))
	f.SetCellValue(sheet, "D2", translate.Translate(ctx, "callsAbandonedDuringPrompt"))
	f.SetCellValue(sheet, "E2", translate.Translate(ctx, "realCallOffered"))

	f.SetCellValue(sheet, "F1", translate.Translate(ctx, "callAnswered"))
	f.MergeCell(sheet, "F1", "H1")

	f.SetCellValue(sheet, "F2", translate.Translate(ctx, "answeredByAgent"))
	f.SetCellValue(sheet, "G2", translate.Translate(ctx, "answeredByCallBackOffer"))
	f.SetCellValue(sheet, "H2", translate.Translate(ctx, "totalCallAnswered"))

	f.SetCellValue(sheet, "I1", translate.Translate(ctx, "answerRate"))
	f.MergeCell(sheet, "I1", "I2")

	f.SetCellValue(sheet, "J1", translate.Translate(ctx, "CallsAbandoned"))
	f.MergeCell(sheet, "J1", "L1")

	f.SetCellValue(sheet, "J2", translate.Translate(ctx, "dissuadedCalls"))
	f.SetCellValue(sheet, "K2", translate.Translate(ctx, "callsAbandonedInQueue"))
	f.SetCellValue(sheet, "L2", translate.Translate(ctx, "realCallAbandoned"))

	f.SetCellValue(sheet, "M1", translate.Translate(ctx, "avgSpeedOfAnswer"))
	f.MergeCell(sheet, "M1", "M2")

	f.SetCellValue(sheet, "N1", translate.Translate(ctx, "avgAbandonedDuration"))
	f.MergeCell(sheet, "N1", "N2")

	f.SetCellValue(sheet, "O1", translate.Translate(ctx, "avgRingingDuration"))
	f.MergeCell(sheet, "O1", "O2")

	f.SetCellValue(sheet, "P1", translate.Translate(ctx, "avgTalkDuration"))
	f.MergeCell(sheet, "P1", "P2")

	f.SetCellValue(sheet, "Q1", translate.Translate(ctx, "serviceLevelRateWithin30s"))
	f.MergeCell(sheet, "Q1", "Q2")

	f.SetCellValue(sheet, "R1", translate.Translate(ctx, "serviceLevelRateWithin60s"))
	f.MergeCell(sheet, "R1", "R2")

	f.SetCellValue(sheet, "S1", translate.Translate(ctx, "serviceLevelRateWithin90s"))
	f.MergeCell(sheet, "S1", "S2")

	f.SetCellValue(sheet, "T1", translate.Translate(ctx, "serviceLevelRateWithin120s"))
	f.MergeCell(sheet, "T1", "T2")

	for i := 0; i < len(data); i++ {
		index := strconv.Itoa(i + 3)
		f.SetCellValue(sheet, "A"+index, data[i].QueueName)
		f.SetCellValue(sheet, "B"+index, data[i].CallOffered.TotalCall)
		f.SetCellValue(sheet, "C"+index, data[i].CallOffered.CallAbandonedInRinging)
		f.SetCellValue(sheet, "D"+index, data[i].CallOffered.CallAbandonedDuringPrompt)
		f.SetCellValue(sheet, "E"+index, data[i].CallOffered.RealCallOffered)
		f.SetCellValue(sheet, "F"+index, data[i].CallAnswered.AnsweredByAgent)
		f.SetCellValue(sheet, "G"+index, data[i].CallAnswered.AnsweredByCallBack)
		f.SetCellValue(sheet, "H"+index, data[i].CallAnswered.TotalCall)
		f.SetCellValue(sheet, "I"+index, data[i].AnswerRate)
		f.SetCellValue(sheet, "J"+index, data[i].CallAbandoned.DissuadedCall)
		f.SetCellValue(sheet, "K"+index, data[i].CallAbandoned.CallAbandonedInQueue)
		f.SetCellValue(sheet, "L"+index, data[i].CallAbandoned.RealCallAbandoned)
		f.SetCellValue(sheet, "M"+index, data[i].AvgSpeedOfAnswer)
		f.SetCellValue(sheet, "N"+index, data[i].AvgAbandonedDuration)
		f.SetCellValue(sheet, "O"+index, data[i].AvgRingingDuration)
		f.SetCellValue(sheet, "P"+index, data[i].AvgTalkDuration)
		f.SetCellValue(sheet, "Q"+index, data[i].ServiceLevelRateIn30s)
		f.SetCellValue(sheet, "R"+index, data[i].ServiceLevelRateIn60s)
		f.SetCellValue(sheet, "S"+index, data[i].ServiceLevelRateIn90s)
		f.SetCellValue(sheet, "T"+index, data[i].ServiceLevelRateIn120s)
	}

	buff := bytes.NewBuffer(nil)

	err = f.Write(buff)
	return buff, err
}
