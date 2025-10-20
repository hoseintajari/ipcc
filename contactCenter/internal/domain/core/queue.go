package core

import (
	"company/ipcc/aecbase/db"
	"company/ipcc/aecbase/errors"
	"company/ipcc/contactCenter/config"
	"company/ipcc/contactCenter/internal/domain/command"
	"company/ipcc/contactCenter/internal/domain/consts"
	"context"
	"strconv"
	"strings"
	"sync"
	"time"
)

var ()

// QueueMemberInfo is a struct that represents the call center member info
type QueueMemberInfo struct {
	Queue         string
	AgentCmd      string
	MemberCmd     string
	AgentList     string
	GetVarUUID    string
	UUIDBroadcast string
}

// Queue is a struct that represents the call center queue
type Queue struct {
	CallCenterQueueUUID                    string `gorm:"primary_key"`
	DomainUUID                             string
	DialplanUUID                           string
	QueueName                              string
	QueueExtension                         string
	QueueStrategy                          string
	QueueMOHSound                          string
	QueueRecordTemplate                    string
	QueueTimeBaseScore                     string
	QueueMaxWaitTime                       int
	QueueMaxWaitTimeWithNoAgent            int
	QueueMaxWaitTimeWithNoAgentTimeReached int
	QueueTierRulesApply                    string
	QueueTierRuleWaitSecond                int
	QueueTierRuleNoAgentNoWait             string
	QueueTimeoutAction                     string
	QueueDiscardAbandonedAfter             int
	QueueAbandonedResumeAllowed            string
	QueueTierRuleWaitMultiplyLevel         string
	QueueCIDPrefix                         string
	QueueAnnounceSound                     string
	QueueAnnounceFrequency                 int
	QueueCCExitKeys                        string
	QueueDescription                       string
}

// CDR : call detail report
type CDR struct {
	CallerIDName           string    `gorm:"column:caller_id_name"`
	CallerIDNumber         string    `gorm:"column:caller_id_number"`
	DestinationNumber      string    `gorm:"column:destination_number"`
	StartStamp             time.Time `gorm:"column:start_stamp;primary_key"`
	AnswerStamp            time.Time `gorm:"column:answer_stamp"`
	EndStamp               time.Time `gorm:"column:end_stamp"`
	EndEpoch               int       `gorm:"column:end_epoch"`
	Duration               int       `gorm:"column:duration"`
	HangupCause            string    `gorm:"column:hangup_cause"`
	UUID                   string    `gorm:"column:uuid"`
	BlegUUID               string    `gorm:"column:bleg_uuid"`
	AccountCode            string    `gorm:"column:account_code"`
	CCQueue                string    `gorm:"column:cc_queue"`
	CCAgent                string    `gorm:"column:cc_agent"`
	CCCause                string    `gorm:"column:cc_cause"`
	AnswerSec              int       `gorm:"column:answersec"`
	WaitSec                int       `gorm:"column:waitsec"`
	CCSide                 string    `gorm:"column:cc_side"`
	CCAgentBridged         string    `gorm:"column:cc_agent_bridged"`
	CurrentApplication     string    `gorm:"column:current_application"`
	TransferHistory        string    `gorm:"column:transfer_history"`
	IVRMenuStatus          string    `gorm:"column:ivr_menu_status"`
	FromUserExists         string    `gorm:"column:from_user_exists"`
	UserExists             string    `gorm:"column:user_exists"`
	Direction              string    `gorm:"column:direction"`
	RecordMS               int       `gorm:"column:record_ms"`
	DigitsDialed           string    `gorm:"column:digits_dialed"`
	BridgeChannel          string    `gorm:"column:bridge_channel"`
	TerminalNumberReceived int       `gorm:"column:terminal_number_received"`
	PollReceived           int       `gorm:"column:poll_received"`
	VoicemailStatus        string    `gorm:"column:voicemail_status"`
	CCEnex                 string    `gorm:"column:cc_enex"`
	CCQueueAnsweredEpoch   int       `gorm:"column:cc_queue_answered_epoch"`
	CCQueueTerminatedEpoch int       `gorm:"column:cc_queue_terminated_epoch"`
	CCQueueJoinedEpoch     int       `gorm:"column:cc_queue_joined_epoch"`
	CCQueueCanceledEpoch   int       `gorm:"column:cc_queue_canceled_epoch"`
	AgentCount             int       `gorm:"column:agent_count"`
	ScreenRecording        string    `gorm:"column:screen_recording"`
	SerialNumber           string
}

// CDRAnswer :
type CDRAnswer struct {
	AnswerCall   int64
	NoAnswerCall int64
	LostCall     int64
	CCQueue      string `gorm:"column:cc_queue"`
}

// AgentCount :
type AgentCount struct {
	CallCenterQueueUUID string
	Count               int64
}

