package extension

//break (leave or busy)
import (
	"company/ipcc/aecbase/db"
	"company/ipcc/aecbase/errors"
	"company/ipcc/aecbase/jwt"
	"company/ipcc/aecbase/log"
	"company/ipcc/aecbase/rest"
	"company/ipcc/contactCenter/config"
	"company/ipcc/contactCenter/internal/domain/agent"
	"company/ipcc/contactCenter/internal/domain/command"
	"company/ipcc/contactCenter/internal/domain/longpolling"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"

	"github.com/redis/go-redis/v9"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var (
	userStatusCollection = "user_status_history"
)

const (
	BusyType          = "busy"
	LeaveType         = "leave"
	StaffType         = "staff"          //staff duration
	AgentInQueueType  = "agent_in_queue" //agent state in queue
	UserOnlineStatus  = "online"
	UserOfflineStatus = "offline"
	UserBusyStatus    = BusyType
	UserLeaveStatus   = LeaveType
)

// UserStatusHistory user status history
type UserStatusHistory struct {
	ID                 primitive.ObjectID `bson:"_id"`
	UserID             string             `bson:"userId"`
	Extension          string             `bson:"extension"`
	Queue              string             `bson:"queue"`
	QueueName          string             `bson:"queueName"`
	FullName           string             `bson:"fullName"`
	Reason             string             `bson:"reason"`
	ReasonID           string             `bson:"reasonId"`
	Type               string             `bson:"type"`
	RequestTime        time.Time          `bson:"requestTime"`
	Start              time.Time          `bson:"start"`
	End                time.Time          `bson:"end"`
	Duration           int                `bson:"duration"` //second
	CCAgent            string             `bson:"ccAgent"`
	SupervisorFullName string             `bson:"supervisorFullname"`
	SupervisorUserID   string             `bson:"supervisorUserId"`
	AgentGroup         string             `bson:"agentGroup"`
	AgentGroupID       string             `bson:"agentGroupId"`
	IsAdminDoIt        bool               `bson:"isAdminDoIt"`
	AdminUserID        string             `bson:"adminUserId"`
	AdminExtension     string             `bson:"adminExtension"`
	AdminFullName      string             `bson:"adminFullName"`
	AdminCCAgent       string             `bson:"adminCCAgent"`
}

// UserStatusHistories : list of user status
type UserStatusHistories []UserStatusHistory

// CreateHistoryIndex :
func CreateHistoryIndex(ctx context.Context) {
	t := time.Now()
	indexes := []mongo.IndexModel{
		{
			Keys: bson.M{"start": -1},
		},
		{
			Keys: bson.M{"end": -1},
		},
		{
			Keys: bson.M{"userId": 1},
		},
		{
			Keys: bson.M{"type": 1},
		},
		{
			Keys: bson.M{"reason": 1},
		},
		{
			Keys: bson.M{"reasonId": 1},
		},
		{
			Keys: bson.M{"queue": 1},
		},
	}
	if err := db.GetDB().DefaultMongoConnection().CreateIndex(context.Background(), userStatusCollection, indexes); err != nil {
		ctx := log.NewContextWithValue(context.Background(), indexes, "error create index for user status history ", "", 500, "", "", log.GetTypeValueDomain(), "", "backend", "", "", t)
		log.Error(ctx, err.Error())
	}
}

// Insert insert history
func (us *UserStatusHistory) InsertLeaveOrBusy(ctx context.Context) error {

	user, ok := ctx.Value("user-token").(*jwt.UserToken)

	if !ok {
		return errors.New(errors.UserNotLogin)
	}
	us.CCAgent = user.Properties["cc_agent"]
	us.SupervisorFullName = user.Properties["supervisorFullname"]
	us.SupervisorUserID = user.Properties["supervisorId"]
	us.AgentGroup = user.Properties["agentGroup"]
	us.AgentGroupID = user.Properties["agentGroupId"]
	exten := user.Properties["extensionNumber"]
	us.Extension = exten
	us.UserID = user.ID
	us.FullName = user.Fullname
	if us.hasPendHistory(ctx, []string{BusyType, LeaveType}) {
		return errors.New(errors.UserHasOpenHistory)
	}

	isInCall, err := updateUserStatusInFreeswitch(ctx, user, false)
	if err != nil {
		return errors.NewByError(err)
	}

	us.ID = primitive.NewObjectID()
	us.RequestTime = time.Now()
	if !isInCall {
		us.Start = us.RequestTime
	}

	err = db.GetDB().DefaultMongoConnection().InsertOne(ctx, userStatusCollection, us)
	if err != nil {
		return errors.NewByError(err)
	}
	updateUserCurrentStatus(ctx, user, false, us.Type)

	if isInCall {
		us.saveBusyOrLeaveIntoRedis(ctx)
	}
	return nil
}

func (us *UserStatusHistory) hasPendHistory(ctx context.Context, types []string) bool {
	q := bson.M{
		"userId": us.UserID,
		"end":    time.Time{},
	}
	if len(types) > 0 {
		q["type"] = bson.M{"$in": []string{BusyType, LeaveType}}
	}

	count, err := db.GetDB().ReportMongoConnection().CountDocuments(ctx, userStatusCollection, q)
	if err != nil {
		return false
	}

	return count > 0
}

// EndBusyStatus :
func EndBusyStatus(ctx context.Context) error {
	user, ok := ctx.Value("user-token").(*jwt.UserToken)

	if !ok {
		return errors.New(errors.UserNotLogin)
	}

	_, err := updateUserStatusInFreeswitch(ctx, user, true)
	if err != nil {
		return errors.NewByError(err)
	}
	us := new(UserStatusHistory)
	if err := us.LastHistory(ctx, user.ID, []string{BusyType, LeaveType}); err != nil {
		return errors.NewByError(err)
	}

	if !us.End.IsZero() {
		return errors.New("agent has no busy state")
	}

	duration := 0
	if !us.Start.IsZero() {
		duration = int(time.Since(us.Start).Seconds())
	}

	update := bson.M{"$set": bson.M{"end": time.Now(), "duration": duration}}
	q := bson.M{"_id": us.ID}

	if err := db.GetDB().DefaultMongoConnection().UpdateOne(ctx, userStatusCollection, q, update); err != nil {
		return errors.NewByError(err)
	}

	updateUserCurrentStatus(ctx, user, true, "")

	return nil
}

// LastHistory load last history status of user
func (us *UserStatusHistory) LastHistory(ctx context.Context, userID string, types []string) error {

	q := bson.M{"userId": userID}
	if len(types) > 0 {
		q["type"] = bson.M{"$in": types}
	}
	op := options.FindOne().SetSort(bson.M{"requestTime": -1})
	if err := db.GetDB().DefaultMongoConnection().FindOne(ctx, q, userStatusCollection, us, op); err != nil {
		return errors.NewByError(err)
	}
	return nil
}

// UserOpenHistory :
func (us *UserStatusHistory) UserOpenBusyOrLeaveHistory(ctx context.Context) (bool, error) {
	user, ok := ctx.Value("user-token").(*jwt.UserToken)

	if !ok {
		return false, errors.New(errors.UserNotLogin)
	}
	err := us.LastHistory(ctx, user.ID, []string{BusyType, LeaveType})
	if err != nil && !errors.Is(err, mongo.ErrNoDocuments) {
		return false, errors.NewByError(err)
	}
	if err != nil && errors.Is(err, mongo.ErrNoDocuments) {
		return false, nil

	}

	if !us.End.IsZero() {

		return false, nil
	}

	return true, nil
}

// toggle user status in freeswitch
func updateUserStatusInFreeswitch(ctx context.Context, user *jwt.UserToken, status bool) (bool, error) {
	exten := user.Properties["extensionNumber"]
	// dbConn := db.GetSQLDB(ctx, config.Get().FusionDB.DBName).Table(consts.ExtensionTable)
	// if err := dbConn.Where("extension =  ?", exten).Update("enabled", strconv.FormatBool(status)).Error; err != nil {
	// 	return err
	// }

	// removeCacheFile(ctx, exten)

	agentID, err := getAgentID(ctx, exten)
	if err != nil {
		return userHasCall(ctx, exten), nil
	}

	agentStatus := `'Available'`
	if !status {
		agentStatus = `'On Break'`
	}

	if err := updateAgentStatusInFreeswitch(ctx, agentID, agentStatus); err != nil {
		ctx = log.SetRequestBodyToLoggerContext(ctx, fmt.Sprintf("agent ID : %s , status : %s", agentID, agentStatus))
		ctx = log.SetResponseBodyToLoggerContext(ctx, err.Error())
		log.Error(ctx, "error in update agent status for busy user")
		//no need return error
		return userHasCall(ctx, exten), nil
	}

	return userHasCall(ctx, exten), nil
}

func userHasCall(ctx context.Context, extensionNumber string) bool {
	cmd := fmt.Sprintf("show channels like %s", extensionNumber)

	resp, err := command.CMD2Dict(ctx, cmd, "", ",", false)
	if err != nil {
		return false
	}

	if len(resp) > 0 {
		return true
	}

	return false
}

func getAgentID(ctx context.Context, extension string) (string, error) {
	agent := new(agent.Agent)

	if err := agent.LoadAgentByExtension(ctx, extension); err != nil {
		return "", errors.NewByError(err)
	}

	return agent.UUID, nil
}

func updateAgentStatusInFreeswitch(ctx context.Context, agentID, agentStatus string) error {
	cmd := fmt.Sprintf("callcenter_config agent set status %s %s", agentID, agentStatus)

	return command.RunCommand(ctx, cmd, "")
}

func removeCacheFile(ctx context.Context, extension string) {
	conf := config.Get().CallCenter
	cacheFile := conf.CacheFilePath + "directory." + extension + "@" + conf.Context
	req := new(rest.Request)
	req.SetMethod(http.MethodGet)
	req.SetContext(ctx)
	req.SetURL(conf.VoiceURL + "/remove/dialplan?filename=" + url.QueryEscape(cacheFile))
	req.SetHeader("Token", conf.VoiceToken)
	ctx = log.SetStartTimeToLoggerContext(ctx, time.Now())
	resp, err := req.Send()
	if err != nil {
		ctx = log.SetResponseBodyToLoggerContext(ctx, err.Error())
		log.Error(ctx, "error remove cache file")
		return
	}
	if resp.StatusCode == http.StatusOK {
		return
	}

	var response struct {
		Error string `json:"error"`
	}

	b, err := io.ReadAll(resp.Body)
	if err != nil {
		ctx = log.SetResponseBodyToLoggerContext(ctx, err.Error())
		log.Error(ctx, "error read response remove cache file server")
		return
	}
	defer resp.Body.Close()
	if err := json.Unmarshal(b, &response); err != nil {
		ctx = log.SetResponseBodyToLoggerContext(ctx, string(b))
		log.Error(ctx, "error unmarshal response cache file voice server : "+err.Error())
		return
	}

	ctx = log.SetResponseBodyToLoggerContext(ctx, string(b))
	log.Error(ctx, "error remove cache voice server")

	return

}

func (us *UserStatusHistory) saveBusyOrLeaveIntoRedis(ctx context.Context) {
	ctx = log.SetRequestBodyToLoggerContext(ctx, us)
	rdb, err := db.GETRedisDB("agent-history")
	if err != nil {
		ctx = log.SetResponseBodyToLoggerContext(ctx, err.Error())
		log.Error(ctx, "error in get redis db for save agent state history")
		return
	}

	//try for write
	for i := 0; i < 3; i++ {
		err = rdb.Client.Set(ctx, us.Extension, true, 0).Err()
		if err == nil {
			break
		}
	}
	if err != nil {
		ctx = log.SetResponseBodyToLoggerContext(ctx, err.Error())
		log.Error(ctx, "error in save into redis db for save agent state history")
		return
	}
}

func agentHasPendingStateFromRedis(ctx context.Context, extensionNumber string) bool {
	rdb, err := db.GETRedisDB("agent-history")
	if err != nil {
		ctx = log.SetResponseBodyToLoggerContext(ctx, err.Error())
		log.Error(ctx, "error in get redis db for get agent state history")
		//check by mongo
		return true
	}

	_, err = rdb.Client.Get(ctx, extensionNumber).Result()
	if errors.Is(err, redis.Nil) {
		return false
	}
	if err != nil {
		//check by mongo
		return true
	}
	return true
}

func removeAgentStateFromRedis(ctx context.Context, extensionNumber string) error {
	rdb, err := db.GETRedisDB("agent-history")
	if err != nil {
		return errors.NewByError(err)
	}

	//try for delete
	for i := 0; i < 3; i++ {
		err = rdb.Client.Del(ctx, extensionNumber).Err()
		if err == nil {
			break
		}
	}
	if err != nil {
		return errors.NewByError(err)
	}

	return nil
}

// LastHistory load last history status of user
func (us *UserStatusHistory) LastHistoryByExtension(ctx context.Context, extensionNumber string, types []string) error {
	op := options.FindOne().SetSort(bson.M{"requestTime": -1})
	q := bson.M{"extension": extensionNumber}
	if len(types) > 0 {
		q["type"] = bson.M{"$in": types}
	}
	if err := db.GetDB().DefaultMongoConnection().FindOne(ctx, q, userStatusCollection, us, op); err != nil {
		return errors.NewByError(err)
	}
	return nil
}

// UserOpenHistory :
func (us *UserStatusHistory) UserOpenHistoryByExtension(ctx context.Context, extensionNumber string, types []string) (bool, error) {
	err := us.LastHistoryByExtension(ctx, extensionNumber, types)
	if err != nil && !errors.Is(err, mongo.ErrNoDocuments) {
		return false, errors.NewByError(err)
	}
	if err != nil && errors.Is(err, mongo.ErrNoDocuments) {
		return false, nil

	}

	if !us.End.IsZero() {

		return false, nil
	}

	return true, nil
}

func startBusy(ctx context.Context, extensionNumber string) error {
	us := new(UserStatusHistory)

	ok, err := us.UserOpenHistoryByExtension(ctx, extensionNumber, []string{BusyType, LeaveType})
	if err != nil {
		return errors.NewByError(err)
	}
	if !ok {
		return errors.New("agent has no open state history")
	}

	if !us.Start.IsZero() {
		//start before
		return nil
	}

	if err := db.GetDB().DefaultMongoConnection().UpdateOne(ctx, userStatusCollection, bson.M{"_id": us.ID}, bson.M{"$set": bson.M{"start": time.Now()}}); err != nil {
		return errors.NewByError(err)
	}
	return nil
}

func updateAgentBusyOrLeaveState(extensionNumber string) {

	ctx, cancel := context.WithTimeout(context.Background(), time.Second*5)
	defer cancel()

	ctx = log.NewContextWithValue(ctx, extensionNumber, "", "", 200, "", "", "", "service", "", "", "", time.Now())
	if !agentHasPendingStateFromRedis(ctx, extensionNumber) {
		return
	}

	var err error
	for i := 0; i < 3; i++ {
		err = startBusy(ctx, extensionNumber)
		if err == nil {
			break
		}
	}

	if err != nil {
		ctx = log.SetResponseBodyToLoggerContext(ctx, err.Error())
		log.Error(ctx, "error in update agent state in mongo db ")
	}

	if err := removeAgentStateFromRedis(ctx, extensionNumber); err != nil {
		ctx = log.SetResponseBodyToLoggerContext(ctx, err.Error())
		log.Error(ctx, "error in remove user agent state from redis db")
	}

}

// Insert insert history
func (us *UserStatusHistory) InsertLeaveOrBusyByAdmin(ctx context.Context, userExtension string) error {

	userExtensionConn, err := db.GETRedisDB("user-extension")
	if err != nil {
		return errors.NewByError(err)
	}

	user := new(jwt.UserToken)
	if err := userExtensionConn.Client.Get(ctx, userExtension).Scan(user); err != nil && errors.Is(err, redis.Nil) {
		return errors.New(errors.UserNotLogin)
	} else if err != nil {
		return errors.NewByError(err)
	}
	admin, ok := ctx.Value("user-token").(*jwt.UserToken)
	if !ok {
		return errors.New(errors.UserNotLogin)
	}

	if resp, _ := usersIsLoggedIn(ctx, []string{user.ID}); len(resp) < 1 {
		return errors.New(errors.UserNotLogin)
	}

	us.CCAgent = user.Properties["cc_agent"]
	us.SupervisorFullName = user.Properties["supervisorFullname"]
	us.SupervisorUserID = user.Properties["supervisorId"]
	us.AgentGroup = user.Properties["agentGroup"]
	us.AgentGroupID = user.Properties["agentGroupId"]
	exten := user.Properties["extensionNumber"]
	us.Extension = exten
	us.UserID = user.ID
	us.FullName = user.Fullname
	us.AdminUserID = admin.ID
	us.AdminExtension = admin.Properties["extensionNumber"]
	us.AdminFullName = admin.Fullname
	us.AdminCCAgent = admin.Properties["cc_agent"]

	if us.hasPendHistory(ctx, []string{BusyType, LeaveType}) {
		return errors.New(errors.UserHasOpenHistory)
	}

	isInCall, err := updateUserStatusInFreeswitch(ctx, user, false)
	if err != nil {
		return errors.NewByError(err)
	}

	us.ID = primitive.NewObjectID()
	us.RequestTime = time.Now()
	if !isInCall {
		us.Start = us.RequestTime
	}

	err = db.GetDB().DefaultMongoConnection().InsertOne(ctx, userStatusCollection, us)
	if err != nil {
		return errors.NewByError(err)
	}
	if isInCall {
		us.saveBusyOrLeaveIntoRedis(ctx)
	}

	updateUserCurrentStatus(ctx, user, false, us.Type)

	newCtx := log.CopyContextVal(context.Background(), ctx)
	go writeAgentRestOrBusyIntoLongPolling(newCtx, us.Type, user, admin)
	return nil
}

// EndBusyStatusByAdmin :
func EndBusyStatusByAdmin(ctx context.Context, userExtension string) error {
	userExtensionConn, err := db.GETRedisDB("user-extension")
	if err != nil {
		return errors.NewByError(err)
	}

	user := new(jwt.UserToken)
	if err := userExtensionConn.Client.Get(ctx, userExtension).Scan(user); err != nil {
		return errors.NewByError(err)
	}

	admin, ok := ctx.Value("user-token").(*jwt.UserToken)

	if !ok {
		return errors.New(errors.UserNotLogin)
	}

	_, err = updateUserStatusInFreeswitch(ctx, user, true)
	if err != nil {
		return errors.NewByError(err)
	}
	us := new(UserStatusHistory)
	if err := us.LastHistory(ctx, user.ID, []string{BusyType, LeaveType}); err != nil {
		return errors.NewByError(err)
	}

	if !us.End.IsZero() {
		return errors.New("agent has no busy state")
	}

	duration := 0
	if !us.Start.IsZero() {
		duration = int(time.Since(us.Start).Seconds())
	}

	updateDoc := bson.M{"end": time.Now(), "duration": duration}
	updateDoc["isAdminDoIt"] = true
	updateDoc["adminFullName"] = admin.Fullname
	updateDoc["adminUserID"] = admin.ID
	updateDoc["adminExtension"] = admin.Properties["extensionNumber"]
	updateDoc["adminCCAgent"] = admin.Properties["cc_agent"]

	update := bson.M{"$set": updateDoc}
	q := bson.M{"_id": us.ID}

	if err := db.GetDB().DefaultMongoConnection().UpdateOne(ctx, userStatusCollection, q, update); err != nil {
		return errors.NewByError(err)
	}

	updateUserCurrentStatus(ctx, user, true, "")

	newCtx := log.CopyContextVal(context.Background(), ctx)
	go writeAgentRestOrBusyIntoLongPolling(newCtx, "free", user, admin)
	return nil
}

func (us *UserStatusHistories) LastDayOpenStatus(ctx context.Context) error {
	year, month, date := time.Now().Date()
	start := time.Date(year, month, date, 0, 0, 0, 0, time.Local)
	q := bson.M{"requestTime": bson.M{"$lt": start}, "type": bson.M{"$in": []string{BusyType, LeaveType}}, "end": time.Time{}}

	if err := db.GetDB().DefaultMongoConnection().Find(ctx, q, userStatusCollection, nil, us); err != nil {
		return errors.NewByError(err)
	}
	return nil

}

func (us *UserStatusHistories) LastStatus(ctx context.Context, userIDs []string) error {
	q := bson.M{"userId": bson.M{"$in": userIDs}, "type": bson.M{"$in": []string{BusyType, LeaveType}}, "end": time.Time{}}

	if err := db.GetDB().DefaultMongoConnection().Find(ctx, q, userStatusCollection, nil, us); err != nil {
		return errors.NewByError(err)
	}
	return nil

}

func writeAgentRestOrBusyIntoLongPolling(ctx context.Context, newStatus string, user, admin *jwt.UserToken) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	tmp := map[string]string{"newStatus": newStatus, "agent": admin.Fullname}

	body := map[string]interface{}{"newAgentStatus": tmp}
	b, _ := json.Marshal(body)

	if err := longpolling.SetData(ctx, user.Properties["extensionNumber"], b); err != nil {
		ctx = log.SetRequestBodyToLoggerContext(ctx, body)
		ctx = log.SetResponseBodyToLoggerContext(ctx, err.Error())
		log.Error(ctx, "error in write agent new status in redis pub sub")
	}
}

