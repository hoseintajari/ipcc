package agentreport

import (
	"bytes"
	"company/ipcc/aecbase/db"
	"company/ipcc/aecbase/errors"
	"company/ipcc/aecbase/jwt"
	"company/ipcc/aecbase/shared"
	"company/ipcc/aecbase/translate"
	"company/ipcc/aecbase/validator"
	"company/ipcc/aecbase/web"
	"company/ipcc/contactCenter/config"
	"company/ipcc/contactCenter/internal/domain/consts"
	"company/ipcc/contactCenter/internal/domain/queue"
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"

	ptime "github.com/yaa110/go-persian-calendar"
)

type ContactHistoryReport struct {
	StartStr       string    `json:"start"`
	EndStr         string    `json:"end"`
	Start          time.Time `json:"-"`
	End            time.Time `json:"-"`
	FileName       string    `json:"fileName"`
	QueueExtension string    `json:"queueExtension"`
	SerialNumber   string    `json:"serialNumber"`
	CustomerNumber string    `json:"customerNumber"`
}

// ContactHistory :
type ContactHistory struct {
	CustomerNumber  string    `json:"customerNumber" gorm:"column:customer_number"`
	QueueNumber     string    `json:"queueNumber" gorm:"column:cc_queue"`
	StartStamp      time.Time `json:"startStamp" gorm:"column:start_stamp"`
	EndStamp        time.Time `json:"endStamp" gorm:"column:end_stamp"`
	SerialNumber    string    `json:"serialNumber" gorm:"column:serial_number"`
	Duration        int       `json:"duration" gorm:"column:record_ms"`
	AgentName       string    `json:"agentName" gorm:"-"`
	ExtensionNumber string    `json:"extensionNumber" gorm:"column:agent_direction_extension"`
	QueueName       string    `json:"queueName" gorm:"-"`
}

// Validate : validate
func (f *ContactHistoryReport) Validate(ctx context.Context) error {
	if err := validator.ValidateStruct(f); err != nil {
		return errors.NewByError(err)
	}

	tmp, err := time.ParseInLocation("2006-01-02 15:04", f.StartStr, time.Local)
	if err != nil {
		return errors.NewByError(err)
	}
	f.Start = tmp.Add(time.Minute * 1)
	tmp, err = time.ParseInLocation("2006-01-02 15:04", f.EndStr, time.Local)
	if err != nil {
		return errors.NewByError(err)
	}
	f.End = tmp.Add(time.Minute * 1)

	return nil
}

// FromMap : convert filter map to struct
func (f *ContactHistoryReport) FromMap(ctx context.Context, filterMap map[string]interface{}, fileName string) error {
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

func (f *ContactHistoryReport) GenerateReport(ctx context.Context, p *web.Pagination) (any, *bytes.Buffer, string, error) {
	dbConn := db.GetSQLDB(ctx, config.Get().FreeSwitchDB.DBName).Table(consts.CDRTableName)
	cnf := config.Get().CallCenter
	var queues queue.Queues
	var err1 error
	wg := sync.WaitGroup{}
	wg.Add(1)
	go func() {
		err1 = queues.List(ctx, nil, "")

		wg.Done()
	}()
	user, ok := ctx.Value("user-token").(*jwt.UserToken)
	if !ok {
		return nil, nil, "", errors.New(errors.UserNotLogin)
	}
	dbConn = dbConn.Where("agent_direction_extension = ?", user.Properties["extensionNumber"])

	if !f.Start.IsZero() {
		dbConn = dbConn.Where("start_stamp >= ? ", f.Start)
	}
	if !f.End.IsZero() {
		dbConn = dbConn.Where("start_stamp <= ? ", f.End)
	}

	if f.SerialNumber != "" {
		dbConn = dbConn.Where("serial_number = ? ", f.SerialNumber)
	}

	if f.QueueExtension != "" {
		dbConn = dbConn.Where("cc_queue = ? ", fmt.Sprintf("%s@%s", f.QueueExtension, cnf.Context))
	}

	if f.CustomerNumber != "" {
		dbConn = dbConn.Where("customer_number = ? ", f.CustomerNumber)
	}
	if f.FileName == "" {
		if err := dbConn.Count(&p.TotalCount).Error; err != nil {
			return nil, nil, "", errors.NewByError(err)
		}
	}

	if p != nil && f.FileName == "" {
		dbConn = dbConn.Limit(p.Limit).Offset(p.Offset)
	}

	cdrs := []ContactHistory{}
	err := dbConn.Order("start_stamp desc").Select("record_ms,serial_number,cc_queue,start_stamp,end_stamp,customer_number,agent_direction_extension").
		Debug().Find(&cdrs).Error

	if err != nil {
		return nil, nil, "", errors.NewByError(err)
	}
	wg.Wait()

	if err1 != nil {
		return nil, nil, "", errors.NewByError(err1)
	}

	for i := 0; i < len(cdrs); i++ {
		cdrs[i].AgentName = user.Fullname
		cdrs[i].QueueName = findQueue(queues, cdrs[i].QueueNumber)
		cdrs[i].Duration = cdrs[i].Duration / 1000
		cdrs[i].QueueNumber = strings.Split(cdrs[i].QueueNumber, "@")[0]
	}

	if f.FileName == "" {
		return cdrs, nil, "", nil
	}

	buff, err := writeContactHistoryToCSV(ctx, cdrs)
	if err != nil {
		return nil, nil, "", err
	}

	return nil, buff, "csv", err
}

func findQueue(queues queue.Queues, queueNumber string) string {
	for _, q := range queues {
		queueName := fmt.Sprintf("%s@%s", q.QueueExtension, config.Get().CallCenter.Context)
		if queueName == queueNumber {
			return q.QueueName
		}
	}
	return ""
}

func writeContactHistoryToCSV(ctx context.Context, cdrs []ContactHistory) (*bytes.Buffer, error) {

	buffer := bytes.NewBuffer(nil)
	buffer.Write([]byte{0xEF, 0xBB, 0xBF}) //for unicode utf-8
	csvWriter := csv.NewWriter(buffer)

	if len(cdrs) < 1 {
		return buffer, nil
	}

	keys := []string{"customerNumber", "start", "end", "duration", "duration", "serial_number", "agentName", "extension", "queueName", "queue_number"}

	keyTranslate := []string{}
	for _, key := range keys {
		keyTranslate = append(keyTranslate, translate.Translate(ctx, key))
	}
	if err := csvWriter.Write(keyTranslate); err != nil {
		return buffer, errors.NewByError(err)
	}
	for i := 0; i < len(cdrs); i++ {
		row := []string{}
		start := ptime.New(cdrs[i].StartStamp.Local()).Format("yyyy-MM-dd HH:mm:ss")
		end := ptime.New(cdrs[i].EndStamp.Local()).Format("yyyy-MM-dd HH:mm:ss")
		duration := strconv.Itoa(cdrs[i].Duration)
		readableDuration := shared.DurationToDate(float64(cdrs[i].Duration))
		row = append(row, cdrs[i].CustomerNumber, start, end, duration, readableDuration, cdrs[i].SerialNumber, cdrs[i].AgentName, cdrs[i].ExtensionNumber, cdrs[i].QueueName, cdrs[i].QueueNumber)
		csvWriter.Write(row)
	}

	csvWriter.Flush()

	return buffer, nil
}
