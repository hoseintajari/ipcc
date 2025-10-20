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
)

type AgentConnection struct {
	Extension  string  `bson:"extension"`
	Type       string  `bson:"type"`
	TotalCount int     `bson:"totalCount"`
	Duration   float64 `bson:"duration"`
}

type AgentConnectionDaily struct {
	Extension      string  `bson:"extension"`
	Type           string  `bson:"type"`
	TotalCount     int     `bson:"totalCount"`
	Duration       float64 `bson:"duration"`
	Date           string  `bson:"date"`
	FullName       string  `bson:"fullName"`
	SupervisorName string  `bson:"supervisorFullname"`
}

type AgentConnectionDailyReport struct {
	Extension       string
	LeaveTotalCount int
	BusyTotalCount  int
	LoginTotalCount int
	LeaveDuration   float64
	BusyDuration    float64
	LoginDuration   float64
	Date            string
	FullName        string
	SupervisorName  string
}

type AgentStatus struct {
	Extension      string  `bson:"extension"`
	Fullname       string  `bson:"fullname" json:"fullName"`
	SupervisorName string  `bson:"supervisorFullname" json:"SupervisorName"`
	TotalCount     int     `bson:"totalCount"`
	Duration       float64 `bson:"duration" json:"duration"`
	Date           string  `bson:"date"`
}

type TotalCount struct {
	TotalCount int64 `bson:"totalCount"`
}

func AgentConnectionReport(ctx context.Context, start, end time.Time, extensions []string) ([]AgentConnection, error) {
	queries := []bson.M{}

	if !start.IsZero() {
		queries = append(queries, bson.M{"requestTime": bson.M{"$gte": start}})
	}
	if !end.IsZero() {
		queries = append(queries, bson.M{"requestTime": bson.M{"$lte": end}})

	}

	if len(extensions) > 0 {
		queries = append(queries, bson.M{"extension": bson.M{"$in": extensions}})

	}
	queries = append(queries, bson.M{"extension": bson.M{"$ne": ""}})

	q := bson.M{}
	if len(queries) > 0 {
		q["$and"] = queries
	}

	q["type"] = bson.M{"$ne": AgentInQueueType}

	pipline := []bson.M{{"$match": q}}

	pipline = append(pipline, bson.M{"$sort": bson.M{"ccAgent": 1, "type": 1, "end": 1}})

	group := bson.M{
		"_id":        bson.M{"extension": "$extension", "type": "$type"},
		"totalCount": bson.M{"$sum": 1},
		"duration": bson.M{"$push": bson.M{
			"duration": bson.M{"$cond": []interface{}{
				bson.M{"$eq": []interface{}{"$end", time.Time{}}},
				bson.M{"$divide": []interface{}{bson.M{"$subtract": []interface{}{time.Now(), "$start"}}, 1000}},
				"$duration",
			},
			},
			"end": "$end"}},
	}
	pipline = append(pipline, bson.M{"$group": group})
	project := bson.M{"$project": bson.M{
		"_id":        0,
		"extension":  "$_id.extension",
		"type":       "$_id.type",
		"totalCount": 1,
		"duration": bson.M{"$sum": bson.M{"$cond": []interface{}{
			bson.M{"$eq": []interface{}{bson.M{"$size": "$duration"}, 1}},
			bson.M{"$first": "$duration.duration"},
			bson.M{"$sum": "$duration.duration"},
		}}},
	}}
	pipline = append(pipline, project)
	resp := []AgentConnection{}
	err := db.GetDB().ReportMongoConnection().Aggregate(ctx, userStatusCollection, pipline, &resp)

	return resp, err
}