// CloseLastStatus :
func CloseLastStatusIfExist(ctx context.Context, userID string) error {

	us := new(UserStatusHistory)
	if err := us.LastHistory(ctx, userID, []string{BusyType, LeaveType}); err != nil && !errors.Is(err, mongo.ErrNoDocuments) {
		return err
	}

	if !us.End.IsZero() {
		return nil
	}

	duration := 0
	if !us.Start.IsZero() {
		duration = int(time.Since(us.Start).Seconds())
	}

	update := bson.M{"$set": bson.M{"end": time.Now(), "duration": duration}}
	q := bson.M{"_id": us.ID}

	updateUserCurrentStatus(ctx, &jwt.UserToken{ID: us.UserID, Properties: map[string]string{"extensionNumber": us.Extension}}, true, "")

	if err := db.GetDB().DefaultMongoConnection().UpdateOne(ctx, userStatusCollection, q, update); err != nil {
		return errors.NewByError(err)
	}
	return nil
}

// CloseLastStatus :
func (us *UserStatusHistory) Close(ctx context.Context) error {

	if !us.End.IsZero() {
		return nil
	}

	duration := 0
	if !us.Start.IsZero() {
		duration = int(time.Since(us.Start).Seconds())
	}

	update := bson.M{"$set": bson.M{"end": time.Now(), "duration": duration}}
	q := bson.M{"_id": us.ID}

	if err := db.GetDB().DefaultMongoConnection().UpdateOne(ctx, userStatusCollection, q, update); err != nil {
		return errors.NewByError(err)
	}
	return nil
}

