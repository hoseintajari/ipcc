package callback

import (
	"bytes"
	"company/ipcc/aecbase/db"
	"company/ipcc/aecbase/errors"
	"company/ipcc/aecbase/log"
	"company/ipcc/aecbase/translate"
	"company/ipcc/aecbase/web"
	"company/ipcc/contactCenter/internal/domain/core"
	"context"
	"encoding/csv"
	"strconv"
	"strings"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/percipia/eslgo"
	ptime "github.com/yaa110/go-persian-calendar"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var (
	callbackCollectionName        = "callback"
	callbackSettingCollectionName = "callback_setting"
	callbackStatusFailed          = "failed"
	callbackStatusMade            = "made_call"
	callbackStatusNotAnswered     = "not_answered"
	callbackStatusAnswered        = "answered"
	callbackStatusFinished        = "finished"
)

// Setting : callback setting
type Setting struct {
	ID            primitive.ObjectID `bson:"_id"`
	StartTime     string             `bson:"startTime,omitempty"`
	StartWorkTime string             `bson:"startWorkTime,omitempty"`
	EndWorkTime   string             `bson:"endWorkTime,omitempty"`
	Enable        bool               `bson:"enable"`
	QueueIDs      []string           `bson:"queueIds"`
}

// CallBack : callback struct
type CallBack struct {
	ID        primitive.ObjectID `bson:"_id"`
	Queue     string             `bson:"queue"`
	Phone     string             `bson:"phone"`
	Status    string             `json:"status"`
	CCAgent   string             `bson:"ccAgent"`
	StartTime time.Time          `bson:"startTime"`
	EndTime   time.Time          `bson:"endTime"`
}

// CallBacks : callback array
type CallBacks []CallBack

// HandleFS : handle freeswitch event
func HandleFS(event *eslgo.Event) {
	// handle freeswitch event
	switch event.GetName() {
	case "CHANNEL_HANGUP_COMPLETE", "CHANNEL_ANSWER":
		callID := event.GetHeader("Variable_callBackId")
		hanguCause := event.GetHeader("Variable_hangup_cause")
		flowBillsec := event.GetHeader("Variable_flow_billsec")
		isOutbound := event.GetHeader("Variable_is_outbound")
		eventTime := event.GetHeader("Event-Date-Timestamp")
		eventTimeUnix, _ := strconv.Atoi(eventTime)
		ccAgent := event.GetHeader("Variable_cc_agent")
		if event.GetHeader("Variable_cc_cancel_reason") == "EXIT_WITH_KEY" {
			insertIntoCallback(event)
		}
		if callID != "" {
			updateCallBackStatus(event.GetName(), callID, hanguCause, flowBillsec, isOutbound == "true", eventTimeUnix, ccAgent)
		}
	}
}
func insertIntoCallback(event *eslgo.Event) {
	ccQueue := event.GetHeader("Variable_cc_queue")
	ccPhone := event.GetHeader("Variable_caller_id_number")

	ccPhone = preparePhoneNumber(ccPhone)
	c := CallBack{
		ID:    primitive.NewObjectID(),
		Queue: ccQueue,
		Phone: ccPhone,
	}
	ctx := log.NewContextWithValue(context.Background(), c, "", "", 200, "", "", log.EventLayer, "", "freeswitch", "", "", time.Now())

	if !queueExists(ctx, c.Queue) {
		return
	}

	err := db.GetDB().DefaultMongoConnection().InsertOne(ctx, callbackCollectionName, c)
	if err != nil {
		log.Error(ctx, "error inserting callback into db : "+err.Error())
	}

	return
}

func queueExists(ctx context.Context, queue string) bool {
	q := bson.M{"$or": []bson.M{
		{"queueIds": queue},
		{"queueIds": []string{}},
	}}

	count, err := db.GetDB().DefaultMongoConnection().CountDocuments(ctx, callbackSettingCollectionName, q)
	if err != nil {
		return false
	}

	return count > 0
}

func (s *Setting) findCallbackSetting(ctx context.Context) error {
	q := bson.M{"enable": true}
	err := db.GetDB().DefaultMongoConnection().FindOne(ctx, q, callbackSettingCollectionName, s)
	if err != nil {
		return errors.NewByError(err)
	}
	return nil
}

func (cs *CallBacks) findCallBacks(ctx context.Context, q bson.M, op *options.FindOptions) error {
	err := db.GetDB().DefaultMongoConnection().Find(ctx, q, callbackCollectionName, nil, cs, op)
	if err != nil {
		return errors.NewByError(err)
	}
	return nil
}

// updateCallBackStatus : update callback
func updateCallBackStatus(eventName, callID, hangupCause, flowBillsec string, isOutbound bool, eventTime int, ccAgent string) {

	id, err := primitive.ObjectIDFromHex(callID)
	if err != nil {
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	ctx = log.NewContextWithValue(ctx, "", "update callback ", "", 200, "", "", log.GetTypeValueDomain(), "", "", "", "", time.Now())
	ctx = log.SetRequestBodyToLoggerContext(ctx, callID)

	q := bson.M{"_id": id, "$or": []bson.M{
		//event raised by delay ignored
		{"lastStatusTime": bson.M{"$lte": eventTime}},
		{"lastStatusTime": bson.M{"$exists": false}},
	}}

	newStatus := status(eventName, isOutbound, flowBillsec, hangupCause)
	updateBody := bson.M{"status": newStatus, "lastStatusTime": eventTime}
	if newStatus != callbackStatusAnswered {
		updateBody["endTime"] = time.Now()
	}
	if ccAgent != "" {
		updateBody["ccAgent"] = ccAgent
	}

	if err := db.GetDB().DefaultMongoConnection().UpdateOne(ctx, callbackCollectionName, q, bson.M{"$set": updateBody}); err != nil {
		ctx = log.SetRequestBodyToLoggerContext(ctx, q)
		ctx = log.SetResponseBodyToLoggerContext(ctx, updateBody)
		log.Error(ctx, "error update batch call status : "+err.Error())
		return
	}
}

func status(name string, isOutbound bool, flowBillsec, hangupCause string) string {
	switch name {
	case "CHANNEL_ANSWER":
		return callbackStatusAnswered

	case "CHANNEL_HANGUP_COMPLETE":
		if isOutbound {
			if hangupCause == "NORMAL_CLEARING" && flowBillsec != "0" {
				return callbackStatusFinished
			}
			return callbackStatusNotAnswered
		}

	}

	return callbackStatusMade
}

// Upsert : upsert callback
func (s *Setting) Upsert(ctx context.Context) error {
	if !s.ID.IsZero() {
		q := bson.M{"_id": s.ID}
		if err := db.GetDB().DefaultMongoConnection().UpdateOne(ctx, callbackSettingCollectionName, q, bson.M{"$set": s}); err != nil {
			return errors.NewByError(err)
		}
		return nil
	}

	if callbackExists(ctx) {
		return errors.New(errors.DuplicateCallback)
	}
	s.ID = primitive.NewObjectID()

	if err := db.GetDB().DefaultMongoConnection().InsertOne(ctx, callbackSettingCollectionName, s); err != nil {
		return errors.NewByError(err)
	}
	return nil

}

// Load : load callback
// if not exist return nil error
func (s *Setting) Load(ctx context.Context) error {
	err := db.GetDB().DefaultMongoConnection().FindOne(ctx, bson.M{}, callbackSettingCollectionName, s)
	if err == mongo.ErrNilDocument {
		return nil
	}
	if err != nil {
		return errors.NewByError(err)

	}
	return nil
}

func callbackExists(ctx context.Context) bool {
	count, err := db.GetDB().DefaultMongoConnection().CountDocuments(ctx, callbackSettingCollectionName, bson.M{})
	if err != nil {
		return false
	}

	return count > 0
}

// Report : report batch call
func Report(ctx context.Context, queueID string, start, end time.Time, p *web.Pagination, fileName string) (any, *bytes.Buffer, string, error) {
	q := bson.M{}
	if queueID != "" {
		q["queue"] = queueID
	}

	if !start.IsZero() {
		q["startTime"] = bson.M{"$gte": start}
	}
	if !end.IsZero() {
		q["startTime"] = bson.M{"$lte": end}
	}

	if fileName != "" {
		p = nil
	}
	cs := new(CallBacks)

	err := db.GetDB().ReportMongoConnection().FindByLowMemory(ctx, q, callbackCollectionName, p, cs)
	if err != nil {
		return nil, nil, "", errors.NewByError(err)
	}

	uuids := []string{}

	if len(*cs) < 20 {
		for _, c := range *cs {
			if c.CCAgent == "" {
				continue
			}
			uuids = append(uuids, c.CCAgent)
		}
	}

	agents, _ := core.GetAllAgentByUUID(ctx, uuids, "call_center_agent_uuid,agent_name,agent_contact")

	if fileName != "" {
		buf, err := generateReport(ctx, cs, agents)
		if err != nil {
			return nil, nil, "", errors.NewByError(err)
		}
		return nil, buf, "csv", nil
	}

	p.TotalCount, err = db.GetDB().ReportMongoConnection().CountDocuments(ctx, callbackCollectionName, q)
	if err != nil {
		return nil, nil, "", errors.NewByError(err)
	}

	return cs.reportRest(ctx, agents), nil, "", nil
}

func generateReport(ctx context.Context, datas *CallBacks, agents []core.Agent) (*bytes.Buffer, error) {
	buffer := bytes.NewBuffer(nil)
	buffer.Write([]byte{0xEF, 0xBB, 0xBF}) //for unicode utf-8
	csvWriter := csv.NewWriter(buffer)

	if len(*datas) < 1 {
		return buffer, nil
	}

	Keys := []string{"phone", "status", "agentName", "agentExtension", "startTime", "endTime"}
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

		agent := findAgents(agents, p.CCAgent)

		row = append(row, p.Phone, translate.Translate(ctx, p.Status), agent.AgentName, fetchExtensionByContact(agent.AgentContact), startTime, endTime)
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

func (cs *CallBacks) reportRest(ctx context.Context, agents []core.Agent) []echo.Map {
	resp := make([]echo.Map, 0)

	for _, p := range *cs {
		agent := findAgents(agents, p.CCAgent)

		resp = append(resp, echo.Map{
			"phone":           p.Phone,
			"status":          translate.Translate(ctx, p.Status),
			"agent_name":      agent.AgentName,
			"agent_extension": fetchExtensionByContact(agent.AgentContact),
			"startTime":       p.StartTime,
			"endTime":         p.EndTime,
		})
	}

	return resp
}

func preparePhoneNumber(phone string) string {

	if strings.HasPrefix(phone, "0") {
		return phone
	}
	if strings.HasPrefix(phone, "98") {
		return phone
	}

	if strings.HasPrefix(phone, "+98") {
		return strings.ReplaceAll(phone, "+98", "98")
	}

	return "98" + phone

}
