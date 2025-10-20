package report

import (
	"bytes"
	"company/ipcc/aecbase/db"
	"company/ipcc/aecbase/errors"
	"company/ipcc/aecbase/shared"
	"company/ipcc/aecbase/translate"
	"company/ipcc/aecbase/validator"
	"company/ipcc/aecbase/web"
	"company/ipcc/contactCenter/config"
	"company/ipcc/contactCenter/internal/domain/agent"
	"company/ipcc/contactCenter/internal/domain/consts"
	"company/ipcc/contactCenter/internal/domain/queue"
	"company/ipcc/contactCenter/internal/integration/grpc/pb"
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"strconv"
	"sync"
	"time"

	ptime "github.com/yaa110/go-persian-calendar"
)

type AgentOutbound struct {
	Start           string    `json:"start"`
	End             string    `json:"end"`
	UserID          string    `json:"userId"`
	FileName        string    `json:"fileName"`
	ExtensionNumber string    `json:"-"`
	AgentUUID       string    `json:"-"`
	QueueExtension  string    `json:"queueExtension"`
	StartDate       time.Time `json:"-"`
	EndDate         time.Time `json:"-"`
}

type AgentOutboundDaily struct {
	Start           string    `json:"start"`
	End             string    `json:"end"`
	UserID          string    `json:"userId"`
	FileName        string    `json:"fileName"`
	ExtensionNumber string    `json:"-"`
	AgentUUID       string    `json:"-"`
	QueueExtension  string    `json:"queueExtension"`
	StartDate       time.Time `json:"-"`
	EndDate         time.Time `json:"-"`
}

type AgentOutboundReport struct {
	Extension               string
	AgentName               string
	SupervisorFullname      string
	QueueName               string
	OutboundCall            int
	AnsweredCall            int
	TalkDuration            float64
	AbandonedCall           int
	AbandonedDuration       float64
	CCQueue                 string
	AgentDirectionExtension string
}

type AgentOutboundReportDaily struct {
	Extension               string
	AgentName               string
	SupervisorFullname      string
	QueueName               string
	OutboundCall            int
	AnsweredCall            int
	TalkDuration            float64
	AbandonedCall           int
	AbandonedDuration       float64
	CCQueue                 string
	AgentDirectionExtension string
	Date                    string
}

