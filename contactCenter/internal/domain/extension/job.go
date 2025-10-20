package extension

import (
	"company/ipcc/aecbase/db"
	"company/ipcc/aecbase/errors"
	"company/ipcc/aecbase/jwt"
	"company/ipcc/aecbase/log"
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/robfig/cron/v3"
)

func StartJob() {

	c := cron.New(cron.WithLocation(time.Local))
	c.AddFunc("0 0 * * * ", closeLastStatusOfUser)

	c.Start()

	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			logoutInActiveUser()
		}
	}

}

func closeLastStatusOfUser() {
	// close last status of user
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute*2)
	defer cancel()
	ctx = log.NewContextWithValue(ctx, "", "", "", 0, "", "", log.CronjobLayerType, "", "", "", "", time.Now())
	ahs := new(UserStatusHistories)

	if err := ahs.LastDayOpenStatus(ctx); err != nil {
		ctx = log.SetResponseBodyToLoggerContext(ctx, err.Error())
		log.Error(ctx, "error to file last open status")
		return
	}

	if len(*ahs) == 0 {
		log.Info(ctx, "no last open status")
		return
	}

	userIDs := []string{}

	for i := 0; i < len(*ahs); i++ {

		if err := (*ahs)[i].Close(ctx); err != nil {
			ctx = log.SetResponseBodyToLoggerContext(ctx, err.Error())
			ctx = log.SetRequestBodyToLoggerContext(ctx, (*ahs)[i])
			log.Error(ctx, "error to close last open status")
			continue
		}

		updateUserCurrentStatus(ctx, &jwt.UserToken{ID: (*ahs)[i].UserID, Properties: map[string]string{"extensionNumber": (*ahs)[i].Extension}}, true, "")
		userIDs = append(userIDs, (*ahs)[i].UserID)
	}

	ctx = log.SetRequestBodyToLoggerContext(ctx, ahs)
	log.Info(ctx, "close last open status")

	loggedIn, err := usersIsLoggedIn(ctx, userIDs)
	if err != nil {
		ctx = log.SetRequestBodyToLoggerContext(ctx, userIDs)
		ctx = log.SetResponseBodyToLoggerContext(ctx, err.Error())
		log.Error(ctx, "error to get logged in users")
		return
	}

	for i := 0; i < len(*ahs); i++ {
		if !(loggedIn)[(*ahs)[i].UserID] {
			continue
		}

		tmp := new(UserStatusHistory)
		tmp.UserID = (*ahs)[i].UserID
		tmp.Reason = (*ahs)[i].Reason
		tmp.Type = (*ahs)[i].Type
		tmp.ReasonID = (*ahs)[i].ReasonID
		tmp.Extension = (*ahs)[i].Extension
		tmp.FullName = (*ahs)[i].FullName
		tmp.AgentGroup = (*ahs)[i].AgentGroup
		tmp.AgentGroupID = (*ahs)[i].AgentGroupID
		tmp.CCAgent = (*ahs)[i].CCAgent
		tmp.SupervisorFullName = (*ahs)[i].SupervisorFullName
		tmp.SupervisorUserID = (*ahs)[i].SupervisorUserID
		//may be break time not started
		if !(*ahs)[i].Start.IsZero() {
			tmp.Start = time.Now()
		}
		tmp.RequestTime = time.Now()
		if tmp.hasPendHistory(ctx, []string{(*ahs)[i].Type}) {
			continue
		}

		if err := tmp.InsertHistory(ctx); err != nil {
			ctx = log.SetRequestBodyToLoggerContext(ctx, tmp)
			ctx = log.SetResponseBodyToLoggerContext(ctx, err.Error())
			log.Error(ctx, "error to insert history")
			continue
		}

		updateUserCurrentStatus(ctx, &jwt.UserToken{ID: (*ahs)[i].UserID, Properties: map[string]string{"extensionNumber": (*ahs)[i].Extension}}, false, tmp.Type)

	}

	log.Info(ctx, "close last open status successfully")

}

