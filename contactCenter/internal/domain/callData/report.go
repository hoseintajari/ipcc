package calldata

import (
	"company/ipcc/aecbase/db"
	"company/ipcc/aecbase/errors"
	"company/ipcc/contactCenter/config"
	"context"
	"time"

	"go.mongodb.org/mongo-driver/bson"
)

type AgentConnectionReport struct {
	Extension  string `bson:"extension"`
	Type       string `bson:"type"`
	TotalCount int    `bson:"totalCount"`
}

type AgentConnectionReportDaily struct {
	Extension  string `bson:"extension"`
	Type       string `bson:"type"`
	TotalCount int    `bson:"totalCount"`
	Date       string `bson:"date"`
}

func AgentCallDataReport(ctx context.Context, start, end time.Time, extensions []string) ([]AgentConnectionReport, error) {

	queries := []bson.M{}

	if !start.IsZero() {
		queries = append(queries, bson.M{"date": bson.M{"$gte": start}})
	}
	if !end.IsZero() {
		queries = append(queries, bson.M{"date": bson.M{"$lte": end}})

	}

	if len(extensions) > 0 {
		queries = append(queries, bson.M{"extension": bson.M{"$in": extensions}})
	}

	queries = append(queries, bson.M{"extensions": bson.M{"$ne": ""}})

	q := bson.M{}
	if len(queries) > 0 {
		q["$and"] = queries
	}

	pipline := []bson.M{{"$match": q}}
	group := bson.M{
		"_id":        bson.M{"extension": "$extension", "type": "$type"},
		"totalCount": bson.M{"$sum": "$count"},
	}
	pipline = append(pipline, bson.M{"$group": group})

	project := bson.M{"$project": bson.M{
		"_id":        0,
		"extension":  "$_id.extension",
		"type":       "$_id.type",
		"totalCount": 1,
	}}
	pipline = append(pipline, project)

	resp := []AgentConnectionReport{}
	err := db.GetDB().ReportMongoConnection().Aggregate(ctx, callDataCollectionName, pipline, &resp)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

func AgentCallDataReportDaily(ctx context.Context, start, end time.Time, extensions []string) ([]AgentConnectionReportDaily, error) {

	queries := []bson.M{}

	if !start.IsZero() {
		queries = append(queries, bson.M{"date": bson.M{"$gte": start}})
	}
	if !end.IsZero() {
		queries = append(queries, bson.M{"date": bson.M{"$lte": end}})

	}

	if len(extensions) > 0 {
		queries = append(queries, bson.M{"extension": bson.M{"$in": extensions}})
	}

	queries = append(queries, bson.M{"extensions": bson.M{"$ne": ""}})

	q := bson.M{}
	if len(queries) > 0 {
		q["$and"] = queries
	}

	localTime := config.Get().ReportTime * 60 * 1000
	pipline := []bson.M{{"$match": q}}
	group := bson.M{
		"_id":        bson.M{"date": bson.M{"$dateToString": bson.M{"format": "%Y-%m-%d", "date": bson.M{"$add": []interface{}{"$requestTime", localTime}}}}, "extension": "$extension", "type": "$type"},
		"totalCount": bson.M{"$sum": "$count"},
	}
	pipline = append(pipline, bson.M{"$group": group})

	project := bson.M{"$project": bson.M{
		"_id":        0,
		"date":       "$_id.date",
		"extension":  "$_id.extension",
		"type":       "$_id.type",
		"totalCount": 1,
	}}
	pipline = append(pipline, project)

	resp := []AgentConnectionReportDaily{}
	err := db.GetDB().ReportMongoConnection().Aggregate(ctx, callDataCollectionName, pipline, &resp)
	if err != nil {
		return nil, errors.NewByError(err)
	}
	return resp, nil
}
