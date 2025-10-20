package core

import (
	"company/ipcc/aecbase/db"
	"company/ipcc/aecbase/errors"
	"company/ipcc/contactCenter/config"
	calldata "company/ipcc/contactCenter/internal/domain/callData"
	"company/ipcc/contactCenter/internal/domain/command"
	"company/ipcc/contactCenter/internal/domain/consts"
	"context"

	"fmt"
	"time"
)

// CallGraph :
type CallGraph struct {
	EndEpoch               int   `gorm:"column:end_epoch"`
	Duration               int   `gorm:"column:duration"`
	WaitSec                int   `gorm:"column:waitsec"`
	CCQueueAnsweredEpoch   int   `gorm:"column:cc_queue_answered_epoch"`
	CCQueueTerminatedEpoch int   `gorm:"column:cc_queue_terminated_epoch"`
	CCQueueJoinedEpoch     int   `gorm:"column:cc_queue_joined_epoch"`
	CCQueueCanceledEpoch   int   `gorm:"column:cc_queue_canceled_epoch"`
	HourOfDate             int   `gorm:"column:hour_of_date"`
	Count                  int64 `gorm:"column:count"`
}

// CallCount :
type CallCount struct {
	HourOfDate int    `gorm:"column:hour_of_date"`
	Count      int    `gorm:"column:count"`
	Cause      string `gorm:"column:cause"`
}

// GetKPI get dashboard KPI
func GetKPI(ctx context.Context, date time.Time, queue string) (map[string]string, error) {
	start := date
	end := date.Add(24 * time.Hour)
	dbName := config.Get().FreeSwitchDB.DBName
	allBrCallCC := []CallGraph{}
	err := db.GetSQLDB(ctx, dbName).Table(consts.CDRTableName).
		Where("start_stamp >= ? AND start_stamp < ?", start, end).
		Where("cc_queue = ?", queue).
		Where("cc_cause in (?) ", []string{"answered", "cancel"}).
		Select("duration,waitsec,end_epoch,cc_queue_joined_epoch,cc_queue_answered_epoch,cc_queue_terminated_epoch").
		Find(&allBrCallCC).Error

	if err != nil {
		return nil, errors.NewByError(err)
	}

	totalBridge := len(allBrCallCC)

	talkTime := 0
	mxWaiting := 0
	waitTime := 0
	maxTalkTime := 0

	for _, abc := range allBrCallCC {
		wt := 0
		ttime := 0
		if abc.CCQueueJoinedEpoch != 0 && abc.CCQueueAnsweredEpoch != 0 {
			wt = abc.CCQueueAnsweredEpoch - abc.CCQueueJoinedEpoch
		} else {
			wt = abc.WaitSec
		}

		if abc.CCQueueAnsweredEpoch != 0 && abc.CCQueueTerminatedEpoch == 0 {
			ttime = abc.EndEpoch - abc.CCQueueAnsweredEpoch
		} else if abc.CCQueueAnsweredEpoch != 0 && abc.CCQueueTerminatedEpoch != 0 {
			ttime = abc.CCQueueTerminatedEpoch - abc.CCQueueAnsweredEpoch
		} else {
			ttime = abc.Duration - abc.WaitSec
		}

		if wt > 0 {
			waitTime += wt
		}
		if ttime > 0 {
			talkTime += ttime
		}

		if ttime > maxTalkTime {
			maxTalkTime = ttime
		}
		if wt > mxWaiting {
			mxWaiting = wt
		}
	}

	var tt int
	if totalBridge == 0 {
		tt = 1
	} else {
		tt = totalBridge
	}

	avgTalkTime := time.Unix(int64(talkTime/tt), 0).UTC().Format("15:04:05")
	maxTalkTimeStr := time.Unix(int64(maxTalkTime), 0).UTC().Format("15:04:05")
	maxWaitTime := time.Unix(int64(mxWaiting), 0).UTC().Format("15:04:05")
	avgWaitTime := time.Unix(int64(waitTime/tt), 0).UTC().Format("15:04:05")

	timehistOfQueue := map[string]string{
		"average_wait_time": avgWaitTime,
		"average_call_time": avgTalkTime,
		"maximum_wait_time": maxWaitTime,
		"maximum_call_time": maxTalkTimeStr,
	}

	return timehistOfQueue, nil
}