func logoutInActiveUser() {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*5)
	ctx = log.NewContextWithValue(ctx, "", "", "", 200, "", "", log.CronjobLayerType, "", "", "", "", time.Now())
	rdb, err := db.GETRedisDB("longpolling")
	if err != nil {
		ctx = log.SetResponseBodyToLoggerContext(ctx, err.Error())
		log.Error(ctx, "error in get redis db")
		return
	}

	defer cancel()
	userIDs, err1 := userList(ctx, rdb.Client)
	if err1 != nil {
		ctx = log.SetResponseBodyToLoggerContext(ctx, err1.Error())
		log.Error(ctx, "error in get user list")
		return
	}

	length := len(userIDs)
	for i := 0; i < length; i++ {
		key := fmt.Sprintf("exist-long-polling-%s", userIDs[i])
		val := rdb.Client.Get(ctx, key).Val()

		if val != "" { //use has active long polling
			continue
		}

		key = fmt.Sprintf("had-long-polling-%s", userIDs[i])
		val = rdb.Client.Get(ctx, key).Val()
		log.SetRequestBodyToLoggerContext(ctx, key)
		log.Info(ctx, "user is inactive, logout")

		go func(userID, val string) {

			if err := logoutUser(userID, val); err == nil {
				rdb.Client.Del(context.Background(), fmt.Sprintf("had-long-polling-%s", userID))
			}
		}(userIDs[i], val)

	}

}

// func userList(ctx context.Context, rdb db.RedisClient) ([]string, error) {

// 	resp := rdb.Keys(ctx, "had-long-polling*")

// 	return resp.Val(), resp.Err()

// }

func userList(ctx context.Context, rdb db.RedisClient) ([]string, error) {
	keys := []string{}
	cursor := uint64(0)
	count := int64(100)
	timeout := 3 * time.Second
	for {
		timeoutCtx, cancel := context.WithTimeout(ctx, timeout)
		defer cancel()
		tmp, cur, err := rdb.Scan(timeoutCtx, cursor, "had-long-polling*", count).Result()
		if err != nil {
			if !errors.Is(err, redis.Nil) {
				log.Error(ctx, "error in scan redis had-long-polling* : %s"+err.Error())
			}
			return keys, nil
		}
		for i := 0; i < len(tmp); i++ {
			if len(tmp[i]) > len("had-long-polling-") {
				keys = append(keys, tmp[i][len("had-long-polling-"):])
			}
		}
		if cur == 0 {
			return keys, nil
		}
		cursor = (cur + 1) * uint64(count)
	}

}

func logoutUser(userID string, extension string) error {

	ctx, cancel := context.WithTimeout(context.Background(), time.Second*2)
	defer cancel()
	ctx = log.NewContextWithValue(ctx, "", "", "", 0, "", "", log.CronjobLayerType, "", "", "", "", time.Now())

	dbConn, err := db.GETRedisDB("token")
	if err != nil {
		return err
	}

	if err := dbConn.Client.Del(ctx, userID).Err(); err != nil {
		return err
	}

	accessTokenKey := fmt.Sprintf("access-token-%s", userID)
	if err := dbConn.Client.Del(ctx, accessTokenKey).Err(); err != nil {
		return err
	}
	rdb, err := db.GETRedisDB("longpolling")
	if err != nil {
		return err
	}
	keyHadPolling := fmt.Sprintf("had-long-polling-%s", userID)
	if err := rdb.Client.Del(ctx, keyHadPolling).Err(); err != nil {
		return err
	}
	err = CloseLastStatusIfExist(ctx, userID)
	if err != nil {
		log.SetRequestBodyToLoggerContext(ctx, fmt.Sprintf("userID : %s , extension : %s", userID, extension))
		log.SetResponseBodyToLoggerContext(ctx, err.Error())
		log.Error(ctx, "error to close last status")
		return err
	}

	if err := LogoutFromAllQueueIfExist(ctx, extension); err != nil {
		log.SetRequestBodyToLoggerContext(ctx, fmt.Sprintf("userID : %s , extension : %s", userID, extension))
		log.SetResponseBodyToLoggerContext(ctx, err.Error())
		log.Error(ctx, "error to logout user from all queues")
		return err
	}

	if err := Logout(ctx, extension); err != nil {
		log.SetRequestBodyToLoggerContext(ctx, fmt.Sprintf("userID : %s , extension : %s", userID, extension))
		log.SetResponseBodyToLoggerContext(ctx, err.Error())
		log.Error(ctx, "error to logout")
		return err
	}
	return nil
}
