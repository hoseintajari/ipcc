package report

import (
	"bytes"
	"company/ipcc/aecbase/db"
	"company/ipcc/aecbase/errors"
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
)

type AgentAbandonedCall struct {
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

type AgentAbandonedCallReport struct {
	Extension               string
	AgentName               string
	AgentDirectionExtension string
	SupervisorFullname      string
	QueueName               string
	AbandonedCall           int
	CCQueue                 string
}

// Validate : validate wait time in date
func (f *AgentAbandonedCall) Validate(ctx context.Context) error {
	if err := validator.ValidateStruct(f); err != nil {
		return err
	}

	start, err := time.ParseInLocation("2006-01-02 15:04", f.Start, time.Local)
	if err != nil {
		return errors.NewByError(err)
	}
	f.StartDate = start
	f.Start = f.StartDate.Format("2006-01-02 15:04")
	end, err := time.ParseInLocation("2006-01-02 15:04", f.End, time.Local)
	if err != nil {
		return errors.NewByError(err)
	}
	f.EndDate = end.Add(time.Minute * 1)
	f.End = f.EndDate.Format("2006-01-02 15:04")
	return nil
}

// FromMap : convert filter map to struct
func (f *AgentAbandonedCall) FromMap(ctx context.Context, filterMap map[string]interface{}, fileName string) error {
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

func (f *AgentAbandonedCall) GenerateReport(ctx context.Context, p *web.Pagination) (any, *bytes.Buffer, string, error) {
	f.setAgentID(ctx)
	wg := sync.WaitGroup{}
	wg.Add(3)
	var err1, err2, err3 error
	var queues queue.Queues
	var users []*pb.User
	var agentAbandoned []AgentAbandonedCallReport

	go func() {
		err1 = queues.List(ctx, nil, f.QueueExtension)

		wg.Done()
	}()
	go func(p web.Pagination) {
		p.Limit = 0
		p.Offset = 0
		users, err2 = getAllUser(ctx, f.UserID, &p)
		if err2 != nil {
			err2 = errors.NewByError(err2)
		}
		wg.Done()
	}(*p)

	go func() {
		agentAbandoned, err3 = f.getAgentAbandonedCall(ctx, p)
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

	mergeAgentAbandonedCall(agentAbandoned, users, queues)

	if f.FileName != "" {
		buff, err := writeAbandonedCallToCSV(ctx, agentAbandoned)
		return nil, buff, "csv", err
	}

	return agentAbandoned, nil, "", nil
}

func (f *AgentAbandonedCall) setAgentID(ctx context.Context) {
	if f.UserID == "" {
		return
	}

	ag := new(agent.Agent)

	if err := ag.GetByUserID(ctx, f.UserID); err != nil {
		return
	}

	f.AgentUUID = ag.UUID
	f.ExtensionNumber = ag.Extension()
}

func (f *AgentAbandonedCall) getAgentAbandonedCall(ctx context.Context, p *web.Pagination) ([]AgentAbandonedCallReport, error) {
	dbConn := db.GetSQLDB(ctx, config.Get().FreeSwitchDB.DBName).Table(consts.CDRTableName)
	dbConn = dbConn.Where("hangup_cause in ? AND call_direction = ? ", []string{consts.CDRNoAnswerHangupCause, consts.CDRNoResponseHangupCause}, "inbound")

	if f.Start != "" {
		dbConn = dbConn.Where("start_stamp >= ? ", f.Start)
	}

	if f.End != "" {
		dbConn = dbConn.Where("end_stamp <= ? ", f.End)
	}
	if f.QueueExtension != "" {
		queue := fmt.Sprintf("%s@%s", f.QueueExtension, config.Get().CallCenter.Context)
		dbConn = dbConn.Where("cc_queue = ? ", queue)
	}

	if f.ExtensionNumber != "" {
		dbConn = dbConn.Where("agent_direction_extension = ? ", f.ExtensionNumber)
	}

	if f.FileName == "" && p != nil {
		err := dbConn.Select("count(distinct(agent_direction_extension,cc_queue)) as total_count").Find(&p.TotalCount).Error
		if err != nil {
			return nil, errors.NewByError(err)
		}

		dbConn = dbConn.Offset(p.Offset).Limit(p.Limit)
	}
	dbConn = dbConn.Group("agent_direction_extension,cc_queue")

	resp := []AgentAbandonedCallReport{}
	err := dbConn.Select(`
	agent_direction_extension,
	cc_queue,
	count(uuid) AS abandoned_call
	`).Scan(&resp).Error

	if err != nil {
		return nil, errors.NewByError(err)
	}
	return resp, nil
}

func mergeAgentAbandonedCall(abandonedCall []AgentAbandonedCallReport, users []*pb.User, queues queue.Queues) {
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

func findUser(extension string, users []*pb.User) (*pb.User, bool) {
	for i := 0; i < len(users); i++ {
		if users[i].Extension == extension {
			return users[i], true
		}
	}

	return nil, false
}

func findQueue(ccQueue string, queues queue.Queues) (*queue.Queue, bool) {
	for _, q := range queues {
		queue := fmt.Sprintf("%s@%s", q.QueueExtension, config.Get().CallCenter.Context)
		if queue == ccQueue {
			return &q, true
		}
	}

	return nil, false
}

func findQueueByID(queueID string, queues queue.Queues) (*queue.Queue, bool) {
	for _, q := range queues {
		if queueID == q.ID {
			return &q, true
		}
	}

	return nil, false
}

func writeAbandonedCallToCSV(ctx context.Context, data []AgentAbandonedCallReport) (*bytes.Buffer, error) {
	buffer := bytes.NewBuffer(nil)
	buffer.Write([]byte{0xEF, 0xBB, 0xBF}) //for unicode utf-8
	csvWriter := csv.NewWriter(buffer)

	if len(data) < 1 {
		return buffer, nil
	}

	keys := []string{"extension", "fullname", "supervisor", "abandonedCall", "queueName"}

	keyTranslate := []string{}
	for _, key := range keys {
		keyTranslate = append(keyTranslate, translate.Translate(ctx, key))
	}
	if err := csvWriter.Write(keyTranslate); err != nil {
		return buffer, errors.NewByError(err)
	}

	for i := 0; i < len(data); i++ {
		row := []string{}
		row = append(row, data[i].Extension, data[i].AgentName, data[i].SupervisorFullname, strconv.Itoa(data[i].AbandonedCall), data[i].QueueName)
		csvWriter.Write(row)
	}

	csvWriter.Flush()

	return buffer, nil
}
