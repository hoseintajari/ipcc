package extension

//toggle user from queue

import (
	"company/ipcc/aecbase/db"
	"company/ipcc/aecbase/errors"
	"company/ipcc/aecbase/jwt"
	"company/ipcc/aecbase/log"
	"company/ipcc/contactCenter/config"
	"company/ipcc/contactCenter/internal/domain/command"
	"company/ipcc/contactCenter/internal/domain/consts"
	"company/ipcc/contactCenter/internal/domain/longpolling"
	"company/ipcc/contactCenter/internal/domain/queue"
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type AgentLoginQueue struct {
	Queues map[string]string
}

type AgentState struct {
	LeaveDuration     float64
	OverLeaveDuration float64
	OverLeaveTime     int64
	LoginDuration     float64
}

func LogoutState(ctx context.Context, queueExtension, queueName string) error {
	queue := fmt.Sprintf("%s@%s", queueExtension, config.Get().CallCenter.Context)
	user, ok := ctx.Value("user-token").(*jwt.UserToken)

	ctx = log.SetRequestBodyToLoggerContext(ctx, user)
	if !ok {
		return errors.New(errors.UserNotLogin)
	}

	exten := user.Properties["extensionNumber"]
	ccAgent := user.Properties["cc_agent"]

	newState := consts.TierStandByState

	if err := updateTierState(ctx, queue, ccAgent, newState); err != nil {
		return errors.NewByError(err)
	}

	closeLastOpenState(ctx, queueExtension, exten, nil)

	return nil
}

func LoginState(ctx context.Context, queueExtension, queueName string, removeFromRedis bool) error {
	queue := fmt.Sprintf("%s@%s", queueExtension, config.Get().CallCenter.Context)
	user, ok := ctx.Value("user-token").(*jwt.UserToken)

	if !ok {
		return errors.New(errors.UserNotLogin)
	}
	exten := user.Properties["extensionNumber"]
	ccAgent := user.Properties["cc_agent"]

	newState := consts.TierReadyState
	if err := updateTierState(ctx, queue, ccAgent, newState); err != nil {
		return errors.NewByError(err)
	}

	closeLastOpenState(ctx, queueExtension, exten, nil)
	ah := new(UserStatusHistory)
	ah.AgentGroup = user.Properties["agentGroup"]
	ah.AgentGroupID = user.Properties["agentGroupId"]
	ah.Type = AgentInQueueType
	ah.FullName = user.Fullname
	ah.Queue = queueExtension
	ah.QueueName = queueName
	ah.UserID = user.ID
	ah.Extension = exten
	ah.Start = time.Now()
	ah.RequestTime = time.Now()
	ah.CCAgent = user.Properties["cc_agent"]
	ah.SupervisorFullName = user.Properties["supervisorFullname"]
	ah.SupervisorUserID = user.Properties["supervisorId"]
	if err := ah.InsertHistory(ctx); err != nil {
		return errors.NewByError(err)
	}

	return nil
}

// ToggleState toggle tier State in queue
func ToggleState(ctx context.Context, queueExtension, queueName string) error {
	queue := fmt.Sprintf("%s@%s", queueExtension, config.Get().CallCenter.Context)
	user, ok := ctx.Value("user-token").(*jwt.UserToken)

	if !ok {
		return errors.New(errors.UserNotLogin)
	}
	exten := user.Properties["extensionNumber"]

	ccAgent := user.Properties["cc_agent"]

	state, err := getTierState(ctx, queue, ccAgent)
	if err != nil {
		return errors.NewByError(err)
	}

	newState := toggleState(state)
	if err := updateTierState(ctx, queue, ccAgent, newState); err != nil {
		return errors.NewByError(err)
	}

	if newState == consts.TierStandByState {
		closeLastOpenState(ctx, queueExtension, exten, nil)
		return nil
	}

	//if exist old state =>first close it
	closeLastOpenState(ctx, queueExtension, exten, nil)

	ah := new(UserStatusHistory)
	ah.AgentGroup = user.Properties["agentGroup"]
	ah.AgentGroupID = user.Properties["agentGroupId"]
	ah.Type = AgentInQueueType
	ah.FullName = user.Fullname
	ah.Queue = queueExtension
	ah.QueueName = queueName
	ah.UserID = user.ID
	ah.Extension = exten
	ah.Start = time.Now()
	ah.RequestTime = time.Now()
	ah.CCAgent = user.Properties["cc_agent"]
	ah.SupervisorFullName = user.Properties["supervisorFullname"]
	ah.SupervisorUserID = user.Properties["supervisorId"]
	if err := ah.InsertHistory(ctx); err != nil {
		return errors.NewByError(err)
	}

	return nil

}

func toggleState(state string) string {
	switch state {
	case consts.TierReadyState:
		return consts.TierStandByState
	case consts.TierStandByState:
		return consts.TierReadyState
	}

	return consts.TierReadyState
}

func getTierState(ctx context.Context, queue, agent string) (string, error) {
	tierList, err := command.CMD2Dict(ctx, consts.TierListCMD, queue, "|", false)

	if err != nil {
		return "", errors.NewByError(err)
	}

	for _, t := range tierList {
		if t["agent"] == agent {
			return t["state"], nil
		}
	}

	return "", errors.New("tier not found")
}

func updateTierState(ctx context.Context, queue, agent, state string) error {
	cmd := fmt.Sprintf("%s %s %s %s", consts.UpdateTierStateCMD, queue, agent, state)
	_, err := command.CMD2Dict(ctx, cmd, "", "|", false)
	return err

}

// InsertHistory :
func (ah *UserStatusHistory) InsertHistory(ctx context.Context) error {
	ah.ID = primitive.NewObjectID()
	return db.GetDB().DefaultMongoConnection().InsertOne(ctx, userStatusCollection, ah)
}

func closeLastOpenState(ctx context.Context, queueExtension, extension string, admin *jwt.UserToken) {
	q := bson.M{"queue": queueExtension, "extension": extension, "end": time.Time{}, "type": AgentInQueueType}
	ctx = log.SetRequestBodyToLoggerContext(ctx, q)
	op := options.FindOne().SetSort(bson.M{"requestTime": -1})
	ah := new(UserStatusHistory)
	if err := db.GetDB().ReportMongoConnection().FindOne(ctx, q, userStatusCollection, ah, op); err != nil {
		if !errors.Is(err, mongo.ErrNoDocuments) {
			ctx = log.SetResponseBodyToLoggerContext(ctx, err.Error())
			log.Error(ctx, "error in get agent state in queue")
		}
		return
	}
	ctx = log.SetRequestBodyToLoggerContext(ctx, ah)
	ah.End = time.Now()
	ah.Duration = int(ah.End.Sub(ah.Start).Seconds())
	updateDoc := bson.M{"duration": ah.Duration, "end": ah.End}
	if admin != nil {
		updateDoc["isAdminDoIt"] = true
		updateDoc["adminFullName"] = admin.Fullname
		updateDoc["adminUserID"] = admin.ID
		updateDoc["adminExtension"] = admin.Properties["extensionNumber"]
		updateDoc["adminCCAgent"] = admin.Properties["cc_agent"]
	}
	if err := db.GetDB().DefaultMongoConnection().UpdateOne(ctx, userStatusCollection, bson.M{"_id": ah.ID}, bson.M{"$set": updateDoc}); err != nil {
		ctx = log.SetResponseBodyToLoggerContext(ctx, err.Error())
		log.Error(ctx, "error in update agent state in queue")
	}

}

// UnmarshalBinary implements the encoding.BinaryUnmarshaler interface
func (u *AgentLoginQueue) UnmarshalBinary(data []byte) error {
	return json.Unmarshal(data, u)
}

// MarshalBinary implements the encoding.MarshalBinary interface
func (u *AgentLoginQueue) MarshalBinary() ([]byte, error) {
	return json.Marshal(u)
}

func LogoutFromAllQueueIfExist(ctx context.Context, extension string) error {
	rdb, err := db.GETRedisDB("user-extension")
	if err != nil {
		return err
	}
	user := new(jwt.UserToken)
	if err := rdb.Client.Get(ctx, extension).Scan(user); err != nil {
		return err
	}

	ctx = context.WithValue(ctx, "user-token", user)

	if err := logoutFromAllQueueIfExist(ctx, user); err != nil {
		return err
	}

	return nil

}

func logoutFromAllQueueIfExist(ctx context.Context, user *jwt.UserToken) error {

	qs := new(queue.Queues)

	if err := qs.MyQueue(ctx, true); err != nil {
		ctx = log.SetResponseBodyToLoggerContext(ctx, err.Error())
		log.Error(ctx, "error in get user login queue")
		return errors.NewByError(err)
	}
	if len(*qs) == 0 {
		return nil
	}

	for i := 0; i < len(*qs); i++ {
		if (*qs)[i].State == consts.TierStandByState {
			continue
		}
		if err := LogoutState(ctx, (*qs)[i].QueueExtension, (*qs)[i].QueueName); err != nil {
			ctx = log.SetRequestBodyToLoggerContext(ctx, (*qs)[i])
			ctx = log.SetResponseBodyToLoggerContext(ctx, err.Error())
			log.Error(ctx, "error in logout user in queue")
		}
	}

	return nil
}

func UserRemainingLeavingTime(ctx context.Context) (*AgentState, error) {
	user, ok := ctx.Value("user-token").(*jwt.UserToken)
	year, month, day := time.Now().Date()
	start := time.Date(year, month, day, 0, 0, 0, 0, time.Local)
	if !ok {
		return nil, errors.New(errors.UserNotLogin)
	}
	queries := []bson.M{}
	queries = append(queries, bson.M{"userId": user.ID})
	//start of the day
	queries = append(queries, bson.M{"start": bson.M{"$gte": start}})
	//end of the day
	queries = append(queries, bson.M{"start": bson.M{"$lte": start.AddDate(0, 0, 1)}})
	queries = append(queries, bson.M{"type": bson.M{"$in": []string{LeaveType, StaffType}}})

	//return sum duration of all leave in today (may be  start is not empty and duration is 0 => time.Now()-start)
	pipeLine := []bson.M{}
	pipeLine = append(pipeLine, bson.M{"$match": bson.M{"$and": queries}})
	pipeLine = append(pipeLine, bson.M{"$sort": bson.M{"requestTime": 1}})
	pipeLine = append(pipeLine, bson.M{"$group": bson.M{"_id": bson.M{"type": "$type"},
		"duration": bson.M{"$push": bson.M{
			"duration": bson.M{"$cond": []interface{}{
				bson.M{"$eq": []interface{}{"$end", time.Time{}}},
				bson.M{"$divide": []interface{}{bson.M{"$subtract": []interface{}{time.Now(), "$start"}}, 1000}},
				"$duration",
			},
			},
			"end": "$end"}},
	}})

	pipeLine = append(pipeLine, bson.M{"$project": bson.M{"durations": "$duration.duration", "type": "$_id.type", "_id": 0}})

	type Duration struct {
		Duration []float64 `bson:"durations"`
		Type     string    `bson:"type"`
	}

	ahs := []Duration{}
	if err := db.GetDB().DefaultMongoConnection().Aggregate(ctx, userStatusCollection, pipeLine, &ahs); err != nil {
		return nil, errors.NewByError(err)
	}

	resp := new(AgentState)
	overDuration := time.Duration(config.Get().LeavingDuration * int(time.Second))
	for i := 0; i < len(ahs); i++ {
		for j := 0; j < len(ahs[i].Duration); j++ {

			if ahs[i].Type == StaffType {
				resp.LoginDuration += ahs[i].Duration[j]
			}
			if ahs[i].Type == LeaveType {
				resp.LeaveDuration += ahs[i].Duration[j]
				if ahs[i].Duration[j] > float64(overDuration.Seconds()) || resp.LeaveDuration > float64(overDuration.Seconds()) {
					// resp.OverLeaveDuration += ahs[i].Duration[j] - float64(overDuration.Seconds())
					resp.OverLeaveTime += 1
				}
			}
		}
	}

	if resp.LeaveDuration > float64(overDuration.Seconds()) {
		resp.OverLeaveDuration = resp.LeaveDuration - float64(overDuration.Seconds())

	}

	return resp, nil
}

// LogoutFromQueue logout tier from queue
func LogoutFromQueue(ctx context.Context, userExtension, queueExtension, queueName string) error {
	queue := fmt.Sprintf("%s@%s", queueExtension, config.Get().CallCenter.Context)
	admin, ok := ctx.Value("user-token").(*jwt.UserToken)
	if !ok {
		return errors.New(errors.UserNotLogin)
	}
	userExtensionConn, err := db.GETRedisDB("user-extension")
	if err != nil {
		return errors.NewByError(err)
	}

	user := new(jwt.UserToken)
	if err := userExtensionConn.Client.Get(ctx, userExtension).Scan(user); err != nil {
		return errors.NewByError(err)
	}
	exten := user.Properties["extensionNumber"]

	ccAgent := user.Properties["cc_agent"]

	state, err := getTierState(ctx, queue, ccAgent)
	if err != nil {
		return errors.NewByError(err)
	}

	if state == consts.TierStandByState {
		return nil
	}

	newState := toggleState(state)
	if err := updateTierState(ctx, queue, ccAgent, newState); err != nil {
		return errors.NewByError(err)
	}

	closeLastOpenState(ctx, queueExtension, exten, admin)

	newCtx := log.CopyContextVal(context.Background(), ctx)

	go writeDataIntoLongPolling(newCtx, queueName, admin, user)
	return nil

}

func writeDataIntoLongPolling(ctx context.Context, queue string, admin, user *jwt.UserToken) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	tmp := map[string]string{"queue": queue, "agent": admin.Fullname}

	body := map[string]interface{}{"logoutFromQueue": tmp}
	b, _ := json.Marshal(body)

	if err := longpolling.SetData(ctx, user.Properties["extensionNumber"], b); err != nil {
		ctx = log.SetRequestBodyToLoggerContext(ctx, body)
		ctx = log.SetResponseBodyToLoggerContext(ctx, err.Error())
		log.Error(ctx, "error in write agent logout from queue in redis  pub sub")
	}
}