func AgentStatusReport(ctx context.Context, start, end time.Time, userID string, p *web.Pagination, fileName string) ([]AgentStatus, *bytes.Buffer, string, error) {
	queries := []bson.M{}

	if !start.IsZero() {
		queries = append(queries, bson.M{"requestTime": bson.M{"$gte": start.UTC()}})
	}
	if !end.IsZero() {
		queries = append(queries, bson.M{"requestTime": bson.M{"$lte": end.UTC()}})
	}

	if userID != "" {
		queries = append(queries, bson.M{"userId": userID})
	}

	q := bson.M{}
	if len(queries) > 0 {
		q["$and"] = queries
	}
	q["type"] = StaffType
	pipliene := []bson.M{}
	totalCountPipline := []bson.M{}

	pipliene = append(pipliene, bson.M{"$match": q})
	totalCountPipline = append(totalCountPipline, bson.M{"$match": q})
	pipliene = append(pipliene, bson.M{"$sort": bson.M{"userId": 1, "end": 1}})
	localTime := config.Get().ReportTime * 60 * 1000
	group := bson.M{
		"_id":                bson.M{"date": bson.M{"$dateToString": bson.M{"format": "%Y-%m-%d", "date": bson.M{"$add": []interface{}{"$requestTime", localTime}}}}, "userId": "$userId"},
		"totalCount":         bson.M{"$sum": 1},
		"fullname":           bson.M{"$last": "$fullName"},
		"supervisorFullname": bson.M{"$last": "$supervisorFullname"},
		"extension":          bson.M{"$last": "$extension"},
		"date":               bson.M{"$last": "$requestTime"},
		"duration": bson.M{"$push": bson.M{
			"duration": bson.M{"$cond": []interface{}{
				bson.M{"$eq": []interface{}{"$end", time.Time{}}},
				bson.M{"$divide": []interface{}{bson.M{"$subtract": []interface{}{time.Now(), "$start"}}, 1000}},
				"$duration",
			},
			},
			"end": "$end"}},
	}
	pipliene = append(pipliene, bson.M{"$group": group})

	totalCountPipline = append(totalCountPipline, bson.M{"$group": bson.M{
		"_id": bson.M{"date": bson.M{"$dateToString": bson.M{"format": "%Y-%m-%d", "date": bson.M{"$add": []interface{}{"$requestTime", localTime}}}}, "userId": "$userId"},
	}}, bson.M{"$group": bson.M{
		"_id":        nil,
		"totalCount": bson.M{"$sum": 1},
	}})

	project := bson.M{
		"_id":                0,
		"totalCount":         "$totalCount",
		"date":               "$_id.date",
		"fullname":           "$fullname",
		"supervisorFullname": "$supervisorFullname",
		"extension":          "$extension",
		"duration": bson.M{"$sum": bson.M{"$cond": []interface{}{
			bson.M{"$eq": []interface{}{bson.M{"$size": "$duration"}, 1}},
			bson.M{"$first": "$duration.duration"},
			bson.M{"$sum": "$duration.duration"},
		}}},
	}
	if fileName == "" {
		pipliene = append(pipliene, bson.M{"$skip": p.Offset})
		pipliene = append(pipliene, bson.M{"$limit": p.Limit})
	}

	pipliene = append(pipliene, bson.M{"$project": project})
	pipliene = append(pipliene, bson.M{"$sort": bson.M{"date": -1}})

	resp := []AgentStatus{}
	if err := db.GetDB().DefaultMongoConnection().Aggregate(ctx, userStatusCollection, pipliene, &resp); err != nil {
		return nil, nil, "", err
	}
	if fileName == "" {
		count := []TotalCount{}
		if err := db.GetDB().DefaultMongoConnection().Aggregate(ctx, userStatusCollection, totalCountPipline, &count); err != nil {
			return nil, nil, "", err
		}
		if len(count) > 0 {
			p.TotalCount = count[0].TotalCount

		}
	}

	if fileName != "" {
		buff, err := writeAgentStatusToCSV(ctx, resp)
		return nil, buff, "csv", err
	}

	return resp, nil, "", nil
}

func writeAgentStatusToCSV(ctx context.Context, data []AgentStatus) (*bytes.Buffer, error) {
	buffer := bytes.NewBuffer(nil)
	buffer.Write([]byte{0xEF, 0xBB, 0xBF}) //for unicode utf-8
	csvWriter := csv.NewWriter(buffer)

	if len(data) < 1 {
		return buffer, nil
	}

	keys := []string{"date", "extension", "fullname", "supervisor", "totalCount", "duration", "durationToString"}

	keyTranslate := []string{}
	for _, key := range keys {
		keyTranslate = append(keyTranslate, translate.Translate(ctx, key))
	}
	if err := csvWriter.Write(keyTranslate); err != nil {
		return buffer, err
	}

	for i := 0; i < len(data); i++ {
		date := ""
		tmp, err := time.Parse("2006-01-02", data[i].Date)
		if err == nil {
			date = ptime.New(tmp.Local()).Format("yyyy-MM-dd")
		}
		row := []string{}
		row = append(row, date, data[i].Extension, data[i].Fullname, data[i].SupervisorName, strconv.Itoa(data[i].TotalCount), strconv.FormatFloat(data[i].Duration, 'f', 2, 64), shared.DurationToDate(data[i].Duration))
		csvWriter.Write(row)
	}

	csvWriter.Flush()

	return buffer, nil
}

