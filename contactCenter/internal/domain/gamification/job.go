package gamification

import (
	"company/ipcc/aecbase/db"
	"company/ipcc/aecbase/log"
	"context"
	"encoding/json"
	"sync"
	"time"
)

const (
	ahtPRefix      = "aht-"
	bestAHTPrefix  = "best-aht-"
	accPrefix      = "acc-"
	bestACCPrefix  = "best-acc-"
	pollPrefix     = "poll-"
	bestPollPrefix = "best-poll-"
)

// StartJob : run job for update gamification
func StartJob() {

	//run immediately
	wg := sync.WaitGroup{}
	wg.Add(3)
	go func() {
		updateAHT()
		defer wg.Done()
	}()
	go func() {
		updateACC()
		defer wg.Done()
	}()
	go func() {
		updateAvgPoll()
		defer wg.Done()
	}()

	wg.Wait()

	for range time.Tick(8 * time.Hour) {
		wg := sync.WaitGroup{}
		wg.Add(3)
		go func() {
			updateAHT()
			defer wg.Done()
		}()
		go func() {
			updateACC()
			defer wg.Done()
		}()
		go func() {
			updateAvgPoll()
			defer wg.Done()
		}()

		wg.Wait()
	}
}

func updateAHT() {
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute*5)
	defer cancel()

	ctx = log.NewContextWithValue(ctx, "update AHT cache", "", "", 200, "", "", log.GetTypeValueCronjob(), "", "", "", "", time.Now())

	resp, err := avgHandlingTime(ctx)

	if err != nil {
		ctx = log.SetStatusCodeToLoggerContext(ctx, 400)
		ctx = log.SetResponseBodyToLoggerContext(ctx, "error in update ")
		log.Error(ctx, err.Error())
		return
	}

	dbConn, err := db.GETRedisDB("gamification")
	if err != nil {
		ctx = log.SetStatusCodeToLoggerContext(ctx, 400)
		ctx = log.SetResponseBodyToLoggerContext(ctx, "error in update ")
		log.Error(ctx, err.Error())
		return
	}

	if len(resp) < 2 {
		//remove old data if exist
		dbConn.Client.Del(ctx, bestAHTPrefix)
		dbConn.Client.Del(ctx, ahtPRefix)
		ctx = log.SetStatusCodeToLoggerContext(ctx, 200)
		ctx = log.SetResponseBodyToLoggerContext(ctx, resp)
		log.Info(ctx, "length of response is less than 2")
		return
	}

	length := 3

	if len(resp) < length {
		length = len(resp)
	}

	bestAHT := resp[0:length]

	b, _ := json.Marshal(bestAHT)
	if err := dbConn.Client.Set(ctx, bestAHTPrefix, string(b), 0).Err(); err != nil {
		ctx = log.SetStatusCodeToLoggerContext(ctx, 400)
		ctx = log.SetResponseBodyToLoggerContext(ctx, "error in update ")
		log.Error(ctx, err.Error())
		return
	}

	ahtMap := make(map[string]AHT)

	for _, aht := range resp {
		ahtMap[aht.Extension] = aht
	}

	tmp, err := json.Marshal(ahtMap)
	if err != nil {
		ctx = log.SetStatusCodeToLoggerContext(ctx, 400)
		ctx = log.SetResponseBodyToLoggerContext(ctx, "error in marshal data")
		log.Error(ctx, err.Error())
		return

	}

	if err := dbConn.Client.Set(ctx, ahtPRefix, string(tmp), 0).Err(); err != nil {
		ctx = log.SetStatusCodeToLoggerContext(ctx, 400)
		ctx = log.SetResponseBodyToLoggerContext(ctx, "error in update ")
		log.Error(ctx, err.Error())
	}

}