// GetAverageCallGraph : get average call graph
func GetAverageCallGraph(ctx context.Context, start time.Time, queue string) ([]map[string]interface{}, error) {
	end := start.Add(24 * time.Hour)
	acallGraph := []map[string]interface{}{}
	dbName := config.Get().FreeSwitchDB.DBName
	cdrs := []CallGraph{}
	err := db.GetSQLDB(ctx, dbName).Table(consts.CDRTableName).
		Where("start_stamp >= ? AND start_stamp < ?", start, end).
		Where("cc_queue = ?", queue).
		Where("cc_cause in (?) ", []string{"answered", "cancel"}).Group("hour_of_date").Order("hour_of_date ASC").
		Select("count(*) as count,EXTRACT(HOUR FROM start_stamp) as hour_of_date,sum(duration) as duration ,sum(waitsec) as waitsec,sum(end_epoch) as end_epoch,sum(cc_queue_joined_epoch) as cc_queue_joined_epoch,sum(cc_queue_answered_epoch) as cc_queue_answered_epoch ,sum(cc_queue_terminated_epoch) as cc_queue_terminated_epoch").
		Find(&cdrs).Error

	if err != nil {
		return nil, errors.NewByError(err)
	}

	for i := 0; i < len(cdrs); i++ {
		abc := cdrs[i]
		talkTime := 0
		waitTime := 0

		if abc.CCQueueJoinedEpoch != 0 && abc.CCQueueAnsweredEpoch != 0 {
			wt := abc.CCQueueAnsweredEpoch - abc.CCQueueJoinedEpoch
			if wt > 0 {
				waitTime += wt

			}
		} else {
			wt := abc.WaitSec
			waitTime += wt
		}

		if abc.CCQueueAnsweredEpoch != 0 && abc.CCQueueTerminatedEpoch == 0 {
			ttime := abc.EndEpoch - abc.CCQueueAnsweredEpoch
			talkTime += ttime
		} else if abc.CCQueueAnsweredEpoch != 0 && abc.CCQueueTerminatedEpoch != 0 {
			ttime := abc.CCQueueTerminatedEpoch - abc.CCQueueAnsweredEpoch
			talkTime += ttime
		} else {
			ttime := abc.Duration - abc.WaitSec
			talkTime += ttime
		}

		avgTalkTime := talkTime / int(abc.Count)
		avgWaitTime := waitTime / int(abc.Count)

		tcallPerHours := map[string]interface{}{
			"Average_answered_call": avgTalkTime,
			"Average_waited_call":   avgWaitTime,
			"Hour_of_day":           abc.HourOfDate,
		}

		acallGraph = append(acallGraph, tcallPerHours)
	}

	return acallGraph, nil
}

// GetCallCountGraph : get call count graph
func GetCallCountGraph(ctx context.Context, start time.Time, queue string) (any, error) {
	end := start.Add(24 * time.Hour)
	dbName := config.Get().FreeSwitchDB.DBName
	counts := []CallCount{}
	err := db.GetSQLDB(ctx, dbName).Table(consts.CDRTableName).
		Where("start_stamp >= ? AND start_stamp < ?", start, end).
		Where("cc_queue = ?", queue).
		Where("cc_cause in (?)", []string{"answered", "cancel"}).Group("hour_of_date,cc_cause").Order("hour_of_date ASC").
		Select("EXTRACT(HOUR FROM start_stamp) as hour_of_date,count(*) as count ,cc_cause as cause ").
		Find(&counts).Error
	if err != nil {
		return nil, errors.NewByError(err)
	}
	resp := make([]map[string]interface{}, 0)
	for i := 0; i < 24; i++ {
		count1 := findCount(counts, i, "answered")
		count2 := findCount(counts, i, "cancel")
		tmp := map[string]interface{}{
			"answered":     count1.Count,
			"cancel":       count2.Count,
			"hour_of_date": i,
		}
		resp = append(resp, tmp)
	}
	return resp, nil
}

func findCount(counts []CallCount, hour int, cause string) CallCount {
	for _, c := range counts {
		if c.HourOfDate == hour && c.Cause == cause {
			return c
		}
	}

	return CallCount{HourOfDate: hour, Cause: cause}
}

// AgentDrop : option 1: eavesdrop , 2: conference
func AgentDrop(ctx context.Context, extension, spyExtension, uuid, dest string, option uint) error {
	c := new(calldata.CallData)
	c.Count = 1
	c.Extension = extension

	switch option {
	case 1:
		c.Type = calldata.Listening
		go c.Insert(ctx, "")
		return eavesDrop(ctx, extension, spyExtension, uuid, dest)
	case 2:
		c.Type = calldata.Guidance
		go c.Insert(ctx, "")
		return conference(ctx, extension, spyExtension, uuid, dest, option)
	case 3:
		c.Type = calldata.Conference
		go c.Insert(ctx, "")
		return conference(ctx, extension, spyExtension, uuid, dest, option)
	default:
		return errors.New(errors.WrongOptionID)
	}
}

func eavesDrop(ctx context.Context, extension, spyExtension, uuid, dest string) error {

	cmd := fmt.Sprintf("{origination_caller_id_number=%s,caller_id_name=%s,caller_id_number=%s}sofia/internal/%s%%%s '&eavesdrop(%s)'", dest, dest, dest, spyExtension, config.Get().CallCenter.Context, uuid)
	_, err := command.CMD2Dict(ctx, "originate", cmd, "|", true)
	return err
}

func conference(ctx context.Context, extension, spyExtension, uuid, dest string, option uint) error {
	cmd := fmt.Sprintf("{origination_caller_id_number=%s,caller_id_name=%s,caller_id_number=%s}sofia/internal/%s%%%s 'queue_dtmf:w%d@500,eavesdrop:%s' inline", dest, dest, dest, spyExtension, config.Get().CallCenter.Context, option, uuid)
	_, err := command.CMD2Dict(ctx, "originate", cmd, "|", true)
	return err
}
