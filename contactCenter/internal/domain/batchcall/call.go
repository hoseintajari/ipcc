package batchcall

import (
	"company/ipcc/aecbase/db"
	"company/ipcc/aecbase/errors"
	"company/ipcc/aecbase/freeswitch"
	"company/ipcc/aecbase/log"
	"company/ipcc/contactCenter/config"
	myCommand "company/ipcc/contactCenter/internal/domain/command"
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/percipia/eslgo"
	"github.com/percipia/eslgo/command"
	"github.com/robfig/cron/v3"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// StartJob init job
func StartJob() {
	c := cron.New(cron.WithLocation(time.UTC))
	c.AddFunc("* * * * * ", initJobs)

	c.Start()

	return
}

func initJobs() {

	bs := new(BatchCalls)
	ctx := log.NewContextWithValue(context.Background(), "batchcall.Job", "", "", 200, "", "", log.CronjobLayerType, "", "", "", "", time.Time{})
	if err := bs.findActiveBatchCall(ctx); err != nil {
		log.Error(ctx, "findActiveBatchCall : "+err.Error())
		return
	}

	for _, b := range *bs {
		go func(batch BatchCall) {
			if err := batch.initJob(ctx); err != nil {
				ctx = log.SetRequestBodyToLoggerContext(ctx, batch)
				log.Error(ctx, "initJob : "+err.Error())
			}
		}(b)

	}

}

func (b *BatchCall) initJob(ctx context.Context) error {
	if b.isDone(ctx) {
		return nil
	}
	if !b.Enable {
		return nil
	}

	if b.isRunning(ctx) {
		return nil
	}
	//reach the time to run
	if !(b.nextRun().Before(time.Now()) && b.finishTime().After(time.Now())) {
		return nil
	}
	if !b.hasPendingCalls() {
		return nil
	}
	if err := b.setIsRunning(ctx); err != nil {
		return err
	}
	if err := b.startJob(); err != nil {
		return err
	}

	return nil
}

//real running time

func (b *BatchCall) isRunning(ctx context.Context) bool {
	dbConn, _ := db.GETRedisDB("scheduler")

	result := dbConn.Client.Get(ctx, b.ID.Hex()).Val()

	return result != ""
}

func (b *BatchCall) hasPendingCalls() bool {
	q := bson.M{"batchCallId": b.ID, "$or": []bson.M{
		{"retry": bson.M{"$lt": b.Retry}},
		{"retry": bson.M{"$exists": false}},
	}, "status": bson.M{"$nin": []string{batchCallAnswerStatus, batchCallFinishStatus}}}

	count, err := db.GetDB().DefaultMongoConnection().CountDocuments(context.Background(), phoneCollectionName, q)
	if err != nil {
		return false
	}

	return count > 0
}

func (b *BatchCall) setIsRunning(ctx context.Context) error {
	dbConn, _ := db.GETRedisDB("scheduler")
	endTime := b.finishTime()
	_, err := dbConn.Client.Set(ctx, b.ID.Hex(), "running", time.Until(endTime)).Result()
	return err
}

func (b *BatchCall) unsetIsRunning(ctx context.Context) error {
	dbConn, _ := db.GETRedisDB("scheduler")
	return dbConn.Client.Del(ctx, b.ID.Hex()).Err()

}

func (b *BatchCall) finishTime() time.Time {
	t, _ := time.Parse("15:04", b.EndWorkTime)
	now := time.Date(time.Now().Year(), time.Now().Month(), time.Now().Day(), 0, 0, 0, 0, time.Local)
	hours, minutes := t.Hour(), t.Minute()
	endTime := now.Add((time.Hour * time.Duration(hours)) + (time.Minute * time.Duration(minutes)))
	endTime = endTime.Add(5 * time.Minute) //threshold

	return endTime
}

func (b *BatchCall) nextRun() time.Time {
	t, _ := time.Parse("15:04", b.StartWorkTime)
	now := time.Date(time.Now().Year(), time.Now().Month(), time.Now().Day(), 0, 0, 0, 0, time.Local)
	hours, minutes := t.Hour(), t.Minute()

	startTime := now.Add((time.Hour * time.Duration(hours)) + (time.Minute * time.Duration(minutes)))
	startTime = startTime.Add(5 * time.Second) //threshold

	return startTime
}

func (b *BatchCall) startJob() error {
	ctx := log.NewContextWithValue(context.Background(), "batchcall.Job", "", "", 200, "", "", log.CronjobLayerType, "", "", "", "", time.Now())
	qs := []bson.M{
		{"batchCallId": b.ID},
		{"$or": []bson.M{
			{"retry": bson.M{"$lt": b.Retry}},
			{"retry": bson.M{"$exists": false}}}},
		{"status": bson.M{"$nin": []string{batchCallAnswerStatus, batchCallFinishStatus}}},
		{"$or": []bson.M{
			{"lastTry": bson.M{"$exists": false}},
			{"lastTry": bson.M{"$lte": time.Now().Add(-30 * time.Minute)}}},
		},
	}

	q := bson.M{"$and": qs}
	phones := new(Phones)
	op := options.Find().SetSort(bson.M{"retry": 1}) //first call by low retry
	if err := db.GetDB().DefaultMongoConnection().Find(ctx, q, phoneCollectionName, nil, phones, op); err != nil {
		return err
	}
	models := []mongo.WriteModel{}
	for _, p := range *phones {
		ctx = log.SetRequestBodyToLoggerContext(ctx, p)
		if p.Retry >= b.Retry {
			continue
		}

		if !(b.nextRun().Before(time.Now()) && b.finishTime().After(time.Now())) {
			break
		}
		set := bson.M{"lastTry": time.Now(), "retry": p.Retry + 1, "status": batchCallMadeStatus}

		tmp := []mongo.WriteModel{
			mongo.NewUpdateOneModel().SetFilter(bson.M{"_id": p.ID}).SetUpdate(bson.M{"$set": set}),
		}

		err := p.call(ctx, b.QueueID, b.IsCustomerWait, b)
		if err != nil {
			set["status"] = batchCallFailedStatus
		} else {
			set["startTime"] = time.Now()
		}
		models = append(models, tmp...)

		if err != nil {
			ctx = log.SetResponseBodyToLoggerContext(ctx, "error in call")
			log.Error(ctx, err.Error())
			continue
		}
		time.Sleep(1 * time.Second)

	}

	if len(models) > 0 {
		_, err := db.GetDB().DefaultMongoConnection().BulkWrite(ctx, phoneCollectionName, models)
		if err != nil {
			ctx = log.SetResponseBodyToLoggerContext(ctx, "error in batch update batch call phones")
			log.Error(ctx, err.Error())
		}
	}

	if !b.hasPendingCalls() {
		if err := db.GetDB().DefaultMongoConnection().UpdateOne(ctx, batchCallCollectionName, bson.M{"_id": b.ID}, bson.M{"$set": bson.M{"done": true}}); err != nil {
			ctx = log.SetRequestBodyToLoggerContext(ctx, b)
			ctx = log.SetResponseBodyToLoggerContext(ctx, "error in update batch call done status")
			log.Error(ctx, err.Error())
		}
	}

	b.unsetIsRunning(ctx)

	return nil
}

func (p *Phone) call(ctx context.Context, queueID string, isCustomerWait bool, b *BatchCall) error {
	if isCustomerWait {
		return outboundCall(ctx, p.Phone, p.ID.Hex(), queueID)
	}
	agentUUID := ""
	extensionID := ""
	for {
		if !(b.nextRun().Before(time.Now()) && b.finishTime().After(time.Now())) {
			break
		}
		var err error
		agentUUID, extensionID, err = findAvailableAgent(ctx, queueID)
		if err != nil {
			return err
		}
		if agentUUID != "" && extensionID != "" {
			break
		}
		time.Sleep(1 * time.Second)
	}

	// if err := updateAgentState(ctx, agentUUID, "Receiving"); err != nil {
	// 	return err
	// }
	return outboundCall(ctx, p.Phone, p.ID.Hex(), queueID)

	// err := outboundBridgeCall(ctx, p.Phone, p.ID.Hex(), extensionID)
	// if err != nil {
	// 	if err := updateAgentState(context.Background(), agentUUID, "Waiting"); err != nil {
	// 		ctx := log.NewContextWithValue(context.Background(), "batchcall.HandleFS", "", "", 200, "", "", log.CronjobLayerType, "", "", "", "", time.Now())
	// 		ctx = log.SetRequestBodyToLoggerContext(ctx, agentUUID)
	// 		log.Error(context.Background(), "updateAgentState : "+err.Error())
	// 	}
	// }

	// return err

}

func outboundBridgeCall(ctx context.Context, callerNumber, uniqueID, agentUUID string) error {
	conf := config.Get().CallCenter
	fullCallNumber := fmt.Sprintf("sofia/internal/%s%%%s", callerNumber, conf.Context)
	if conf.Gateway != "" {
		fullCallNumber = fmt.Sprintf("sofia/gateway/%s/%s", conf.Gateway, callerNumber)
	}

	variablesString := fmt.Sprintf("{%s=%s,%s=%s,origination_caller_id_number=%s,caller_id_name=%s,caller_id_number=%s}", "callId", uniqueID, "shouldAgentStateChange", "true", conf.OutboundCallerNumber, callerNumber, callerNumber)

	agentFullNumber := fmt.Sprintf("sofia/internal/%s%%%s", agentUUID, conf.Context)

	fullCallNumber = variablesString + fullCallNumber
	args := []string{fullCallNumber, fmt.Sprintf("&bridge(%s)", agentFullNumber)}
	c := command.API{Command: "originate", Arguments: strings.Join(args, " "), Background: false}
	newctx, cancel := context.WithDeadline(context.Background(), time.Now().Add(60*time.Second))
	defer cancel()
	result, err := freeswitch.GetConnection().SendCommand(newctx, c)
	if err != nil {
		return err
	}

	if !strings.Contains(string(result.String()), "+OK") {
		return errors.NewErrorf("error in callcenter : %s", string(result.String()))
	}
	return err
}

// outboundCall : make outbound call
func outboundCall(ctx context.Context, callNumber, uniqueID, queueID string) error {
	conf := config.Get().CallCenter
	fullCallNumber := fmt.Sprintf("sofia/internal/%s%%%s", callNumber, conf.Context)
	if conf.Gateway != "" {
		fullCallNumber = fmt.Sprintf("sofia/gateway/%s/%s", conf.Gateway, callNumber)

	}

	variablesString := fmt.Sprintf("{%s=%s,origination_caller_id_number=%s,caller_id_name=%s,caller_id_number=%s}", "callId", uniqueID, conf.OutboundCallerNumber, callNumber, callNumber)
	fullCallNumber = variablesString + fullCallNumber
	args := []string{fullCallNumber, fmt.Sprintf("&callcenter(%s)", queueID)}
	c := command.API{Command: "originate", Arguments: strings.Join(args, " "), Background: true}
	newctx, cancel := context.WithDeadline(context.Background(), time.Now().Add(60*time.Second))
	defer cancel()

	result, err := freeswitch.GetConnection().SendCommand(newctx, c)
	if err != nil {
		return err
	}
	if !strings.Contains(string(result.String()), "+OK Job-UUID:") {
		return errors.NewErrorf("error in callcenter : %s", string(result.String()))
	}
	return err
}

func updateAgentState(ctx context.Context, agentUUID, state string) error {
	args := []string{agentUUID, state}
	c := command.API{Command: "callcenter_config agent set state ", Arguments: strings.Join(args, " ")}
	newctx, cancel := context.WithDeadline(context.Background(), time.Now().Add(60*time.Second))
	defer cancel()
	result, err := freeswitch.GetConnection().SendCommand(newctx, c)
	if err != nil {
		return err
	}
	if !strings.Contains(string(result.String()), "+OK") {
		return errors.NewErrorf("error in callcenter update agent state : %s", string(result.String()))
	}
	return err
}

func findAvailableAgent(ctx context.Context, queueID string) (string, string, error) {
	cmd := fmt.Sprintf("callcenter_config queue list agents %s", queueID)
	args := []string{"Available", "Waiting"}

	resp, err := myCommand.CMD2Dict(ctx, cmd, strings.Join(args, " "), "|", false)
	if err != nil {
		return "", "", err
	}

	if len(resp) == 0 {
		return "", "", nil
	}

	uuid := resp[0]["name"]
	contact := resp[0]["contact"]
	extention := ""
	contacts := strings.Split(contact, "/")
	if len(contacts) > 1 {
		extention = strings.Split(contacts[len(contacts)-1], "@")[0]
	}
	return uuid, extention, nil
}

// HandleFS handle freeswitch event
func HandleFS(event *eslgo.Event) {
	switch event.GetName() {
	case "CHANNEL_HANGUP_COMPLETE", "CHANNEL_ANSWER":
		callID := event.GetHeader("Variable_callId")
		hanguCause := event.GetHeader("Variable_hangup_cause")
		flowBillsec := event.GetHeader("Variable_flow_billsec")
		isOutbound := event.GetHeader("Variable_is_outbound")
		eventTime := event.GetHeader("Event-Date-Timestamp")
		eventTimeUnix, _ := strconv.Atoi(eventTime)
		ccAgent := event.GetHeader("Variable_cc_agent")

		if callID != "" {
			updateCallStatus(event.GetName(), callID, hanguCause, flowBillsec, isOutbound == "true", eventTimeUnix, ccAgent)
		}
		// if event.GetName() == "CHANNEL_HANGUP_COMPLETE" && event.GetHeader("Variable_shouldAgentStateChange") == "true" {
		// 	if err := updateAgentState(context.Background(), ccAgent, "Waiting"); err != nil {
		// 		ctx := log.NewContextWithValue(context.Background(), "batchcall.HandleFS", "", "", 200, "", "", log.CronjobLayerType, "", "", "", "", time.Now())
		// 		ctx = log.SetRequestBodyToLoggerContext(ctx, ccAgent)
		// 		log.Error(ctx, "updateAgentState : "+err.Error())
		// 	}
		// }

	}
}

// تایم کال های باقی مانده کمتر از تایمی که قرار هست مشتری اضافه کنیم بود تعداد کارشناس خالی بدست میاد
// + تعداد کارشناسی که الان خالی هستند
// - تعداد تماس هایی که برقرار نشده ولی در صف هستند

func calculateFreeAgents(ctx context.Context, queueExtension string) int {
	return 0
}
