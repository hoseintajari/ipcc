package longpolling

import (
	"company/ipcc/aecbase/db"
	"company/ipcc/aecbase/errors"
	"company/ipcc/aecbase/jwt"
	"company/ipcc/aecbase/log"
	"context"
	"encoding/json"
	"fmt"
	"time"
)

func GetLongPolling(ctx context.Context) (any, error) {
	user, ok := ctx.Value("user-token").(*jwt.UserToken)
	if !ok {
		return nil, errors.New(errors.UserNotLogin)
	}

	rdb, err := db.GETRedisDB("longpolling")
	if err != nil {
		return nil, err
	}

	du := (time.Second * 37)
	key := fmt.Sprintf("exist-long-polling-%s", user.ID)
	if err := rdb.Client.Set(ctx, key, user.Properties["extensionNumber"], du).Err(); err != nil {
		return nil, err
	}

	keyHadPolling := fmt.Sprintf("had-long-polling-%s", user.ID)
	if err := rdb.Client.Set(ctx, keyHadPolling, user.Properties["extensionNumber"], time.Hour*1).Err(); err != nil {
		ctx = log.SetRequestBodyToLoggerContext(ctx, keyHadPolling)
		ctx = log.SetResponseBodyToLoggerContext(ctx, err.Error())
		log.Error(ctx, "error in write had active long polling")
	}

	channel := "longpolling:" + user.Properties["extensionNumber"]
	pubsub := rdb.Client.Subscribe(ctx, channel)
	defer pubsub.Close()
	du = (time.Second * 9) + (400 * time.Millisecond)

	for {
		select {
		case <-ctx.Done():
			newCtx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
			defer cancel()
			if err := rdb.Client.Set(newCtx, key, user.ID, du).Err(); err != nil {
				ctx = log.SetRequestBodyToLoggerContext(ctx, key)
				ctx = log.SetResponseBodyToLoggerContext(ctx, err.Error())
				log.Error(ctx, "error in write into active long polling")
			}
			return nil, ctx.Err()
		case msg := <-pubsub.Channel():
			if msg != nil {
				newCtx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
				defer cancel()
				if err := rdb.Client.Set(newCtx, key, user.ID, du).Err(); err != nil {
					ctx = log.SetRequestBodyToLoggerContext(ctx, key)
					ctx = log.SetResponseBodyToLoggerContext(ctx, err.Error())
					log.Error(ctx, "error in write into active long polling")
				}
				resp := unmarshalPayload(ctx, msg.Payload)
				return resp, nil
			}

		}
	}
}

func SetData(ctx context.Context, userExtensionNumber string, data []byte) error {

	rdb, err := db.GETRedisDB("longpolling")
	if err != nil {
		return err
	}

	channel := "longpolling:" + userExtensionNumber
	err = rdb.Client.Publish(ctx, channel, data).Err()
	if err != nil {
		return err
	}

	return nil
}

func unmarshalPayload(ctx context.Context, payload string) any {
	var resp map[string]interface{}
	err := json.Unmarshal([]byte(payload), &resp)
	if err != nil {
		ctx = log.SetRequestBodyToLoggerContext(ctx, payload)
		ctx = log.SetResponseBodyToLoggerContext(ctx, "error in unmarshalling long polling data")
		log.Error(ctx, err.Error())
		return nil
	}

	return resp
}
