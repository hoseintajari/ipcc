package extension

import (
	"bytes"
	"company/ipcc/aecbase/db"
	"company/ipcc/aecbase/errors"
	"company/ipcc/aecbase/shared"
	"company/ipcc/aecbase/translate"
	"company/ipcc/aecbase/web"
	"company/ipcc/contactCenter/config"
	"context"
	"encoding/csv"
	"strconv"
	"time"

	ptime "github.com/yaa110/go-persian-calendar"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type AgentLeavDurationReport struct {
	Duration           float64   `json:"duration"`
	Extension          string    `bson:"extension"`
	FullName           string    `bson:"fullName"`
	Reason             string    `bson:"reason"`
	RequestTime        time.Time `bson:"requestTime"`
	Start              time.Time `bson:"start"`
	End                time.Time `bson:"end"`
	SupervisorFullName string    `bson:"supervisorFullname" json:"SupervisorFullname"`
	AdminFullName      string    `bson:"adminFullName" json:"adminFullName"`
}

type AgentReportDaily struct {
	Duration             float64 `json:"duration"`
	RequestDuration      float64 `json:"requestDuration" bson:"requestDuration"`
	Extension            string  `bson:"extension"`
	FullName             string  `bson:"fullName"`
	SupervisorFullName   string  `bson:"supervisorFullName" json:"SupervisorFullname"`
	Count                int     `bson:"count"`
	Date                 string  `bson:"date"`
	ExtraLeavingDuration int
}

func LeaveDurationReport(ctx context.Context, p *web.Pagination, start, end time.Time, userID string, fileName string, types []string) (any, *bytes.Buffer, string, error) {
	queries := []bson.M{}
	queries = append(queries, bson.M{"type": bson.M{"$in": types}})
	if !start.IsZero() {
		queries = append(queries, bson.M{"requestTime": bson.M{"$gte": start}})
	}

	if !end.IsZero() {
		queries = append(queries, bson.M{"requestTime": bson.M{"$lte": end}})
	}

	if userID != "" {
		queries = append(queries, bson.M{"userId": userID})
	}
	q := bson.M{}
	if len(queries) > 0 {
		q["$and"] = queries
	}
	op := options.Find().SetSort(bson.M{"requestTime": -1})

	resp := []AgentLeavDurationReport{}
	if fileName != "" {
		p = nil
	}

	err := db.GetDB().ReportMongoConnection().Find(ctx, q, userStatusCollection, p, &resp, op)
	if err != nil {
		return nil, nil, "", errors.NewByError(err)
	}

	if fileName == "" && p != nil {
		count, err := db.GetDB().ReportMongoConnection().CountDocuments(ctx, userStatusCollection, q)
		if err != nil {
			return nil, nil, "", errors.NewByError(err)
		}
		p.TotalCount = count
	}

	if fileName == "" {
		for i := 0; i < len(resp); i++ {
			if resp[i].Duration == 0 && !resp[i].Start.IsZero() {
				resp[i].Duration = float64(time.Since(resp[i].Start).Seconds())
			}
		}
	}

	if fileName != "" {
		buff, err := writeLeaveDurationToCSV(ctx, resp)
		return nil, buff, "csv", err
	}

	return resp, nil, "csv", nil
}

func writeLeaveDurationToCSV(ctx context.Context, data []AgentLeavDurationReport) (*bytes.Buffer, error) {
	buffer := bytes.NewBuffer(nil)
	buffer.Write([]byte{0xEF, 0xBB, 0xBF}) //for unicode utf-8
	csvWriter := csv.NewWriter(buffer)

	if len(data) < 1 {
		return buffer, nil
	}

	keys := []string{"extension", "fullname", "supervisor", "requestTime", "startLogin", "endLogin", "duration", "durationToString", "adminName"}

	keyTranslate := []string{}
	for _, key := range keys {
		keyTranslate = append(keyTranslate, translate.Translate(ctx, key))
	}
	if err := csvWriter.Write(keyTranslate); err != nil {
		return buffer, errors.NewByError(err)
	}

	for i := 0; i < len(data); i++ {
		if data[i].Duration == 0 && !data[i].Start.IsZero() {
			data[i].Duration = float64(time.Since(data[i].Start).Seconds())
		}
		start, end, request := "", "", ""
		if !data[i].Start.IsZero() {
			start = ptime.New(data[i].Start.Local()).Format("yyyy-MM-dd HH:mm:ss")
		}
		if !data[i].End.IsZero() {
			end = ptime.New(data[i].End.Local()).Format("yyyy-MM-dd HH:mm:ss")
		}
		if !data[i].RequestTime.IsZero() {
			request = ptime.New(data[i].RequestTime.Local()).Format("yyyy-MM-dd HH:mm:ss")
		}
		row := []string{}
		row = append(row, data[i].Extension, data[i].FullName, data[i].SupervisorFullName, request, start, end, strconv.FormatFloat(data[i].Duration, 'f', 2, 64), shared.DurationToDate(data[i].Duration))
		row = append(row, data[i].AdminFullName)
		csvWriter.Write(row)
	}

	csvWriter.Flush()

	return buffer, nil
}

func LeaveDailyReport(ctx context.Context, p *web.Pagination, start, end time.Time, userID string, fileName string) (any, *bytes.Buffer, string, error) {
	queries := []bson.M{}
	queries = append(queries, bson.M{"type": LeaveType})
	if !start.IsZero() {
		queries = append(queries, bson.M{"requestTime": bson.M{"$gte": start}})
	}

	if !end.IsZero() {
		queries = append(queries, bson.M{"requestTime": bson.M{"$lte": end}})
	}

	if userID != "" {
		queries = append(queries, bson.M{"userId": userID})
	}
	q := bson.M{}
	if len(queries) > 0 {
		q["$and"] = queries
	}

	pipeLine := []bson.M{}
	totalCountPipline := []bson.M{}
	localTime := config.Get().ReportTime * 60 * 1000
	pipeLine = append(pipeLine, bson.M{"$match": q})
	totalCountPipline = append(pipeLine, bson.M{"$match": q})
	pipeLine = append(pipeLine, bson.M{"$sort": bson.M{"requestTime": -1}})
	group := bson.M{
		"_id":                bson.M{"date": bson.M{"$dateToString": bson.M{"format": "%Y-%m-%d", "date": bson.M{"$add": []interface{}{"$requestTime", localTime}}}}, "userId": "$userId"},
		"extension":          bson.M{"$last": "$extension"},
		"fullName":           bson.M{"$last": "$fullName"},
		"supervisorFullName": bson.M{"$last": "$supervisorFullname"},
		"date":               bson.M{"$last": "$requestTime"},
		"duration": bson.M{"$push": bson.M{
			"duration": bson.M{"$cond": []interface{}{
				bson.M{"$eq": []interface{}{"$end", time.Time{}}},
				bson.M{"$divide": []interface{}{bson.M{"$subtract": []interface{}{time.Now(), "$start"}}, 1000}},
				"$duration",
			},
			},
			"end": "$end"}},
		"requestDuration": bson.M{"$push": bson.M{
			"duration": bson.M{"$cond": []interface{}{
				bson.M{"$eq": []interface{}{"$start", time.Time{}}},
				bson.M{"$divide": []interface{}{bson.M{"$subtract": []interface{}{time.Now(), "$requestTime"}}, 1000}},
				bson.M{"$divide": []interface{}{bson.M{"$subtract": []interface{}{"$start", "$requestTime"}}, 1000}},
			},
			},
			"end": "$start"}},
		"count": bson.M{"$sum": 1},
	}
	pipeLine = append(pipeLine, bson.M{"$group": group})
	totalCountPipline = append(totalCountPipline, bson.M{"$group": bson.M{
		"_id": bson.M{"date": bson.M{"$dateToString": bson.M{"format": "%Y-%m-%d", "date": bson.M{"$add": []interface{}{"$requestTime", localTime}}}}, "userId": "$userId"},
	}}, bson.M{"$group": bson.M{
		"_id":        nil,
		"totalCount": bson.M{"$sum": 1},
	}})

	project := bson.M{"$project": bson.M{
		"_id":                0,
		"extension":          "$extension",
		"fullName":           "$fullName",
		"supervisorFullName": "$supervisorFullName",
		"date":               bson.M{"$dateToString": bson.M{"format": "%Y-%m-%d", "date": bson.M{"$add": []interface{}{"$date", localTime}}}},
		"count":              1,
		"duration": bson.M{"$sum": bson.M{"$cond": []interface{}{
			bson.M{"$eq": []interface{}{bson.M{"$size": "$duration"}, 1}},
			bson.M{"$first": "$duration.duration"},
			bson.M{"$sum": "$duration.duration"},
		}}},
		"requestDuration": bson.M{"$sum": bson.M{"$cond": []interface{}{
			bson.M{"$eq": []interface{}{bson.M{"$size": "$requestDuration"}, 1}},
			bson.M{"$first": "$requestDuration.duration"},
			bson.M{"$sum": "$requestDuration.duration"},
		}}},
	}}

	pipeLine = append(pipeLine, project)
	if fileName == "" {
		pipeLine = append(pipeLine, bson.M{"$skip": p.Offset})
		pipeLine = append(pipeLine, bson.M{"$limit": p.Limit})
	}

	resp := []AgentReportDaily{}
	err := db.GetDB().ReportMongoConnection().Aggregate(ctx, userStatusCollection, pipeLine, &resp)
	if err != nil {
		return nil, nil, "", errors.NewByError(err)
	}

	if fileName == "" {
		count := []TotalCount{}
		if err := db.GetDB().DefaultMongoConnection().Aggregate(ctx, userStatusCollection, totalCountPipline, &count); err != nil {
			return nil, nil, "", errors.NewByError(err)
		}
		if len(count) > 0 {
			p.TotalCount = count[0].TotalCount

		}
	}

	if fileName == "" {
		for i := 0; i < len(resp); i++ {
			du := time.Duration(config.Get().LeavingDuration * int(time.Second))
			extraLeaving := int(resp[i].Duration - du.Seconds())
			if extraLeaving < 0 {
				extraLeaving = 0
			}
			resp[i].ExtraLeavingDuration = extraLeaving
		}

	}

	if fileName != "" {
		buff, err := writeLeaveDailyToCSV(ctx, resp)
		return nil, buff, "csv", err
	}

	return resp, nil, "", nil
}

func writeLeaveDailyToCSV(ctx context.Context, data []AgentReportDaily) (*bytes.Buffer, error) {
	buffer := bytes.NewBuffer(nil)
	buffer.Write([]byte{0xEF, 0xBB, 0xBF}) //for unicode utf-8

	csvWriter := csv.NewWriter(buffer)

	if len(data) < 1 {
		return buffer, nil
	}

	keys := []string{"extension", "fullname", "supervisor", "count", "duration", "durationToString", "requestDuration", "requestDurationToString", "date", "extraLeavingDuration", "extraLeavingDurationToString"}
	keyTranslate := []string{}
	for _, key := range keys {
		keyTranslate = append(keyTranslate, translate.Translate(ctx, key))
	}
	if err := csvWriter.Write(keyTranslate); err != nil {
		return buffer, errors.NewByError(err)
	}

	for i := 0; i < len(data); i++ {
		date := ""
		tmp, err := time.Parse("2006-01-02", data[i].Date)
		if err == nil {
			date = ptime.New(tmp.Local()).Format("yyyy-MM-dd")
		}
		du := time.Duration(config.Get().LeavingDuration * int(time.Second))
		extraLeaving := int(data[i].Duration - du.Seconds())
		if extraLeaving < 0 {
			extraLeaving = 0
		}
		row := []string{}
		row = append(row, data[i].Extension, data[i].FullName, data[i].SupervisorFullName, strconv.Itoa(data[i].Count), strconv.FormatFloat(data[i].Duration, 'f', 2, 64), shared.DurationToDate(data[i].Duration), strconv.FormatFloat(data[i].RequestDuration, 'f', 2, 64), shared.DurationToDate(data[i].RequestDuration), date, strconv.Itoa(extraLeaving), shared.DurationToDate(float64(extraLeaving)))
		csvWriter.Write(row)
	}
	// csvWriter.Comma = ';'
	csvWriter.Flush()

	return buffer, nil
}