// GetQueueDetails :
func GetQueueDetails(ctx context.Context, date time.Time) ([]map[string]interface{}, error) {
	dtime1 := date.Add(24 * time.Hour)
	qs := []Queue{}

	dbConn := db.GetSQLDB(ctx, config.Get().FusionDB.DBName)

	if err := dbConn.Table(consts.QueueTableName).Find(&qs).Error; err != nil {
		return nil, errors.NewByError(err)
	}

	queueInfo := make([]map[string]interface{}, 0)

	// var joinResult []struct {
	// 	CallCenterQueueUUID string `gorm:"column:call_center_queue_uuid"`
	// 	AnsweredCount       int    `gorm:"column:answered_count"`
	// }

	// if err := dbConn.Table(queueTableName).
	// 	Select("v_call_center_queues.call_center_queue_uuid, COUNT(cdr.cc_cause = 'answered') as answered_count").
	// 	Joins("LEFT JOIN cdr ON v_call_center_queues.call_center_queue_uuid = cdr.cc_queue").
	// 	Group("v_call_center_queues.call_center_queue_uuid").
	// 	Scan(&joinResult).Error; err != nil {
	// 	return nil, nil, err
	// }

	queuesID := []string{}
	queuesUUID := []string{}

	for _, q := range qs {
		queuesID = append(queuesID, generateQueueID(q.QueueExtension))
		queuesUUID = append(queuesUUID, q.CallCenterQueueUUID)

	}

	tmp := []CDRAnswer{}
	agentNumber := []AgentCount{}
	var err1, err2 error
	wg := sync.WaitGroup{}
	wg.Add(2)
	go func() {
		dbConn := db.GetSQLDB(ctx, config.Get().FreeSwitchDB.DBName)
		q := dbConn.Table(consts.CDRTableName).Where("start_stamp >= ? AND start_stamp < ? AND cc_queue in (?) ", date, dtime1, queuesID)
		err1 = q.Select("cc_queue,COUNT(CASE WHEN cc_cause = 'answered' THEN 1 END) AS answer_call,COUNT(CASE WHEN hangup_cause = 'NO_ANSWER' THEN 1 END) AS no_answer_call,COUNT(CASE WHEN cc_cause = 'cancel' THEN 1 END) AS lost_call").
			Group("cc_queue").Find(&tmp).Error
		wg.Done()
	}()

	go func() {
		err2 = dbConn.Table(consts.TiierrTableName).Where("call_center_queue_uuid in (?)", queuesUUID).Select("count(*) as count , call_center_queue_uuid").Group("call_center_queue_uuid").Find(&agentNumber).Error
		wg.Done()
	}()

	wg.Wait()

	if err1 != nil {
		return nil, errors.NewByError(err1)
	}

	if err2 != nil {
		return nil, errors.NewByError(err2)
	}

	for _, q := range qs {
		c := findCDR(tmp, generateQueueID(q.QueueExtension))
		numberOfAgent := findAgentCount(agentNumber, q.CallCenterQueueUUID)
		quu := map[string]interface{}{
			"queue_uu_id":       q.CallCenterQueueUUID,
			"queue_id":          generateQueueID(q.QueueExtension),
			"queue_name":        q.QueueName,
			"queue_number":      q.QueueExtension,
			"strategy":          q.QueueStrategy,
			"number_of_agent":   numberOfAgent,
			"total_answered":    c.AnswerCall,
			"total_no_answered": c.NoAnswerCall,
			"total_lostcall":    c.LostCall,
			"total_call":        c.AnswerCall + c.LostCall + c.NoAnswerCall,
		}

		queueInfo = append(queueInfo, quu)
	}

	return queueInfo, nil
}

func findCDR(cdrs []CDRAnswer, queueID string) CDRAnswer {
	for _, c := range cdrs {
		if c.CCQueue == queueID {
			return c
		}
	}

	return CDRAnswer{}
}

func findAgentCount(queues []AgentCount, queueID string) int64 {
	for _, q := range queues {
		if q.CallCenterQueueUUID == queueID {
			return q.Count
		}
	}

	return 0
}

// GetMemberDetails :
func GetMemberDetails(ctx context.Context, queue string) ([]map[string]interface{}, error) {

	memberList, err := command.CMD2Dict(ctx, consts.QueueMemberListCMD, queue, "|", false)
	if err != nil {
		return nil, errors.NewByError(err)
	}
	tMember := len(memberList)
	var memberInfo []map[string]interface{}
	// agentList, err := cmd2dict(ctx, queueAgentListCMD, queue)
	// if err != nil {
	// 	return nil, err
	// }
	ett := 0
	for i := 0; i < tMember; i++ {
		if memberList[i]["state"] != "Waiting" && memberList[i]["state"] != "Trying" {
			continue
		}

		ett++
		memberCallerID := memberList[i]["cid_number"]
		epochJoined, _ := strconv.ParseInt(memberList[i]["joined_epoch"], 10, 64)
		waitingTimeDurationSec := time.Now().Unix() - epochJoined
		waitingTimeDuration := time.Duration(waitingTimeDurationSec) * time.Second
		waitingTimeDurationFormat := waitingTimeDuration.Truncate(time.Second).String()
		me := map[string]interface{}{
			"caller_ID_number":      memberCallerID,
			"waiting_time_duration": waitingTimeDurationFormat,
			"waiting_time_second":   waitingTimeDurationSec,
			"agent_extension":       "",
		}
		memberInfo = append(memberInfo, me)

	}

	return memberInfo, nil
}

func generateQueueID(extension string) string {
	return extension + "@" + config.Get().CallCenter.Context
}

func extractQueueNumber(queueID string) string {
	return strings.Split(queueID, "@")[0]
}

// QueueListFromFusion : return queue list from fusion pbx database
func QueueListFromFusion(ctx context.Context) ([]map[string]interface{}, error) {

	qs := []Queue{}

	dbConn := db.GetSQLDB(ctx, config.Get().FusionDB.DBName)

	if err := dbConn.Table(consts.QueueTableName).Find(&qs).Error; err != nil {
		return nil, errors.NewByError(err)
	}

	resp := make([]map[string]interface{}, 0)
	for _, q := range qs {
		resp = append(resp, map[string]interface{}{
			"queueUUID":      q.CallCenterQueueUUID,
			"queueName":      q.QueueName,
			"queueExtension": q.QueueExtension,
			"queueId":        generateQueueID(q.QueueExtension),
		})
	}

	return resp, nil
}