func UserWorkingDuration(ctx context.Context) (int64, bool, error) {
	user, ok := ctx.Value("user-token").(*jwt.UserToken)
	if !ok {
		return 0, false, errors.New(errors.UserNotLogin)
	}
	year, month, day := time.Now().Date()
	start := time.Date(year, month, day, 0, 0, 0, 0, time.Local)
	queries := []bson.M{}
	queries = append(queries, bson.M{"userId": user.ID})
	//start of the day
	queries = append(queries, bson.M{"start": bson.M{"$gte": start}})
	//end of the day
	queries = append(queries, bson.M{"start": bson.M{"$lte": start.AddDate(0, 0, 1)}})
	queries = append(queries, bson.M{"type": AgentInQueueType})

	us := []UserStatusHistory{}

	if err := db.GetDB().DefaultMongoConnection().Find(ctx, bson.M{"$and": queries}, userStatusCollection, nil, &us); err != nil {
		return 0, false, errors.NewByError(err)
	}

	if len(us) == 0 {
		return 0, false, nil
	}

	// Sort intervals by start time
	sort.Slice(us, func(i, j int) bool {
		return (us)[i].Start.Before((us)[j].Start)
	})

	mergedIntervals := []UserStatusHistory{}
	currentInterval := (us)[0]
	isLogin := false
	now := time.Now()
	for i := 1; i < len(us); i++ {

		if (us)[i].End.IsZero() {
			(us)[i].End = now
			isLogin = true
		}

		if (us)[i].Start.Before(currentInterval.End) || (us)[i].Start.Equal(currentInterval.End) {
			// Overlapping intervals, merge them
			if (us)[i].End.After(currentInterval.End) {
				currentInterval.End = (us)[i].End
			}
		} else {
			// Non-overlapping interval, add the current interval to the list
			mergedIntervals = append(mergedIntervals, currentInterval)
			currentInterval = (us)[i]
		}
	}
	mergedIntervals = append(mergedIntervals, currentInterval)
	duration := 0
	for i := 0; i < len(mergedIntervals); i++ {
		duration += int(mergedIntervals[i].End.Sub(mergedIntervals[i].Start).Seconds())
	}

	return int64(duration), isLogin, nil

}
