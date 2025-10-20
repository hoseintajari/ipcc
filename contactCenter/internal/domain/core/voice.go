package core

import (
	"bytes"
	"company/ipcc/aecbase/db"
	"company/ipcc/aecbase/errors"
	"company/ipcc/aecbase/rest"
	"company/ipcc/aecbase/translate"
	"company/ipcc/aecbase/web"
	"company/ipcc/contactCenter/config"
	"company/ipcc/contactCenter/internal/domain/consts"
	"context"
	"encoding/csv"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	ptime "github.com/yaa110/go-persian-calendar"
)

// VoiceInfoFilter :
type VoiceInfoFilter struct {
	Start             time.Time
	End               time.Time
	QueueID           string
	DestinationNumber string
	AgentNumber       string
	CallerID          string
	Direction         string
	SerialNumber      string
	FileName          string
}

// VoiceReport :
type VoiceReport struct {
	CallerIDNumber    string    `json:"callerIdNumber"`
	DestinationNumber string    `json:"destinationNumber"`
	QueueNumber       string    `json:"queueNumber"`
	UUID              string    `json:"uuid"`
	StartStamp        time.Time `json:"startStamp"`
	EndStamp          time.Time `json:"endStamp"`
	AgentNumber       string    `json:"agentNumber"`
	Duration          int       `json:"duration"`
	Direction         string    `json:"direction"`
	Voice             string    `json:"voice"`
	ScreenRecording   string    `json:"screenRecording"`
	SerialNumber      string    `json:"serialNumber"`
}

// GetVoiceCall :
func (f *VoiceInfoFilter) GetVoiceCall(ctx context.Context, p *web.Pagination) (*bytes.Buffer, []VoiceReport, error) {

	dbConn := db.GetSQLDB(ctx, config.Get().FreeSwitchDB.DBName).Table(consts.CDRTableName)
	// dbConn = dbConn.Where("hangup_cause = 'NORMAL_CLEARING'")

	if !f.Start.IsZero() {
		dbConn = dbConn.Where("start_stamp >= ? ", f.Start)
	}
	if !f.End.IsZero() {
		dbConn = dbConn.Where("start_stamp <= ? ", f.End.AddDate(0, 0, 1))
	}

	if f.SerialNumber != "" {
		dbConn = dbConn.Where("serial_number = ? ", f.SerialNumber)
	}

	if f.QueueID != "" {
		dbConn = dbConn.Where("cc_queue = ? ", f.QueueID)
	}
	if f.AgentNumber != "" {
		dbConn = dbConn.Where("bridge_channel ILIKE ? ", f.AgentNumber)
	}
	if f.CallerID != "" {
		dbConn = dbConn.Where("caller_id_number = ?", f.CallerID)
	}

	if f.Direction != "" {
		dbConn = dbConn.Where("direction = ? ", f.Direction)
	}
	if f.DestinationNumber != "" {
		dbConn = dbConn.Where("destination_number = ? ", f.DestinationNumber)
	}
	if err := dbConn.Count(&p.TotalCount).Error; err != nil {
		return nil, nil, errors.NewByError(err)
	}
	if p != nil {
		dbConn = dbConn.Limit(p.Limit).Offset(p.Offset)
	}

	cdrs := []CDR{}
	err := dbConn.Order("start_stamp desc").Select("serial_number,caller_id_number,cc_agent,cc_queue,uuid,start_stamp,end_stamp,bridge_channel,record_ms,destination_number,direction,screen_recording").
		Find(&cdrs).Error

	if err != nil {
		return nil, nil, errors.NewByError(err)
	}

	agentUUID := []string{}

	for _, cdr := range cdrs {
		if cdr.CCAgentBridged == "" {
			continue
		}
		agentUUID = append(agentUUID, cdr.CCAgent)
	}

	agents, err := GetAllAgentByUUID(ctx, agentUUID, "")
	if err != nil {
		return nil, nil, errors.NewByError(err)
	}
	resp := make([]VoiceReport, 0)
	for _, c := range cdrs {
		agentNum := ""
		contact := getAgentContactByUUID(c.CCAgent, agents)
		contacts := strings.Split(contact, "/")
		if len(contacts) > 1 {
			agentNum = strings.Split(contacts[len(contacts)-1], "@")[0]
		}
		voiceFile := "archive/" + c.EndStamp.Format("2006/Jan/02") + "/" + c.UUID + ".mp3"
		// pathToFile := config.Get().CallCenter.VoiceDirectory + voiceFile
		// _, err := os.Open(pathToFile)
		// if err != nil { //call not record
		// 	voiceFile = ""
		// }

		resp = append(resp, VoiceReport{
			CallerIDNumber:    c.CallerIDNumber,
			DestinationNumber: c.DestinationNumber,
			QueueNumber:       extractQueueNumber(c.CCQueue),
			UUID:              c.UUID,
			StartStamp:        c.StartStamp,
			EndStamp:          c.EndStamp,
			AgentNumber:       agentNum,
			Duration:          c.RecordMS / 1000, //seconds
			Direction:         c.Direction,
			Voice:             voiceFile,
			ScreenRecording:   c.ScreenRecording,
			SerialNumber:      c.SerialNumber,
		})
	}

	if f.FileName == "" {
		return nil, resp, nil
	}

	buff, err := writeToCSV(ctx, resp)

	return &buff, nil, err

}