func AgentConnectionReportDaily(ctx context.Context, start, end time.Time, extensions []string, p *web.Pagination) (map[string]AgentConnectionDailyReport, error) {
	queries := []bson.M{}
	if !start.IsZero() {
		queries = append(queries, bson.M{"requestTime": bson.M{"$gte": start}})
	}
	if !end.IsZero() {
		queries = append(queries, bson.M{"requestTime": bson.M{"$lte": end}})

	}

	if len(extensions) > 0 {
		queries = append(queries, bson.M{"extension": bson.M{"$in": extensions}})

	}
	queries = append(queries, bson.M{"extension": bson.M{"$ne": ""}})

	q := bson.M{}
	if len(queries) > 0 {
		q["$and"] = queries
	}

	q["type"] = bson.M{"$ne": AgentInQueueType}
	totalCountPipline := []bson.M{}
	totalCountPipline = append(totalCountPipline, bson.M{"$match": q})

	pipline := []bson.M{{"$match": q}}

	pipline = append(pipline, bson.M{"$sort": bson.M{"ccAgent": 1, "type": 1, "end": 1}})
	localTime := config.Get().ReportTime * 60 * 1000
	group := bson.M{
		"_id":                bson.M{"date": bson.M{"$dateToString": bson.M{"format": "%Y-%m-%d", "date": bson.M{"$add": []interface{}{"$requestTime", localTime}}}}, "extension": "$extension", "type": "$type"},
		"totalCount":         bson.M{"$sum": 1},
		"fullName":           bson.M{"$last": "$fullName"},
		"supervisorFullname": bson.M{"$last": "$supervisorFullname"},
		"duration": bson.M{"$push": bson.M{
			"duration": bson.M{"$cond": []interface{}{
				bson.M{"$eq": []interface{}{"$end", time.Time{}}},
				bson.M{"$divide": []interface{}{bson.M{"$subtract": []interface{}{time.Now(), "$start"}}, 1000}},
				"$duration",
			},
			},
			"end": "$end"}},
	}
	pipline = append(pipline, bson.M{"$group": group})
	totalCountPipline = append(totalCountPipline, bson.M{"$group": bson.M{
		"_id": bson.M{"date": bson.M{"$dateToString": bson.M{"format": "%Y-%m-%d", "date": bson.M{"$add": []interface{}{"$requestTime", localTime}}}}, "extension": "$extension", "type": "$type"},
	}}, bson.M{"$group": bson.M{
		"_id":        nil,
		"totalCount": bson.M{"$sum": 1},
	}})
	project := bson.M{"$project": bson.M{
		"_id":                0,
		"date":               "$_id.date",
		"extension":          "$_id.extension",
		"fullName":           "$fullName",
		"supervisorFullname": "$supervisorFullname",
		"type":               "$_id.type",
		"totalCount":         1,
		"duration": bson.M{"$sum": bson.M{"$cond": []interface{}{
			bson.M{"$eq": []interface{}{bson.M{"$size": "$duration"}, 1}},
			bson.M{"$first": "$duration.duration"},
			bson.M{"$sum": "$duration.duration"},
		}}},
	}}
	pipline = append(pipline, project)
	if p.Limit > 0 {
		pipline = append(pipline, bson.M{"$skip": p.Offset})
		pipline = append(pipline, bson.M{"$limit": p.Limit})

	}

	if p != nil {
		count := []TotalCount{}
		if err := db.GetDB().DefaultMongoConnection().Aggregate(ctx, userStatusCollection, totalCountPipline, &count); err != nil {
			return nil, err
		}
		if len(count) > 0 {
			p.TotalCount = count[0].TotalCount

		}
	}

	resp := []AgentConnectionDaily{}
	err := db.GetDB().ReportMongoConnection().Aggregate(ctx, userStatusCollection, pipline, &resp)
	if err != nil {
		return nil, errors.NewByError(err)
	}

	finalResp := make(map[string]AgentConnectionDailyReport)
	for _, v := range resp {
		if tmp, ok := finalResp[v.Date+v.Extension]; ok {
			if tmp.FullName == "" {
				tmp.FullName = v.FullName
			}
			if tmp.SupervisorName == "" {
				tmp.SupervisorName = v.SupervisorName
			}
			if v.Type == BusyType {
				tmp.BusyDuration = v.Duration
				tmp.BusyTotalCount = v.TotalCount
			}
			if v.Type == LeaveType {
				tmp.LeaveDuration = v.Duration
				tmp.LeaveTotalCount = v.TotalCount
			}
			if v.Type == StaffType {
				tmp.LoginDuration = v.Duration
				tmp.LoginTotalCount = v.TotalCount
			}
			finalResp[v.Date+v.Extension] = tmp
			continue
		}
		tmp := AgentConnectionDailyReport{
			Extension:      v.Extension,
			Date:           v.Date,
			FullName:       v.FullName,
			SupervisorName: v.SupervisorName,
		}
		if v.Type == BusyType {
			tmp.BusyDuration = v.Duration
			tmp.BusyTotalCount = v.TotalCount
		}
		if v.Type == LeaveType {
			tmp.LeaveDuration = v.Duration
			tmp.LeaveTotalCount = v.TotalCount
		}
		if v.Type == StaffType {
			tmp.LoginDuration = v.Duration
			tmp.LoginTotalCount = v.TotalCount
		}

		finalResp[v.Date+v.Extension] = tmp
	}
	return finalResp, err
}
