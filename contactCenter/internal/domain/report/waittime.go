package report

import (
	"bytes"
	"company/ipcc/aecbase/db"
	"company/ipcc/aecbase/errors"
	"company/ipcc/aecbase/validator"
	"company/ipcc/aecbase/web"
	"company/ipcc/contactCenter/config"
	"company/ipcc/contactCenter/internal/domain/consts"
	"context"
	"encoding/json"
	"fmt"
	"time"

	ptime "github.com/yaa110/go-persian-calendar"
)

// WaitTimeInDate : wait time in date
type WaitTimeInDate struct {
	Start    string   `json:"start"`
	End      string   `json:"end"`
	QueueIDs []string `json:"queueIds"`
	FileName string   `json:"fileName"`
}

// GenerateReport : report wait time date
func (f WaitTimeInDate) GenerateReport(ctx context.Context, p *web.Pagination) (any, *bytes.Buffer, string, error) {
	dbConn := db.GetSQLDB(ctx, config.Get().FreeSwitchDB.DBName).Table(consts.CDRTableName)

	if len(f.QueueIDs) > 0 {
		dbConn = dbConn.Where("cc_queue in ? ", f.QueueIDs)
	}

	if f.Start != "" {
		dbConn = dbConn.Where("start_stamp >= ? ", f.Start)
	}

	if f.End != "" {
		end, _ := time.ParseInLocation("2006-01-02", f.End, time.Local)
		end = end.Add(time.Hour * 24)
		f.End = end.Format("2006-01-02")
		dbConn = dbConn.Where("end_stamp <= ? ", f.End)
	}

	var cdrs []struct {
		TotalCount  int64     `gorm:"column:totalcount"`
		MaxWaitTime float64   `gorm:"column:max"`
		SumWaitTime float64   `gorm:"column:sum"`
		Date        time.Time `gorm:"column:date"`
	}
	dbConn = dbConn.Where("cc_cause in ? ", []string{"answered", "cancel"})
	if f.FileName == "" {
		err := dbConn.Select("count( distinct Date(start_stamp) ) as total_count").Find(&p.TotalCount).Error
		if err != nil {
			return nil, nil, "", errors.NewByError(err)
		}

		dbConn = dbConn.Offset(p.Offset).Limit(p.Limit)
	}

	waitTimeSelect := `CASE 
	WHEN cc_queue_answered_epoch != 0 AND (cc_queue_terminated_epoch = 0 OR cc_queue_terminated_epoch is null ) THEN (EXTRACT(EPOCH FROM end_stamp) - cc_queue_answered_epoch )
	WHEN cc_queue_answered_epoch != 0 AND cc_queue_terminated_epoch != 0 THEN (cc_queue_terminated_epoch - cc_queue_answered_epoch) 
	WHEN cc_cause = 'answered' AND cc_queue_answered_epoch = 0 THEN (EXTRACT(EPOCH FROM end_stamp) - EXTRACT(EPOCH FROM answer_stamp))
	ELSE 0 END `
	// cancelWaitTimeSelect := "CASE WHEN cc_queue_joined_epoch != 0 AND cc_queue_answered_epoch != 0 THEN ? WHEN cc_queue_canceled_epoch != 0 AND cc_queue_joined_epoch != 0 THEN ? WHEN cc_cause = 'cancel' AND cc_queue_canceled_epoch = 0 THEN ? ELSE ? END AS cancel_wait_time"
	err := dbConn.Select(fmt.Sprintf("DATE(start_stamp) as date,count(uuid) as totalcount , max(%s) as max , sum(%s) as sum ", waitTimeSelect, waitTimeSelect)).
		Group("date").Scan(&cdrs).Error

	if err != nil {
		return nil, nil, "", errors.NewByError(err)
	}

	resp := make([]map[string]interface{}, 0)
	for _, cdr := range cdrs {
		avg := 0
		if cdr.TotalCount > 0 {
			avg = int(cdr.SumWaitTime) / int(cdr.TotalCount)
		}
		date := cdr.Date.Format("2006-01-02")
		if f.FileName != "" && !cdr.Date.IsZero() {
			date = ptime.New(cdr.Date.Local()).Format("yyyy-MM-dd")
		}

		resp = append(resp, map[string]interface{}{

			"maxWaitTime": cdr.MaxWaitTime,
			"totalCount":  cdr.TotalCount,
			"avg":         avg,
			"date":        date,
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
func (f *WaitTimeInDate) Validate(ctx context.Context) error {
	if err := validator.ValidateStruct(f); err != nil {
		return err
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
func (f *WaitTimeInDate) FromMap(ctx context.Context, filterMap map[string]interface{}, fileName string) error {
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