func updateACC() {
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute*5)
	defer cancel()

	ctx = log.NewContextWithValue(ctx, "update answered call count cache", "", "", 200, "", "", log.GetTypeValueCronjob(), "", "", "", "", time.Now())

	resp, err := answeredCallCount(ctx)

	if err != nil {
		ctx = log.SetStatusCodeToLoggerContext(ctx, 400)
		ctx = log.SetResponseBodyToLoggerContext(ctx, "error in update ")
		log.Error(ctx, err.Error())
		return
	}

	dbConn, err := db.GETRedisDB("gamification")
	if err != nil {
		ctx = log.SetStatusCodeToLoggerContext(ctx, 400)
		ctx = log.SetResponseBodyToLoggerContext(ctx, "error in update ")
		log.Error(ctx, err.Error())
		return
	}

	if len(resp) < 2 {
		//remove old data if exist
		dbConn.Client.Del(ctx, bestACCPrefix)
		dbConn.Client.Del(ctx, accPrefix)

		ctx = log.SetStatusCodeToLoggerContext(ctx, 200)
		ctx = log.SetResponseBodyToLoggerContext(ctx, resp)
		log.Info(ctx, "length of response is less than 2")
		return
	}

	length := 3

	if len(resp) < length {
		length = len(resp)
	}

	bestCount := resp[0:length]

	b, _ := json.Marshal(bestCount)
	if err := dbConn.Client.Set(ctx, bestACCPrefix, string(b), 0).Err(); err != nil {
		ctx = log.SetStatusCodeToLoggerContext(ctx, 400)
		ctx = log.SetResponseBodyToLoggerContext(ctx, "error in update ")
		log.Error(ctx, err.Error())
		return
	}

	accMap := make(map[string]CallCount)

	for _, aht := range resp {
		accMap[aht.Extension] = aht
	}

	tmp, err := json.Marshal(accMap)
	if err != nil {
		ctx = log.SetStatusCodeToLoggerContext(ctx, 400)
		ctx = log.SetResponseBodyToLoggerContext(ctx, "error in marshal data")
		log.Error(ctx, err.Error())
		return

	}

	if err := dbConn.Client.Set(ctx, accPrefix, string(tmp), 0).Err(); err != nil {
		ctx = log.SetStatusCodeToLoggerContext(ctx, 400)
		ctx = log.SetResponseBodyToLoggerContext(ctx, "error in update ")
		log.Error(ctx, err.Error())
	}

}

func updateAvgPoll() {
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute*5)
	defer cancel()

	ctx = log.NewContextWithValue(ctx, "update AVG poll cache", "", "", 200, "", "", log.GetTypeValueCronjob(), "", "", "", "", time.Now())

	resp, err := avgPollReceived(ctx)

	if err != nil {
		ctx = log.SetStatusCodeToLoggerContext(ctx, 400)
		ctx = log.SetResponseBodyToLoggerContext(ctx, "error in update ")
		log.Error(ctx, err.Error())
		return
	}

	dbConn, err := db.GETRedisDB("gamification")
	if err != nil {
		ctx = log.SetStatusCodeToLoggerContext(ctx, 400)
		ctx = log.SetResponseBodyToLoggerContext(ctx, "error in update ")
		log.Error(ctx, err.Error())
		return
	}

	if len(resp) < 2 {
		//remove old data if exist
		dbConn.Client.Del(ctx, bestPollPrefix)
		dbConn.Client.Del(ctx, pollPrefix)

		ctx = log.SetStatusCodeToLoggerContext(ctx, 200)
		ctx = log.SetResponseBodyToLoggerContext(ctx, resp)
		log.Info(ctx, "length of response is less than 2")
		return
	}

	length := 3

	if len(resp) < length {
		length = len(resp)
	}

	bestPoll := resp[0:length]

	b, _ := json.Marshal(bestPoll)
	if err := dbConn.Client.Set(ctx, bestPollPrefix, string(b), 0).Err(); err != nil {
		ctx = log.SetStatusCodeToLoggerContext(ctx, 400)
		ctx = log.SetResponseBodyToLoggerContext(ctx, "error in update ")
		log.Error(ctx, err.Error())
		return
	}

	pollMap := make(map[string]AgentPoll)

	for _, aht := range resp {
		pollMap[aht.Extension] = aht
	}

	tmp, err := json.Marshal(pollMap)
	if err != nil {
		ctx = log.SetStatusCodeToLoggerContext(ctx, 400)
		ctx = log.SetResponseBodyToLoggerContext(ctx, "error in marshal data")
		log.Error(ctx, err.Error())
		return

	}

	if err := dbConn.Client.Set(ctx, pollPrefix, string(tmp), 0).Err(); err != nil {
		ctx = log.SetStatusCodeToLoggerContext(ctx, 400)
		ctx = log.SetResponseBodyToLoggerContext(ctx, "error in update ")
		log.Error(ctx, err.Error())
	}

}
