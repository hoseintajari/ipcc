package callback

import (
	"company/ipcc/aecbase/db"
	"company/ipcc/aecbase/errors"
	"company/ipcc/aecbase/freeswitch"
	"company/ipcc/aecbase/log"
	"company/ipcc/contactCenter/config"
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/percipia/eslgo/command"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// StartJob :
func StartJob() {
	for range time.Tick(1 * time.Minute) {
		initJob()
	}
}

func initJob() {
	setting := new(Setting)
	ctx := log.NewContextWithValue(context.Background(), "callback.Job", "", "", 200, "", "", log.CronjobLayerType, "", "", "", "", time.Time{})

	if err := setting.findCallbackSetting(ctx); err != nil && err != mongo.ErrNoDocuments {
		log.Error(ctx, "find callback setting : "+err.Error())
		return
	} else if err != nil { //no setting config
		return
	}

	if !setting.Enable {
		return
	}
	//reach the time to run
	if !(setting.nextRun().Before(time.Now()) && setting.finishTime().After(time.Now())) {
		return
	}

	setting.startJob()

}

func (b *Setting) startJob() {
	ctx := log.NewContextWithValue(context.Background(), "callback.Job", "", "", 200, "", "", log.CronjobLayerType, "", "", "", "", time.Now())
	q := bson.M{"status": bson.M{"$nin": []string{callbackStatusAnswered, callbackStatusFinished}}}
	op := options.Find().SetSort(bson.M{"_id": 1})
	callbacks := new(CallBacks)
	if err := callbacks.findCallBacks(ctx, q, op); err != nil {
		ctx = log.SetRequestBodyToLoggerContext(ctx, q)
		log.Error(ctx, "find callbacks : "+err.Error())
		return
	}

	models := []mongo.WriteModel{}
	for _, c := range *callbacks {
		ctx = log.SetRequestBodyToLoggerContext(ctx, c)
		if !(b.nextRun().Before(time.Now()) && b.finishTime().After(time.Now())) {
			break
		}

		if !isInSettingQueue(b.QueueIDs, c.Queue) {
			continue
		}
		set := bson.M{"status": callbackStatusMade, "startTime": time.Now()}
		tmp := []mongo.WriteModel{
			mongo.NewUpdateOneModel().SetFilter(bson.M{"_id": c.ID}).SetUpdate(bson.M{"$set": set}),
		}

		err := c.call(ctx)
		if err != nil {
			ctx = log.SetRequestBodyToLoggerContext(ctx, c)
			log.Error(ctx, "error in call : "+err.Error())
			set["status"] = callbackStatusFailed
		}

		models = append(models, tmp...)
		if err != nil {
			ctx = log.SetResponseBodyToLoggerContext(ctx, "error in callback")
			log.Error(ctx, err.Error())
			continue
		}
		time.Sleep(1 * time.Second)

	}

	if len(models) > 0 {
		_, err := db.GetDB().DefaultMongoConnection().BulkWrite(ctx, callbackCollectionName, models)
		if err != nil {
			ctx = log.SetResponseBodyToLoggerContext(ctx, "error in batch update batch callback status")
			log.Error(ctx, err.Error())
		}
	}
}

func (b *Setting) finishTime() time.Time {
	t, _ := time.Parse("15:04", b.EndWorkTime)
	now := time.Date(time.Now().Year(), time.Now().Month(), time.Now().Day(), 0, 0, 0, 0, time.Local)
	hours, minutes := t.Hour(), t.Minute()
	endTime := now.Add((time.Hour * time.Duration(hours)) + (time.Minute * time.Duration(minutes)))
	endTime = endTime.Add(5 * time.Minute) //threshold

	return endTime
}

func (b *Setting) nextRun() time.Time {
	t, _ := time.Parse("15:04", b.StartWorkTime)
	now := time.Date(time.Now().Year(), time.Now().Month(), time.Now().Day(), 0, 0, 0, 0, time.Local)
	hours, minutes := t.Hour(), t.Minute()

	startTime := now.Add((time.Hour * time.Duration(hours)) + (time.Minute * time.Duration(minutes)))
	startTime = startTime.Add(5 * time.Second) //threshold

	return startTime
}

func isInSettingQueue(queues []string, queue string) bool {
	//all queue
	if len(queues) == 0 {
		return true
	}
	for _, q := range queues {
		if q == queue {
			return true
		}
	}
	return false
}

func (c *CallBack) call(ctx context.Context) error {
	conf := config.Get().CallCenter
	fullCallNumber := fmt.Sprintf("sofia/internal/%s%%%s", c.Phone, conf.Context)
	if conf.Gateway != "" {
		fullCallNumber = fmt.Sprintf("sofia/gateway/%s/%s", conf.Gateway, c.Phone)
	}
	newctx, cancel := context.WithDeadline(context.Background(), time.Now().Add(60*time.Second))
	defer cancel()
	variablesString := fmt.Sprintf("{%s=%s,origination_caller_id_number=%s,caller_id_name=%s,caller_id_number=%s}", "callBackId", c.ID.Hex(), conf.OutboundCallerNumber, c.Phone, c.Phone)

	fullCallNumber = variablesString + fullCallNumber
	args := []string{fullCallNumber, fmt.Sprintf("&callcenter(%s)", c.Queue)}
	cmd := command.API{Command: "originate", Arguments: strings.Join(args, " "), Background: true}
	result, err := freeswitch.GetConnection().SendCommand(newctx, cmd)
	if err != nil {
		return err
	}
	if !strings.Contains(string(result.String()), "+OK Job-UUID:") {
		return errors.NewErrorf("error in callback call : %s", string(result.String()))
	}
	return err
}