// Validate : validate wait time in date
func (f *AgentOutbound) Validate(ctx context.Context) error {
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
func (f *AgentOutbound) FromMap(ctx context.Context, filterMap map[string]interface{}, fileName string) error {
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

func (f AgentOutbound) GenerateReport(ctx context.Context, p *web.Pagination) (any, *bytes.Buffer, string, error) {
	f.AgentUUID, f.ExtensionNumber = getAgentID(ctx, f.UserID)
	wg := sync.WaitGroup{}
	wg.Add(3)
	var err1, err2, err3 error
	var queues queue.Queues
	var users []*pb.User
	var outbound []AgentOutboundReport

	go func() {
		err1 = queues.List(ctx, nil, f.QueueExtension)

		wg.Done()
	}()
	go func(p web.Pagination) {
		p.Limit = 0
		p.Offset = 0
		users, err2 = getAllUser(ctx, f.UserID, &p)
		wg.Done()
	}(*p)
	go func() {
		outbound, err3 = f.getAgentOutbound(ctx, p)
		wg.Done()
	}()
	wg.Wait()
	if err1 != nil {
		return nil, nil, "", err1
	}
	if err2 != nil {
		return nil, nil, "", err2
	}
	if err3 != nil {
		return nil, nil, "", err3
	}

	mergeAgentOutboundCall(outbound, users, queues)

	if f.FileName != "" {
		buff, err := writeAgentOutboundCallToCSV(ctx, outbound)
		return nil, buff, "csv", err
	}

	return outbound, nil, "", nil
}

func getAgentID(ctx context.Context, userID string) (string, string) {
	if userID == "" {
		return "", ""
	}

	ag := new(agent.Agent)

	if err := ag.GetByUserID(ctx, userID); err != nil {
		return "", ""
	}

	return ag.UUID, ag.Extension()

}

func (f *AgentOutbound) getAgentOutbound(ctx context.Context, p *web.Pagination) ([]AgentOutboundReport, error) {
	dbConn := db.GetSQLDB(ctx, config.Get().FreeSwitchDB.DBName).Table(consts.CDRTableName)

	dbConn = dbConn.Where("direction = ? ", consts.Outbound)
	if f.End != "" {
		dbConn = dbConn.Where("start_stamp <= ? ", f.End)
	}
	if f.Start != "" {
		dbConn = dbConn.Where("start_stamp >= ? ", f.Start)
	}
	if f.QueueExtension != "" {
		queue := fmt.Sprintf("%s@%s", f.QueueExtension, config.Get().CallCenter.Context)
		dbConn = dbConn.Where("cc_queue = ? ", queue)
	}

	if f.ExtensionNumber != "" {
		dbConn = dbConn.Where("agent_direction_extension = ? ", f.ExtensionNumber)
	}

	if f.FileName == "" && p != nil {
		err := dbConn.Select("count(distinct(agent_direction_extension,cc_queue)) as total_count").Debug().Find(&p.TotalCount).Error
		if err != nil {
			return nil, err
		}

		dbConn = dbConn.Offset(p.Offset).Limit(p.Limit)
	}

	dbConn = dbConn.Group("agent_direction_extension,cc_queue")

	resp := []AgentOutboundReport{}

	err := dbConn.Select(`
		count(*) as outbound_call,
		sum(record_ms)/1000 as talk_duration,
		sum(case when cc_cause = 'answered' then 1 ELSE 0 end ) AS answered_call,
		sum(case when hangup_cause in ('NO_ANSWER','NO_USER_RESPONSE') then 1 else 0 end) AS abandoned_call,
		sum(case when hangup_cause in ('NO_ANSWER','NO_USER_RESPONSE') then (EXTRACT(EPOCH FROM end_stamp) - EXTRACT(EPOCH FROM start_stamp)) else 0 end) AS abandoned_duration,
		agent_direction_extension , cc_queue
	`).Scan(&resp).Error

	if err != nil {
		return nil, errors.NewByError(err)
	}
	return resp, nil

}

func mergeAgentOutboundCall(abandonedCall []AgentOutboundReport, users []*pb.User, queues queue.Queues) {
	for i := 0; i < len(abandonedCall); i++ {
		user, ok := findUser(abandonedCall[i].AgentDirectionExtension, users)
		if ok {
			abandonedCall[i].AgentName = user.Fullname
			abandonedCall[i].Extension = user.Extension
			abandonedCall[i].SupervisorFullname = user.Fullname
		}

		q, ok := findQueue(abandonedCall[i].CCQueue, queues)
		if ok {
			abandonedCall[i].QueueName = q.QueueName
		}
	}

}

func mergeAgentOutboundDailyCall(abandonedCall []AgentOutboundReportDaily, users []*pb.User, queues queue.Queues) {
	for i := 0; i < len(abandonedCall); i++ {
		user, ok := findUser(abandonedCall[i].AgentDirectionExtension, users)
		if ok {
			abandonedCall[i].AgentName = user.Fullname
			abandonedCall[i].Extension = user.Extension
			abandonedCall[i].SupervisorFullname = user.Fullname
		}

		q, ok := findQueue(abandonedCall[i].CCQueue, queues)
		if ok {
			abandonedCall[i].QueueName = q.QueueName
		}
	}

}

func writeAgentOutboundCallToCSV(ctx context.Context, data []AgentOutboundReport) (*bytes.Buffer, error) {
	buffer := bytes.NewBuffer(nil)
	buffer.Write([]byte{0xEF, 0xBB, 0xBF}) //for unicode utf-8
	csvWriter := csv.NewWriter(buffer)

	if len(data) < 1 {
		return buffer, nil
	}

	keys := []string{"extension", "fullname", "supervisor", "queueName", "outboundCount", "callAnsweredCount", "talkDuration", "talkDurationToString", "abandonedCall", "AbandonedDuration", "AbandonedDurationToString"}

	keyTranslate := []string{}
	for _, key := range keys {
		keyTranslate = append(keyTranslate, translate.Translate(ctx, key))
	}
	if err := csvWriter.Write(keyTranslate); err != nil {
		return buffer, errors.NewByError(err)
	}

	for i := 0; i < len(data); i++ {
		row := []string{}
		row = append(row, data[i].Extension, data[i].AgentName, data[i].SupervisorFullname, data[i].QueueName, strconv.Itoa(data[i].OutboundCall), strconv.Itoa(data[i].AnsweredCall), strconv.FormatFloat(data[i].TalkDuration, 'f', 2, 64), shared.DurationToDate(data[i].TalkDuration), strconv.Itoa(data[i].AbandonedCall), strconv.FormatFloat(data[i].AbandonedDuration, 'f', 2, 64), shared.DurationToDate(data[i].AbandonedDuration))
		csvWriter.Write(row)
	}

	csvWriter.Flush()

	return buffer, nil
}

func writeAgentOutboundDailyCallToCSV(ctx context.Context, data []AgentOutboundReportDaily) (*bytes.Buffer, error) {
	buffer := bytes.NewBuffer(nil)
	buffer.Write([]byte{0xEF, 0xBB, 0xBF}) //for unicode utf-8
	csvWriter := csv.NewWriter(buffer)

	if len(data) < 1 {
		return buffer, nil
	}

	keys := []string{"extension", "fullname", "supervisor", "queueName", "outboundCount", "callAnsweredCount", "talkDuration", "talkDurationToString", "abandonedCall", "AbandonedDuration", "AbandonedDurationToString", "date"}

	keyTranslate := []string{}
	for _, key := range keys {
		keyTranslate = append(keyTranslate, translate.Translate(ctx, key))
	}
	if err := csvWriter.Write(keyTranslate); err != nil {
		return buffer, errors.NewByError(err)
	}

	for i := 0; i < len(data); i++ {
		row := []string{}
		tmp, err := time.ParseInLocation("2006-01-02", data[i].Date, time.Local)
		date := ""
		if err == nil {
			date = ptime.New(tmp.Local()).Format("yyyy-MM-dd")
		}
		row = append(row, data[i].Extension, data[i].AgentName, data[i].SupervisorFullname, data[i].QueueName, strconv.Itoa(data[i].OutboundCall), strconv.Itoa(data[i].AnsweredCall), strconv.FormatFloat(data[i].TalkDuration, 'f', 2, 64), shared.DurationToDate(data[i].TalkDuration), strconv.Itoa(data[i].AbandonedCall), strconv.FormatFloat(data[i].AbandonedDuration, 'f', 2, 64), shared.DurationToDate(data[i].AbandonedDuration), date)
		csvWriter.Write(row)
	}

	csvWriter.Flush()

	return buffer, nil
}

// Validate : validate wait time in date
func (f *AgentOutboundDaily) Validate(ctx context.Context) error {
	if err := validator.ValidateStruct(f); err != nil {
		return errors.NewByError(err)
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
func (f *AgentOutboundDaily) FromMap(ctx context.Context, filterMap map[string]interface{}, fileName string) error {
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

func (f AgentOutboundDaily) GenerateReport(ctx context.Context, p *web.Pagination) (any, *bytes.Buffer, string, error) {
	f.AgentUUID, f.ExtensionNumber = getAgentID(ctx, f.UserID)
	wg := sync.WaitGroup{}
	wg.Add(3)
	var err1, err2, err3 error
	var queues queue.Queues
	var users []*pb.User
	var outbound []AgentOutboundReportDaily

	go func() {
		err1 = queues.List(ctx, nil, f.QueueExtension)

		wg.Done()
	}()
	go func(p web.Pagination) {
		p.Limit = 0
		p.Offset = 0
		users, err2 = getAllUser(ctx, f.UserID, &p)
		wg.Done()
	}(*p)
	go func() {
		outbound, err3 = f.getAgentOutboundDaily(ctx, p)
		wg.Done()
	}()
	wg.Wait()
	if err1 != nil {
		return nil, nil, "", err1
	}
	if err2 != nil {
		return nil, nil, "", err2
	}
	if err3 != nil {
		return nil, nil, "", err3
	}

	mergeAgentOutboundDailyCall(outbound, users, queues)

	if f.FileName != "" {
		buff, err := writeAgentOutboundDailyCallToCSV(ctx, outbound)
		return nil, buff, "csv", err
	}

	return outbound, nil, "", nil
}

func (f *AgentOutboundDaily) getAgentOutboundDaily(ctx context.Context, p *web.Pagination) ([]AgentOutboundReportDaily, error) {
	dbConn := db.GetSQLDB(ctx, config.Get().FreeSwitchDB.DBName).Table(consts.CDRTableName)

	dbConn = dbConn.Where("direction = ? ", consts.Outbound)
	if f.End != "" {
		dbConn = dbConn.Where("start_stamp <= ? ", f.End)
	}
	if f.Start != "" {
		dbConn = dbConn.Where("start_stamp >= ? ", f.Start)
	}
	if f.QueueExtension != "" {
		queue := fmt.Sprintf("%s@%s", f.QueueExtension, config.Get().CallCenter.Context)
		dbConn = dbConn.Where("cc_queue = ? ", queue)
	}

	if f.ExtensionNumber != "" {
		dbConn = dbConn.Where("agent_direction_extension = ? ", f.ExtensionNumber)
	}

	if f.FileName == "" && p != nil {
		err := dbConn.Select("count(distinct(agent_direction_extension,cc_queue,Date(start_stamp))) as total_count").Find(&p.TotalCount).Error
		if err != nil {
			return nil, err
		}

		dbConn = dbConn.Offset(p.Offset).Limit(p.Limit)
	}

	dbConn = dbConn.Group("agent_direction_extension,cc_queue,Date(start_stamp)")

	resp := []AgentOutboundReportDaily{}

	err := dbConn.Select(`
		count(*) as outbound_call,TO_CHAR(Date(start_stamp), 'YYYY-MM-DD') AS date,
		sum(record_ms)/1000 as talk_duration,
		sum(case when cc_cause = 'answered' then 1 ELSE 0 end ) AS answered_call,
		sum(case when hangup_cause in ('NO_ANSWER','NO_USER_RESPONSE') then 1 else 0 end) AS abandoned_call,
		sum(case when hangup_cause in ('NO_ANSWER','NO_USER_RESPONSE') then (EXTRACT(EPOCH FROM end_stamp) - EXTRACT(EPOCH FROM start_stamp)) else 0 end) AS abandoned_duration,
		agent_direction_extension , cc_queue
	`).Order("agent_direction_extension,date desc").Scan(&resp).Error

	if err != nil {
		return nil, errors.NewByError(err)
	}
	return resp, nil

}
