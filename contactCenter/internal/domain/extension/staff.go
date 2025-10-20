package extension

import (
	"company/ipcc/aecbase/db"
	"company/ipcc/aecbase/errors"
	"company/ipcc/aecbase/jwt"
	"company/ipcc/aecbase/log"
	"context"
	"time"

	"github.com/percipia/eslgo"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func (s *UserStatusHistory) login(ctx context.Context) error {
	rdb, err := db.GETRedisDB("user-extension")
	if err != nil {
		return err
	}
	user := new(jwt.UserToken)
	if err := rdb.Client.Get(ctx, s.Extension).Scan(user); err != nil {
		return err
	}

	s.FullName = user.Fullname
	s.UserID = user.ID
	s.RequestTime = time.Now()
	if err := closeLastOpenStaffState(ctx, user.ID); err != nil {
		ctx = log.SetRequestBodyToLoggerContext(ctx, s)
		ctx = log.SetResponseBodyToLoggerContext(ctx, err.Error())
		log.Error(ctx, "error in close last open state of staff")
	}
	s.AgentGroup = user.Properties["agentGroup"]
	s.AgentGroupID = user.Properties["agentGroupId"]
	s.Start = time.Now()
	s.ID = primitive.NewObjectID()
	s.CCAgent = user.Properties["cc_agent"]
	s.SupervisorFullName = user.Properties["supervisorFullname"]
	s.SupervisorUserID = user.Properties["supervisorId"]
	updateUserCurrentStatus(ctx, user, false, UserOnlineStatus)
	return db.GetDB().DefaultMongoConnection().InsertOne(ctx, userStatusCollection, s)
}

func logoutStaff(ctx context.Context, extension string) error {
	s := new(UserStatusHistory)
	rdb, err := db.GETRedisDB("user-extension")
	if err != nil {
		return err
	}
	user := new(jwt.UserToken)
	if err := rdb.Client.Get(ctx, extension).Scan(user); err != nil {
		return err
	}

	if user.ID == "" {
		return nil
	}
	if err := s.LastHistory(ctx, user.ID, []string{StaffType}); err != nil {
		return err
	}
	if !s.End.IsZero() {
		return nil
	}

	s.End = time.Now()
	s.Duration = int(s.End.Sub(s.Start).Seconds())
	historyDB, err := db.GETRedisDB("agent-history")
	if err != nil {
		return err
	}
	statusKey := CurrentStatusKey(user.Properties["extensionNumber"])
	if err := historyDB.Client.Del(ctx, statusKey).Err(); err != nil {
		ctx = log.SetRequestBodyToLoggerContext(ctx, user)
		ctx = log.SetResponseBodyToLoggerContext(ctx, "error in deleting current status")
		log.Error(ctx, err.Error())
	}
	return db.GetDB().DefaultMongoConnection().UpdateOne(ctx, userStatusCollection, bson.M{"_id": s.ID}, bson.M{"$set": bson.M{"duration": s.Duration, "end": s.End}})
}

func closeLastOpenStaffState(ctx context.Context, userID string) error {
	s := new(UserStatusHistory)

	//temp (for raise condition)
	time.Sleep(500 * time.Millisecond)
	err := s.LastHistory(ctx, userID, []string{StaffType})

	if err != nil && errors.Is(err, mongo.ErrNoDocuments) {
		return nil
	}

	if err != nil {
		return err
	}
	if !s.End.IsZero() {
		return nil
	}
	s.End = time.Now()
	s.Duration = int(s.End.Sub(s.Start).Seconds())
	return db.GetDB().DefaultMongoConnection().UpdateOne(ctx, userStatusCollection, bson.M{"_id": s.ID}, bson.M{"$set": bson.M{"duration": s.Duration, "end": s.End}})
}

func handleStaffState(e *eslgo.Event) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*5)
	defer cancel()

	switch e.GetHeader("Event-Subclass") {
	case "sofia::register":
		ctx = log.SetRequestBodyToLoggerContext(ctx, e.String())
		// s := new(UserStatusHistory)
		// s.Type = StaffType
		// s.Extension = e.GetHeader("from-user")
		// if err := s.login(ctx); err != nil {
		// 	ctx = log.SetResponseBodyToLoggerContext(ctx, err.Error())
		// 	log.Error(ctx, "error in update staff state")
		// }
		// toggleAgentQueueFsCli(ctx, e.GetHeader("from-user"), true)

	case "sofia::unregister":
		ctx = log.SetRequestBodyToLoggerContext(ctx, e.String())
		// if err := logoutStaff(ctx, e.GetHeader("from-user")); err != nil {
		// 	ctx = log.SetResponseBodyToLoggerContext(ctx, err.Error())
		// 	log.Error(ctx, "error in update staff state")
		// }
		// toggleAgentQueueFsCli(ctx, e.GetHeader("from-user"), false)

	}
}

func usersIsLoggedIn(ctx context.Context, userIDs []string) (map[string]bool, error) {
	q := bson.M{"userId": bson.M{"$in": userIDs}, "end": time.Time{}, "type": StaffType}
	us := new(UserStatusHistories)
	op := options.Find().SetProjection(bson.M{"userId": 1})
	err := db.GetDB().DefaultMongoConnection().Find(ctx, q, userStatusCollection, nil, us, op)
	if err != nil {
		return nil, errors.NewByError(err)
	}
	m := make(map[string]bool)
	for _, u := range *us {
		m[u.UserID] = true
	}
	return m, nil

}

func Login(ctx context.Context, extension string) error {
	s := new(UserStatusHistory)
	s.Type = StaffType
	s.Extension = extension
	return s.login(ctx)
}

func Logout(ctx context.Context, extension string) error {
	return logoutStaff(ctx, extension)
}

func LoginIfNot(ctx context.Context, extension string) error {
	s := new(UserStatusHistory)
	s.Type = StaffType
	s.Extension = extension
	err := s.LastHistoryByExtension(ctx, extension, []string{StaffType})
	if err != nil && errors.Is(err, mongo.ErrNoDocuments) {
		tmp := new(UserStatusHistory)
		tmp.Extension = extension
		return tmp.login(ctx)
	}
	return nil
}

func CurrentStatusKey(extension string) string {
	return "currentStatus:" + extension
}