// PlayVoice :
func PlayVoice(ctx context.Context, filaName string) (*http.Response, error) {
	req := new(rest.Request)
	req.SetMethod(http.MethodGet)
	req.SetContext(ctx)
	filaName = url.QueryEscape(filaName)
	req.SetURL(config.Get().CallCenter.VoiceURL + "/play/voice?name=" + filaName)
	req.SetHeader("Token", config.Get().CallCenter.VoiceToken)
	return req.Send()

}

func writeToCSV(ctx context.Context, data []VoiceReport) (bytes.Buffer, error) {
	var buffer bytes.Buffer
	buffer.Write([]byte{0xEF, 0xBB, 0xBF}) //for unicode utf-8
	csvWriter := csv.NewWriter(&buffer)

	if len(data) < 1 {
		return buffer, nil
	}

	keys := []string{
		translate.Translate(ctx, "caller_id_number"),
		translate.Translate(ctx, "destination_number"),
		translate.Translate(ctx, "queue_number"),
		translate.Translate(ctx, "start_stamp"),
		translate.Translate(ctx, "end_stamp"),
		translate.Translate(ctx, "agent_number"),
		translate.Translate(ctx, "duration"),
		translate.Translate(ctx, "direction"),
		translate.Translate(ctx, "serial_number"),
	}
	if err := csvWriter.Write(keys); err != nil {
		return buffer, errors.NewByError(err)
	}

	for i := 0; i < len(data); i++ {
		row := []string{}
		row = append(row, data[i].CallerIDNumber)
		row = append(row, data[i].DestinationNumber)
		row = append(row, data[i].QueueNumber)
		tmp := ""
		if !data[i].StartStamp.IsZero() {
			tmp = ptime.New(data[i].StartStamp.Local()).Format("yyyy-MM-dd HH:mm:ss")
		}
		row = append(row, tmp)
		tmp = ""
		if !data[i].EndStamp.IsZero() {
			tmp = ptime.New(data[i].EndStamp.Local()).Format("yyyy-MM-dd HH:mm:ss")
		}
		row = append(row, tmp)
		row = append(row, data[i].AgentNumber)
		row = append(row, strconv.Itoa(data[i].Duration))
		row = append(row, data[i].Direction)
		row = append(row, data[i].SerialNumber)
		if err := csvWriter.Write(row); err != nil {
			return buffer, errors.NewByError(err)
		}
	}

	csvWriter.Flush()
	return buffer, nil

}