func updateUserCurrentStatus(ctx context.Context, user *jwt.UserToken, isDelete bool, status string) {
	historyDB, err := db.GETRedisDB("agent-history")
	if err != nil {
		return
	}
	statusKey := CurrentStatusKey(user.Properties["extensionNumber"])

	if isDelete {
		if err := historyDB.Client.Del(ctx, statusKey).Err(); err != nil {
			ctx = log.SetRequestBodyToLoggerContext(ctx, user)
			ctx = log.SetResponseBodyToLoggerContext(ctx, "error in deleting current status")
			log.Error(ctx, err.Error())
		}

		key := fmt.Sprintf("exist-long-polling-%s", user.ID)
		rdb, err := db.GETRedisDB("longpolling")
		if err != nil {
			return
		}
		val := rdb.Client.Get(ctx, key).Val()
		if val != "" { //use has active long polling so user is online
			if err := historyDB.Client.Set(ctx, statusKey, UserOnlineStatus, 0).Err(); err != nil {
				ctx = log.SetRequestBodyToLoggerContext(ctx, user)
				ctx = log.SetResponseBodyToLoggerContext(ctx, "error in saving current status : "+UserOnlineStatus)
				log.Error(ctx, err.Error())
			}
		}

		return
	}
	if err := historyDB.Client.Set(ctx, statusKey, status, 0).Err(); err != nil {
		ctx = log.SetRequestBodyToLoggerContext(ctx, user)
		ctx = log.SetResponseBodyToLoggerContext(ctx, "error in saving current status : "+UserOnlineStatus)
		log.Error(ctx, err.Error())
	}
}
