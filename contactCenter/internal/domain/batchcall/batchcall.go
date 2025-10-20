package batchcall

import (
	"bytes"
	"company/ipcc/aecbase/db"
	"company/ipcc/aecbase/errors"
	"company/ipcc/aecbase/jwt"
	"company/ipcc/aecbase/log"
	"company/ipcc/aecbase/translate"
	"company/ipcc/aecbase/web"
	"company/ipcc/contactCenter/internal/domain/agent"
	calldata "company/ipcc/contactCenter/internal/domain/callData"
	"company/ipcc/contactCenter/internal/domain/core"
	"context"
	"encoding/csv"
	"mime/multipart"
	"strconv"
	"strings"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/tealeg/xlsx"
	ptime "github.com/yaa110/go-persian-calendar"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

var (
	batchCallCollectionName = "batch_call"
	phoneCollectionName     = "batch_call_phone"
)

const (
	batchCallFailedStatus   = "call_failed"
	batchCallMadeStatus     = "call_made"
	batchCallNoAnswerStatus = "call_no_answer"
	batchCallAnswerStatus   = "call_answered"
	batchCallFinishStatus   = "call_finish"
)

// BatchCall :
type BatchCall struct {
	ID             primitive.ObjectID `bson:"_id"`
	StartTime      string             `bson:"startTime,omitempty"`
	Retry          int                `bson:"retry"`
	StartWorkTime  string             `bson:"startWorkTime,omitempty"`
	EndWorkTime    string             `bson:"endWorkTime,omitempty"`
	IsCustomerWait bool               `bson:"isCustomerWait"`
	QueueID        string             `bson:"queueId"`
	Enable         bool               `bson:"enable"`
	Name           string             `bson:"name"`
	Phones         Phones             `bson:"-"`
	Done           bool               `bson:"done"`
	CreatedAt      time.Time          `bson:"createdAt,omitempty"`
}

// Phones : list of phone
type Phones []Phone

// BatchCalls : list of batch call
type BatchCalls []BatchCall

func (ps *Phones) reportRest(ctx context.Context, agents []core.Agent) []echo.Map {
	resp := make([]echo.Map, 0)

	for _, p := range *ps {
		agent := findAgents(agents, p.CCAgent)

		resp = append(resp, echo.Map{
			"phone":           p.Phone,
			"name":            p.Name,
			"status":          translate.Translate(ctx, p.Status),
			"agent_name":      agent.AgentName,
			"agent_extension": fetchExtensionByContact(agent.AgentContact),
			"startTime":       p.StartTime,
			"endTime":         p.EndTime,
			"lastTry":         p.LastTry,
		})
	}

	return resp
}

type PendingCallBack struct {
	Date         string `json:"date"`
	Total        int64  `json:"total"`
	Retry        int    `json:"retry"`
	Queue        string `json:"queue"`
	SuccessCount int64  `bson:"successCount" json:"successCount"`
}

// Phone :
type Phone struct {
	ID          primitive.ObjectID `bson:"_id"`
	BatchCallID primitive.ObjectID `bson:"batchCallId"`
	Phone       string             `bson:"phone"`
	Name        string             `bson:"name"`
	Retry       int                `bson:"retry"`
	Status      string             `json:"status"`
	CCAgent     string             `bson:"ccAgent"`
	StartTime   time.Time          `bson:"startTime"`
	EndTime     time.Time          `bson:"endTime"`
	LastTry     time.Time          `bson:"lastTry"`
	CreatedAt   string             `bson:"createdAt,omitempty"`
	Queue       string             `bson:"queue"`
}

// Upsert : upsert batch call and phone
func (b *BatchCall) Upsert(ctx context.Context, file *multipart.FileHeader) error {
	fetchPhones, err := fetchPhoneFromFile(file)
	if err != nil {
		return errors.NewByError(err)
	}
	b.Phones = fetchPhones
	if !b.ID.IsZero() {
		if b.isDone(ctx) {
			return errors.New(errors.JobIsDone)
		}
		tmp := new(BatchCall)
		tmp.ID = b.ID
		if err := tmp.load(ctx); err != nil {
			return errors.NewByError(err)
		}

		if err := db.GetDB().DefaultMongoConnection().UpdateOne(ctx, batchCallCollectionName, bson.M{"_id": b.ID}, bson.M{"$set": b}); err != nil {
			return errors.NewByError(err)
		}
		if len(b.Phones) > 0 {
			if err := b.Phones.Upsert(ctx, b.ID, tmp.StartTime, tmp.QueueID); err != nil {
				return errors.NewByError(err)
			}
		}
		return nil
	}
	b.ID = primitive.NewObjectID()
	b.CreatedAt = time.Now()
	if err := db.GetDB().DefaultMongoConnection().InsertOne(ctx, batchCallCollectionName, b); err != nil {
		return errors.NewByError(err)
	}

	if len(b.Phones) > 0 {
		return b.Phones.Upsert(ctx, b.ID, b.StartTime, b.QueueID)
	}
	return nil
}

// List : list batch call
func (bs *BatchCalls) List(ctx context.Context, p *web.Pagination) error {
	err := db.GetDB().DefaultMongoConnection().Find(ctx, bson.M{}, batchCallCollectionName, p, bs)
	if err != nil {
		return errors.NewByError(err)
	}

	count, err := db.GetDB().DefaultMongoConnection().CountDocuments(ctx, batchCallCollectionName, bson.M{})
	if err != nil {
		return errors.NewByError(err)
	}
	p.TotalCount = count
	return nil
}

// Delete : delete batch call
func (b *BatchCall) Delete(ctx context.Context) error {
	if err := db.GetDB().DefaultMongoConnection().DeleteOne(ctx, batchCallCollectionName, bson.M{"_id": b.ID}); err != nil {
		return errors.NewByError(err)
	}

	DeletePhoneByBatchID(ctx, b.ID)
	return nil
}

// Load : load batch call
func (b *BatchCall) Load(ctx context.Context, p *web.Pagination) error {
	err := db.GetDB().DefaultMongoConnection().FindOne(ctx, bson.M{"_id": b.ID}, batchCallCollectionName, b)
	if err != nil {
		return errors.NewByError(err)
	}

	if err := b.Phones.LoadByBatchID(ctx, b.ID, p); err != nil {
		return errors.NewByError(err)
	}
	return nil
}

// Upsert : upsert phone
func (ps *Phones) Upsert(ctx context.Context, batchCallID primitive.ObjectID, createdAt, queue string) error {
	if len(*ps) == 0 {
		return nil
	}
	models := []mongo.WriteModel{}
	phoneNumbers := []string{}
	for _, p := range *ps {
		p.BatchCallID = batchCallID
		set := bson.M{"phone": p.Phone, "name": p.Name, "batchCallId": batchCallID, "createdAt": createdAt, "queue": queue}

		tmp := []mongo.WriteModel{
			mongo.NewUpdateOneModel().SetFilter(bson.M{"phone": p.Phone, "batchCallId": batchCallID}).SetUpdate(bson.M{"$set": set}).SetUpsert(true),
		}
		phoneNumbers = append(phoneNumbers, p.Phone)
		models = append(models, tmp...)
	}

	_, err := db.GetDB().DefaultMongoConnection().BulkWrite(ctx, phoneCollectionName, models)
	if err != nil {
		return errors.NewByError(err)
	}

	if err := db.GetDB().DefaultMongoConnection().DeleteMany(ctx, phoneCollectionName, bson.M{"phone": bson.M{"$nin": phoneNumbers}, "batchCallId": batchCallID}); err != nil {
		return errors.NewByError(err)
	}
	return nil

}

// LoadByBatchID : load phone by batch call id
func (ps *Phones) LoadByBatchID(ctx context.Context, batchCallID primitive.ObjectID, p *web.Pagination) error {
	q := bson.M{"batchCallId": batchCallID}
	err := db.GetDB().DefaultMongoConnection().Find(ctx, q, phoneCollectionName, p, ps)
	if err != nil {
		return errors.NewByError(err)
	}

	count, err := db.GetDB().DefaultMongoConnection().CountDocuments(ctx, phoneCollectionName, q)
	p.TotalCount = count
	return err
}

// DeletePhoneByBatchID : remove phones by batch call id
func DeletePhoneByBatchID(ctx context.Context, batchCallID primitive.ObjectID) error {
	q := bson.M{"batchCallId": batchCallID}
	if err := db.GetDB().DefaultMongoConnection().DeleteMany(ctx, phoneCollectionName, q); err != nil {
		return errors.NewByError(err)
	}
	return nil
}

func fetchPhoneFromFile(file *multipart.FileHeader) ([]Phone, error) {
	if file == nil {
		return nil, nil
	}
	f, err := file.Open()
	if err != nil {
		return nil, errors.NewByError(err)
	}

	defer f.Close()

	excelFile, err := xlsx.OpenReaderAt(f, file.Size)
	if err != nil {
		return nil, errors.NewByError(err)
	}
	resp := []Phone{}
	for _, sh := range excelFile.Sheets {
		for i, row := range sh.Rows {
			if i == 0 {
				continue
			}

			if len(row.Cells) < 2 {
				continue
			}
			phone, err := row.Cells[0].Float()
			if err != nil {
				continue
			}
			phoneStr := strconv.FormatFloat(phone, 'f', -1, 64)

			phoneStr = strings.ReplaceAll(phoneStr, "+98", "98")

			//if not start with 98 => add 0 to phone
			// use  len(phoneStr) > 7 for our test env (we don't have real phone)
			if !strings.HasPrefix(phoneStr, "98") && !strings.HasPrefix(phoneStr, "0") && len(phoneStr) > 7 {
				phoneStr = "0" + phoneStr
			}

			name := row.Cells[1].String()
			if phone != 0 {
				resp = append(resp, Phone{
					Phone: phoneStr,
					Name:  name,
				})
			}
		}
	}

	return resp, nil

}

func (bs *BatchCalls) findActiveBatchCall(ctx context.Context) error {
	q := bson.M{"enable": true, "done": false}

	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	err := db.GetDB().DefaultMongoConnection().Find(ctx, q, batchCallCollectionName, nil, bs)
	defer cancel()
	if err != nil {
		log.SetResponseBodyToLoggerContext(ctx, "findActiveBatchCall : error"+err.Error())
	}
	return err

}

func (b *BatchCall) isDone(ctx context.Context) bool {
	q := bson.M{"_id": b.ID, "done": true}

	count, err := db.GetDB().DefaultMongoConnection().CountDocuments(ctx, batchCallCollectionName, q)

	if err != nil {
		return true
	}
	return count > 0
}

func (b *BatchCall) load(ctx context.Context) error {

	if err := db.GetDB().DefaultMongoConnection().FindOne(ctx, bson.M{"_id": b.ID}, batchCallCollectionName, b); err != nil {
		return errors.NewByError(err)
	}

	return nil
}

// updateCallStatus : update batch call
func updateCallStatus(eventName, callID, hangupCause, flowBillsec string, isOutbound bool, eventTime int, ccAgent string) {

	id, err := primitive.ObjectIDFromHex(callID)
	if err != nil {
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	ctx = log.NewContextWithValue(ctx, "", "update batch call", "", 200, "", "", log.GetTypeValueDomain(), "", "", "", "", time.Now())
	ctx = log.SetRequestBodyToLoggerContext(ctx, callID)

	q := bson.M{"_id": id, "$or": []bson.M{
		//event raised by delay ignored
		{"lastStatusTime": bson.M{"$lte": eventTime}},
		{"lastStatusTime": bson.M{"$exists": false}},
	}}

	newStatus := status(eventName, isOutbound, flowBillsec, hangupCause)
	updateBody := bson.M{"status": newStatus, "lastStatusTime": eventTime}
	if newStatus != batchCallAnswerStatus {
		updateBody["endTime"] = time.Now()
	}
	if ccAgent != "" {
		updateBody["ccAgent"] = ccAgent
		a := new(agent.Agent)
		a.GetByUUID(ctx, ccAgent)
		rdb, err := db.GETRedisDB("user-extension")
		user := new(jwt.UserToken)
		if err == nil {
			rdb.Client.Get(ctx, a.Extension()).Scan(user)
		}

		c := &calldata.CallData{
			UserID:             user.ID,
			Extension:          a.Extension(),
			Count:              1,
			Type:               calldata.TransferToAuto,
			CCAgent:            ccAgent,
			SupervisorFullName: user.Properties["supervisorFullname"],
			SupervisorUserID:   user.Properties["supervisorId"],
		}

		go c.Insert(ctx, "")
	}

	if err := db.GetDB().DefaultMongoConnection().UpdateOne(ctx, phoneCollectionName, q, bson.M{"$set": updateBody}); err != nil {
		ctx = log.SetRequestBodyToLoggerContext(ctx, q)
		ctx = log.SetResponseBodyToLoggerContext(ctx, updateBody)
		log.Error(ctx, "error update batch call status : "+err.Error())
		return
	}
}

func status(name string, isOutbound bool, flowBillsec, hangupCause string) string {
	switch name {
	case "CHANNEL_ANSWER":
		return batchCallAnswerStatus

	case "CHANNEL_HANGUP_COMPLETE":
		if isOutbound {
			if hangupCause == "NORMAL_CLEARING" && flowBillsec != "0" {
				return batchCallFinishStatus
			}
			return batchCallNoAnswerStatus
		}

	}

	return batchCallMadeStatus
}

// Report : report batch call
func Report(ctx context.Context, statuses []string, batchCallID primitive.ObjectID, start, end time.Time, p *web.Pagination, fileName string) (any, *bytes.Buffer, string, error) {
	q := bson.M{}
	if !batchCallID.IsZero() {
		q["batchCallId"] = batchCallID
	}

	if !start.IsZero() {
		q["lastTry"] = bson.M{"$gte": start}
	}
	if !end.IsZero() {
		q["lastTry"] = bson.M{"$lte": end}
	}

	if len(statuses) > 0 {
		q["status"] = bson.M{"$in": statuses}
	}

	if fileName != "" {
		p = nil
	}
	ps := new(Phones)
	err := db.GetDB().ReportMongoConnection().FindByLowMemory(ctx, q, phoneCollectionName, p, ps)
	if err != nil {
		return nil, nil, "", errors.NewByError(err)
	}
	uuids := []string{}

	if len(*ps) < 20 {
		for _, c := range *ps {
			if c.CCAgent == "" {
				continue
			}
			uuids = append(uuids, c.CCAgent)
		}
	}
	agents, _ := core.GetAllAgentByUUID(ctx, uuids, "call_center_agent_uuid,agent_name,agent_contact")

	if fileName != "" {
		buf, err := generateReport(ctx, ps, agents)
		if err != nil {
			return nil, nil, "", errors.NewByError(err)
		}
		return nil, buf, "csv", nil
	}

	p.TotalCount, err = db.GetDB().ReportMongoConnection().CountDocuments(ctx, phoneCollectionName, q)
	if err != nil {
		return nil, nil, "", errors.NewByError(err)
	}
	return ps.reportRest(ctx, agents), nil, "", nil
}

func generateReport(ctx context.Context, datas *Phones, agents []core.Agent) (*bytes.Buffer, error) {
	buffer := bytes.NewBuffer(nil)
	buffer.Write([]byte{0xEF, 0xBB, 0xBF}) //for unicode utf-8
	csvWriter := csv.NewWriter(buffer)

	if len(*datas) < 1 {
		return buffer, nil
	}

	Keys := []string{"phone", "name", "status", "agentName", "agentExtension", "startTime", "endTime", "lastTry"}
	keyTranslate := []string{}
	for _, key := range Keys {
		keyTranslate = append(keyTranslate, translate.Translate(ctx, key))
	}
	if err := csvWriter.Write(keyTranslate); err != nil {
		return buffer, errors.NewByError(err)
	}

	for _, p := range *datas {
		row := []string{}
		startTime := ""
		if !p.StartTime.IsZero() {
			startTime = ptime.New(p.StartTime.Local()).Format("yyyy-MM-dd HH:mm")
		}
		endTime := ""
		if !p.EndTime.IsZero() {
			endTime = ptime.New(p.EndTime.Local()).Format("yyyy-MM-dd HH:mm")
		}
		lastTry := ""
		if !p.LastTry.IsZero() {
			lastTry = ptime.New(p.LastTry.Local()).Format("yyyy-MM-dd HH:mm")
		}

		agent := findAgents(agents, p.CCAgent)

		row = append(row, p.Phone, p.Name, translate.Translate(ctx, p.Status), agent.AgentName, fetchExtensionByContact(agent.AgentContact), startTime, endTime, lastTry)
		csvWriter.Write(row)
	}

	csvWriter.Flush()

	return buffer, nil
}

func findAgents(agents []core.Agent, uuid string) core.Agent {
	for _, a := range agents {
		if a.CallCenterAgentUUID == uuid {
			return a
		}
	}
	return core.Agent{}
}

func fetchExtensionByContact(contact string) string {
	if contact == "" {
		return ""
	}
	splited := strings.Split(contact, "/")
	if len(splited) < 2 {
		return ""
	}

	return strings.Split(splited[1], "@")[0]
}

func PendingCallBackReport(ctx context.Context, start, end string, p *web.Pagination, fileName string) (map[string][]PendingCallBack, error) {
	queries := []bson.M{}

	if start != "" {
		queries = append(queries, bson.M{"createdAt": bson.M{"$gte": start}})
	}
	if end != "" {
		queries = append(queries, bson.M{"createdAt": bson.M{"$lte": end}})
	}
	q := bson.M{}

	if len(queries) > 0 {
		q["$and"] = queries
	}

	pipLine := []bson.M{}
	pipLineCount := []bson.M{}
	pipLine = append(pipLine, bson.M{"$match": q})
	pipLineCount = append(pipLineCount, bson.M{"$match": q})

	group := bson.M{
		"_id": bson.M{"date": "$createdAt", "retry": "$retry", "queueId": "$queue", "status": bson.M{"$cond": bson.M{
			"if":   bson.M{"$in": []interface{}{"$status", []string{"call_answered", "call_finish"}}},
			"then": "success",
			"else": "unsuccess",
		}}},
		"successCount": bson.M{"$sum": bson.M{"$cond": bson.M{
			"if":   bson.M{"$in": []interface{}{"$status", []string{"call_answered", "call_finish"}}},
			"then": 1,
			"else": 0,
		}}},
		"totalCount": bson.M{"$sum": 1},
	}

	pipLine = append(pipLine, bson.M{"$group": group})
	pipLineCount = append(pipLineCount, bson.M{"$group": bson.M{
		"_id": bson.M{"date": "$createdAt", "queueId": "$queue"}}})
	pipLineCount = append(pipLineCount, bson.M{"$group": bson.M{
		"_id":        nil,
		"totalCount": bson.M{"$sum": 1},
	}})

	project := bson.M{
		"date":         "$_id.date",
		"_id":          0,
		"total":        "$totalCount",
		"retry":        "$_id.retry",
		"queue":        "$_id.queueId",
		"successCount": "$successCount",
	}

	pipLine = append(pipLine, bson.M{"$project": project})
	if fileName == "" {
		pipLine = append(pipLine, bson.M{"$skip": p.Offset})
		pipLine = append(pipLine, bson.M{"$limit": p.Limit})
	}
	tmp := []PendingCallBack{}

	err := db.GetDB().ReportMongoConnection().Aggregate(ctx, phoneCollectionName, pipLine, &tmp)
	if err != nil {
		return nil, errors.NewByError(err)
	}

	type TotalCount struct {
		TotalCount int64 `bson:"totalCount"`
	}

	if fileName == "" {
		count := []TotalCount{}
		if err := db.GetDB().DefaultMongoConnection().Aggregate(ctx, phoneCollectionName, pipLineCount, &count); err != nil {
			return nil, errors.NewByError(err)
		}
		if len(count) > 0 {
			p.TotalCount = count[0].TotalCount

		}
	}

	resp := make(map[string][]PendingCallBack)

	for i := 0; i < len(tmp); i++ {
		slice := resp[tmp[i].Date+"*"+tmp[i].Queue]
		slice = append(slice, tmp[i])
		resp[tmp[i].Date+"*"+tmp[i].Queue] = slice
	}

	return resp, nil
}
