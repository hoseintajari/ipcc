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
	"context"
	"encoding/csv"
	"encoding/json"
	"strconv"
	"time"

	ptime "github.com/yaa110/go-persian-calendar"
)

type InboundCall struct {
	Start    string `json:"start"`
	End      string `json:"end"`
	FileName string `json:"fileName"`
}

type InboundCallReport struct {
	Date           string `json:"date"`
	Count          int64  `json:"count"`
	Successful     int64  `json:"successful"`
	UnSuccessful   int64  `json:"unSuccessful"`
	SuccessfulRate string `json:"successfulRate"`
}

// Validate : validate wait time in date
func (f *InboundCall) Validate(ctx context.Context) error {
	if err := validator.ValidateStruct(f); err != nil {
		return errors.NewByError(err)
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
func (f *InboundCall) FromMap(ctx context.Context, filterMap map[string]interface{}, fileName string) error {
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

func (f *InboundCall) GenerateReport(ctx context.Context, p *web.Pagination) (any, *bytes.Buffer, string, error) {
	dbConn := db.GetSQLDB(ctx, config.Get().FreeSwitchDB.DBName).Table(consts.CDRTableName)

	if f.End != "" {
		dbConn.Where("start_stamp <= ? ", f.End)
	}
	if f.Start != "" {
		dbConn.Where("start_stamp >= ? ", f.Start)
	}

	if f.FileName == "" {
		dbConn.Offset(p.Offset).Limit(p.Limit)
	}

	dbConn.Where("direction = ? ", consts.Inbound).Group("Date(start_stamp)")
	resp := []InboundCallReport{}
	err := dbConn.Select(`
		TO_CHAR(Date(start_stamp), 'YYYY-MM-DD') as date,
		count(*) as count ,
		COUNT(CASE WHEN record_ms > 0  THEN 1 END) as successful ,
		COUNT(CASE WHEN (record_ms  = 0 OR record_ms is null )  THEN 1 END) as un_successful 
	`).Find(&resp).Error

	if err != nil {
		return nil, nil, "", errors.NewByError(err)
	}

	if f.FileName == "" {
		if err := dbConn.Count(&p.TotalCount).Error; err != nil {
			return nil, nil, "", errors.NewByError(err)
		}
	}

	if f.FileName != "" {
		buff, err := writeInboundToCSV(ctx, resp)
		return nil, buff, "csv", err
	}

	for i := 0; i < len(resp); i++ {
		rate := float64(resp[i].Successful) / float64(resp[i].Count)
		resp[i].SuccessfulRate = strconv.FormatFloat(rate, 'f', 2, 64)
	}

	return resp, nil, "", nil
}

func writeInboundToCSV(ctx context.Context, data []InboundCallReport) (*bytes.Buffer, error) {
	buffer := bytes.NewBuffer(nil)
	buffer.Write([]byte{0xEF, 0xBB, 0xBF}) //for unicode utf-8
	csvWriter := csv.NewWriter(buffer)

	if len(data) < 1 {
		return buffer, nil
	}

	keys := []string{"date", "totalCount", "successCall", "successRate", "lostCallCount"}

	keyTranslate := []string{}
	for _, key := range keys {
		keyTranslate = append(keyTranslate, translate.Translate(ctx, key))
	}
	if err := csvWriter.Write(keyTranslate); err != nil {
		return buffer, errors.NewByError(err)
	}

	for i := 0; i < len(data); i++ {
		row := []string{}
		rate := float64(data[i].Successful) / float64(data[i].Count)
		date := ""
		t, err := time.Parse("2006-01-02", data[i].Date)
		if err == nil {
			date = ptime.New(t.Local()).Format("yyy-MM-dd")
		}
		row = append(row, date, strconv.Itoa(int(data[i].Successful)), strconv.FormatFloat(rate, 'f', 2, 64), strconv.Itoa(int(data[i].UnSuccessful)))
		csvWriter.Write(row)
	}

	csvWriter.Flush()

	return buffer, nil
}
