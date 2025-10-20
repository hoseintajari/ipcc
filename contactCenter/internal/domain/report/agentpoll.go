package report

import (
	"bytes"
	"company/ipcc/aecbase/db"
	"company/ipcc/aecbase/errors"
	"company/ipcc/aecbase/shared"
	"company/ipcc/aecbase/validator"
	"company/ipcc/aecbase/web"
	"company/ipcc/contactCenter/config"
	"company/ipcc/contactCenter/internal/domain/consts"
	"company/ipcc/contactCenter/internal/domain/core"
	"company/ipcc/contactCenter/internal/domain/queue"
	"context"
	"encoding/json"
	"strings"
	"sync"
	"time"
)

// AgentPoll : agent poll
type AgentPoll struct {
	Start    string   `json:"start"`
	End      string   `json:"end"`
	QueueIDs []string `json:"queueIds"`
	FileName string   `json:"fileName"`
}

// GenerateReport : report wait time date
func (f AgentPoll) GenerateReport(ctx context.Context, p *web.Pagination) (any, *bytes.Buffer, string, error) {
	dbConn := db.GetSQLDB(ctx, config.Get().FreeSwitchDB.DBName).Table(consts.CDRTableName)
	//show poll received only for agents
	var queues queue.Queues
	var err1 error
	wg := sync.WaitGroup{}
	wg.Add(1)
	go func() {
		err1 = queues.List(ctx, nil, "")

		wg.Done()
	}()
	dbConn = dbConn.Where("cc_agent is not null")
	if len(f.QueueIDs) > 0 {
		dbConn = dbConn.Where("cc_queue in ? ", f.QueueIDs)
	}

	if f.Start != "" {
		dbConn = dbConn.Where("start_stamp >= ? ", f.Start)
	}

	if f.End != "" {
		end, _ := time.Parse("2006-01-02", f.End)
		end = end.Add(time.Hour * 24)
		dbConn = dbConn.Where("end_stamp <= ? ", end.Format("2006-01-02"))
	}

	var cdrs []struct {
		PollReceived   int    `gorm:"column:poll_received"`
		CallerIDNumber string `gorm:"column:caller_id_number"`
		CCAgent        string `gorm:"column:cc_agent"`
		BridgeChannel  string `gorm:"column:bridge_channel"`
		SerialNumber   string `gorm:"column:serial_number"`
		CCQueue        string `gorm:"column:cc_queue"`
		StartStamp     string `gorm:"column:start_stamp"`
		RecordMs       int64  `gorm:"column:record_ms"`
	}
	dbConn = dbConn.Where("cc_cause in ? AND poll_received is not null ", []string{"answered", "cancel"})

	if f.FileName == "" {
		if err := dbConn.Count(&p.TotalCount).Error; err != nil {
			return nil, nil, "", err
		}
		dbConn = dbConn.Offset(p.Offset).Limit(p.Limit)

	}
	err := dbConn.Select("record_ms,start_stamp,cc_queue,bridge_channel,poll_received,caller_id_number,cc_agent,serial_number").
		Find(&cdrs).Error

	if err != nil {
		return nil, nil, "", errors.NewByError(err)
	}

	wg.Wait()

	if err1 != nil {
		return nil, nil, "", errors.NewByError(err1)
	}

	if len(cdrs) < 1 {
		return []map[string]interface{}{}, nil, "", nil
	}

	agentIDs := []string{}

	for _, cdr := range cdrs {
		if cdr.CCAgent == "" {
			continue
		}
		agentIDs = append(agentIDs, cdr.CCAgent)
	}

	agents, err := core.GetAllAgentByUUID(ctx, agentIDs, "agent_name,call_center_agent_uuid")

	if err != nil {
		return nil, nil, "", err
	}

	resp := make([]map[string]interface{}, 0)
	for _, cdr := range cdrs {
		agent := getAgentByUUID(cdr.CCAgent, agents)
		agentExtension := ""
		contacts := strings.Split(cdr.BridgeChannel, "/")
		if len(contacts) > 1 {
			agentExtension = strings.Split(contacts[len(contacts)-1], "@")[0]

		}
		queueName := ""
		q, ok := findQueue(cdr.CCQueue, queues)
		if ok {
			queueName = q.QueueName
		}
		resp = append(resp, map[string]interface{}{
			"poll_received":    cdr.PollReceived,
			"caller_id_number": cdr.CallerIDNumber,
			"agent_name":       agent.AgentName,
			"agent_extension":  agentExtension,
			"serial_number":    cdr.SerialNumber,
			"queueName":        queueName,
			"start_stamp":      cdr.StartStamp,
			"duration":         cdr.RecordMs / 1000,
			"durationToString": shared.DurationToDate(float64(cdr.RecordMs / 1000)),
		})
	}

	if f.FileName != "" {
		buffer, err := ExportToCSV(ctx, resp)
		if err != nil {
			return nil, nil, "", err
		}
		return nil, &buffer, "csv", nil

	}

	return resp, nil, "", nil
}

// Validate : validate wait time in date
func (f *AgentPoll) Validate(ctx context.Context) error {
	if err := validator.ValidateStruct(f); err != nil {
		return errors.NewByError(err)
	}

	_, err := time.ParseInLocation("2006-01-02", f.Start, time.Local)
	if err != nil {
		return errors.NewByError(err)
	}
	end, err := time.ParseInLocation("2006-01-02", f.End, time.Local)
	if err != nil {
		return errors.NewByError(err)
	}

	f.End = end.Format("2006-01-02 15:04")
	return nil
}

// FromMap : convert filter map to struct
func (f *AgentPoll) FromMap(ctx context.Context, filterMap map[string]interface{}, fileName string) error {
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

func getAgentByUUID(uuid string, agents []core.Agent) core.Agent {
	for _, a := range agents {
		if a.CallCenterAgentUUID == uuid {
			return a
		}
	}
	return core.Agent{}
}
