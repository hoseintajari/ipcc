package report

import (
	"bytes"
	"company/ipcc/aecbase/translate"
	"company/ipcc/aecbase/validator"
	"company/ipcc/aecbase/web"
	"company/ipcc/contactCenter/internal/domain/batchcall"
	"company/ipcc/contactCenter/internal/domain/queue"
	"context"
	"encoding/csv"
	"encoding/json"
	"strconv"
	"strings"
	"sync"
	"time"

	ptime "github.com/yaa110/go-persian-calendar"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// BatchCallReport : report for batch call
type BatchCallReport struct {
	Start       string             `json:"start"`
	End         string             `json:"end"`
	BatchCallID primitive.ObjectID `json:"batchCallId"`
	FileName    string             `json:"fileName"`
	Statuses    []string           `json:"statuses"`
}

type PendingCallBack struct {
	Start    string `json:"start"`
	End      string `json:"end"`
	FileName string `json:"fileName"`
}

type PendingCallBackReport struct {
	Date           string `json:"date"`
	QueueName      string `json:"queueName"`
	TotalRemained  int    `json:"totalRemained"`
	FirstTimeTry   int    `json:"firstTimeTry"`
	SecondTimeTry  int    `json:"secondTimeTry"`
	ThirdTimeTry   int    `json:"thirdTimeTry"`
	ForthTimeTry   int    `json:"forthTimeTry"`
	FifthTimeTry   int    `json:"fifthTimeTry"`
	SixTimeTry     int    `json:"sixthTimeTry"`
	SeventhTimeTry int    `json:"seventhTimeTry"`
}

// GenerateReport : generate batch call report
func (f *BatchCallReport) GenerateReport(ctx context.Context, p *web.Pagination) (any, *bytes.Buffer, string, error) {
	var start, end time.Time
	if f.Start != "" {
		start, _ = time.ParseInLocation("2006-01-02", f.Start, time.Local)
	}
	if f.End != "" {
		end, _ = time.ParseInLocation("2006-01-02", f.End, time.Local)
	}
	return batchcall.Report(ctx, f.Statuses, f.BatchCallID, start, end.AddDate(0, 0, 1), p, f.FileName)
}

// Validate : validate batch call report
func (f *BatchCallReport) Validate(ctx context.Context) error {
	if err := validator.ValidateStruct(f); err != nil {
		return err
	}
	if f.Start != "" {
		_, err := time.ParseInLocation("2006-01-02", f.Start, time.Local)
		if err != nil {
			return err
		}
	}
	if f.End != "" {
		_, err := time.ParseInLocation("2006-01-02", f.End, time.Local)
		if err != nil {
			return err
		}
	}

	return nil
}

// FromMap : convert filter map to struct
func (f *BatchCallReport) FromMap(ctx context.Context, filterMap map[string]interface{}, fileName string) error {
	b, err := json.Marshal(filterMap)
	if err != nil {
		return err
	}

	if err := json.Unmarshal(b, f); err != nil {
		return err
	}

	f.FileName = fileName
	return nil

}

// Validate : validate batch call report
func (f *PendingCallBack) Validate(ctx context.Context) error {
	if err := validator.ValidateStruct(f); err != nil {
		return err
	}
	if f.Start != "" {
		_, err := time.Parse("2006-01-02", f.Start)
		if err != nil {
			return err
		}
	}
	if f.End != "" {
		_, err := time.Parse("2006-01-02", f.End)
		if err != nil {
			return err
		}
	}

	return nil
}

// FromMap : convert filter map to struct
func (f *PendingCallBack) FromMap(ctx context.Context, filterMap map[string]interface{}, fileName string) error {
	b, err := json.Marshal(filterMap)
	if err != nil {
		return err
	}

	if err := json.Unmarshal(b, f); err != nil {
		return err
	}

	f.FileName = fileName
	return nil

}

func (f *PendingCallBack) GenerateReport(ctx context.Context, p *web.Pagination) (any, *bytes.Buffer, string, error) {
	wg := sync.WaitGroup{}

	wg.Add(2)
	var err1, err2 error
	var queues queue.Queues
	var report map[string][]batchcall.PendingCallBack
	go func() {
		err1 = queues.List(ctx, nil, "")

		wg.Done()
	}()

	go func() {
		report, err2 = batchcall.PendingCallBackReport(ctx, f.Start, f.End, p, f.FileName)

		wg.Done()
	}()

	wg.Wait()
	if err1 != nil {
		return nil, nil, "", err1
	}
	if err2 != nil {
		return nil, nil, "", err2
	}

	resp := []PendingCallBackReport{}
	for key, value := range report {
		split := strings.Split(key, "*")
		tmp := PendingCallBackReport{
			Date: split[0],
		}
		if len(split) > 0 {
			queue, ok := findQueue(split[1], queues)
			if ok {
				tmp.QueueName = queue.QueueName
			}
		}

		totalCount := int64(0)
		for i := 0; i < len(value); i++ {
			totalCount += value[i].Total - value[i].SuccessCount
			if value[i].Retry == 0 || value[i].Retry == 1 {
				tmp.FirstTimeTry = int(value[i].SuccessCount)
			}
			if value[i].Retry == 2 {
				tmp.SecondTimeTry = int(value[i].SuccessCount)
			}
			if value[i].Retry == 3 {
				tmp.ThirdTimeTry = int(value[i].SuccessCount)
			}
			if value[i].Retry == 4 {
				tmp.ForthTimeTry = int(value[i].SuccessCount)
			}
			if value[i].Retry == 5 {
				tmp.FifthTimeTry = int(value[i].SuccessCount)
			}
			if value[i].Retry == 6 {
				tmp.SixTimeTry = int(value[i].SuccessCount)
			}
			if value[i].Retry == 7 {
				tmp.SeventhTimeTry = int(value[i].SuccessCount)
			}

		}
		tmp.TotalRemained = int(totalCount)
		resp = append(resp, tmp)
	}

	if f.FileName != "" {
		buff, err := writePendingCallToCSV(ctx, resp)

		return nil, buff, "csv", err
	}

	return resp, nil, "", nil

}

func writePendingCallToCSV(ctx context.Context, data []PendingCallBackReport) (*bytes.Buffer, error) {
	buffer := bytes.NewBuffer(nil)
	buffer.Write([]byte{0xEF, 0xBB, 0xBF}) //for unicode utf-8
	csvWriter := csv.NewWriter(buffer)

	if len(data) < 1 {
		return buffer, nil
	}

	keys := []string{"date", "queueName", "totalRemained", "firstTimeTry", "secondTimeTry", "thirdTimeTry", "forthTimeTry", "fifthTimeTry", "sixthTimeTry", "seventhTimeTry"}

	keyTranslate := []string{}
	for _, key := range keys {
		keyTranslate = append(keyTranslate, translate.Translate(ctx, key))
	}
	if err := csvWriter.Write(keyTranslate); err != nil {
		return buffer, err
	}

	for i := 0; i < len(data); i++ {
		row := []string{}
		date := ""
		t, err := time.Parse("2006-01-02", data[i].Date)
		if err == nil {
			date = ptime.New(t.Local()).Format("yyy-MM-dd")
		}
		row = append(row, date, data[i].QueueName, strconv.Itoa(data[i].TotalRemained), strconv.Itoa(data[i].FirstTimeTry), strconv.Itoa(data[i].SecondTimeTry), strconv.Itoa(data[i].ThirdTimeTry), strconv.Itoa(data[i].ForthTimeTry), strconv.Itoa(data[i].FifthTimeTry), strconv.Itoa(data[i].SixTimeTry), strconv.Itoa(data[i].SeventhTimeTry))
		csvWriter.Write(row)
	}

	csvWriter.Flush()

	return buffer, nil
}
