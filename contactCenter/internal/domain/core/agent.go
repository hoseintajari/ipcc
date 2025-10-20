package core

import (
	"company/ipcc/aecbase/db"
	"company/ipcc/aecbase/errors"
	"company/ipcc/aecbase/log"
	"company/ipcc/aecbase/web"
	"company/ipcc/contactCenter/config"
	"company/ipcc/contactCenter/internal/domain/command"
	"company/ipcc/contactCenter/internal/domain/consts"
	"company/ipcc/contactCenter/internal/domain/extension"
	"context"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

var (
	callCenterAgentTableName = "v_call_center_agents"
)

// AgentInfo :
type AgentInfo struct {
	Name                     string    `json:"name"`
	UUID                     string    `json:"uuid"`
	Extension                string    `json:"extension"`
	State                    string    `json:"state"`
	LostCall                 int64     `json:"lost_call"`
	InboundCall              int64     `json:"inbound_call"`
	OutboundCall             int64     `json:"outbound_call"`
	AnswerCall               int64     `json:"answer_call"`
	Status                   string    `json:"status"`
	LastStatusChangeDuration string    `json:"last_status_change_duration"`
	LastBridgeTime           string    `json:"last_bridge_time"`
	LastBridgeDuration       string    `json:"last_bridge_duration"`
	DateOfEnterToQueue       time.Time `json:"date_of_enter_to_queue"`
	ActiveCall               string    `json:"active_call"`
	SessionUUID              string    `json:"session_uuid"`
}

// Agent :
type Agent struct {
	CallCenterAgentUUID string
	AgentName           string
	AgentContact        string
}

// AgentDetails :
type AgentDetails struct {
	AgentInformation     []AgentInfo `json:"agent_information"`
	ActiveAndTotalAgents int         `json:"active_agents"`
}

// GetAgentDetail return agent of queue detail
func GetAgentDetail(ctx context.Context, queue string, p *web.Pagination) (*AgentDetails, error) {
	ctx = log.SetStartTimeToLoggerContext(ctx, time.Now())
	endTime := time.Now()

	wg := sync.WaitGroup{}
	wg.Add(5)
	var err1, err2, err3, err4, err5 error
	var memberList, agentList, tierList []map[string]string
	var lastCallerToAgents []CDR
	var resGroupList []struct {
		CCAgent       string
		OutboundCount int
		AnsweredCount int
		NoAnswerCount int
		MaxEnterStart string
		MaxExitStart  string
	}
	go func() {
		memberList, err1 = command.CMD2Dict(ctx, consts.QueueMemberListCMD, queue, "|", false)
		wg.Done()
	}()

	go func() {
		lastCallerToAgents, err2 = lastCallerToAgent(ctx)

		wg.Done()
	}()

	go func() {
		dbConn := db.GetSQLDB(ctx, config.Get().FreeSwitchDB.DBName)
		startTime := endTime.AddDate(0, 0, -1)
		err3 = dbConn.Table(consts.CDRTableName).
			Select("cc_agent, COUNT(*) AS outbound_count, "+
				"COUNT(CASE WHEN cc_cause = 'answered' THEN 1 END) AS answered_count, "+
				"COUNT(CASE WHEN hangup_cause = 'NO_ANSWER' AND cc_agent IS NOT NULL THEN 2 END) AS no_answer_count, "+
				"MAX(CASE WHEN cc_enex = 'enter' THEN start_stamp END) AS max_enter_start, "+
				"MAX(CASE WHEN cc_enex = 'exit' THEN start_stamp END) AS max_exit_start").
			Where("cc_queue = ? AND start_stamp >= ? AND start_stamp <= ?", queue, startTime, endTime).
			Group("cc_agent").
			Scan(&resGroupList).Error

		wg.Done()
	}()

	go func() {
		agentList, err4 = command.CMD2Dict(ctx, consts.QueueAgentListCMD, queue, "|", false)
		wg.Done()
	}()

	go func() {
		tierList, err5 = command.CMD2Dict(ctx, consts.TierListCMD, queue, "|", false)
		wg.Done()
	}()

	wg.Wait()

	if err1 != nil {
		return nil, errors.NewByError(err1)
	}

	if err2 != nil {
		return nil, errors.NewByError(err2)
	}

	if err3 != nil {
		return nil, errors.NewByError(err3)
	}

	if err4 != nil {
		return nil, errors.NewByError(err4)
	}

	if err5 != nil {
		return nil, errors.NewByError(err5)
	}

	lastC2A := make(map[string]string)
	lastBD := make(map[string]string)
	lastBDDatetime := make(map[string]string)

	for _, row := range lastCallerToAgents {
		lastC2A[row.CCAgent] = row.CallerIDNumber

		if row.CCQueueAnsweredEpoch != 0 && row.CCQueueTerminatedEpoch == 0 {
			ttime := int(row.EndStamp.Sub(time.Unix(int64(row.CCQueueAnsweredEpoch), 0)).Seconds())
			lastBD[row.CCAgent] = time.Unix(int64(ttime), 0).Format("15:04:05")
		} else if row.CCQueueAnsweredEpoch != 0 && row.CCQueueTerminatedEpoch != 0 {
			ttime := row.CCQueueTerminatedEpoch - row.CCQueueAnsweredEpoch
			lastBD[row.CCAgent] = time.Unix(int64(ttime), 0).Format("15:04:05")
		} else {
			ttime := row.Duration - row.WaitSec
			lastBD[row.CCAgent] = time.Unix(int64(ttime), 0).Format("15:04:05")
		}

		lastBDDatetime[row.CCAgent] = row.EndStamp.Format("2006-01-02 15:04:05")
	}

	agentUUIDs := []string{}

	for _, a := range agentList {
		if a["name"] == "" {
			continue
		}
		agentUUIDs = append(agentUUIDs, a["name"])
	}
	ag, err := GetAllAgentByUUID(ctx, agentUUIDs, "")
	if err != nil {
		return nil, errors.NewByError(err)
	}

	activeAgents := 0
	resp := []AgentInfo{}
	for i := 0; i < len(agentList); i++ {
		member := getMemberByAgent(memberList, agentList[i]["name"])

		cidNumber := ""
		sessionUUID := ""
		if member["serving_agent"] == agentList[i]["name"] {
			cidNumber = member["cid_number"]
			sessionUUID = member["session_uuid"]
		}

		if agentList[i]["status"] == "Available" {
			activeAgents++
		}
		contact := agentList[i]["contact"]
		extention := ""
		contacts := strings.Split(contact, "/")
		if len(contacts) > 1 {
			extention = strings.Split(contacts[len(contacts)-1], "@")[0]

		}

		// epochBridgeStart, err := strconv.Atoi(agentList[i]["last_bridge_start"])
		// if err != nil {
		// 	return nil, err
		// }
		// epochBridgeEnd, err := strconv.Atoi(agentList[i]["last_bridge_end"])
		// if err != nil {
		// 	return nil, err
		// }
		// time0 := time.Unix(int64(epochBridgeStart), 0).Local()
		// time1 := time.Unix(int64(epochBridgeEnd), 0).Local()
		// if cidNumber != "" {
		// 	time1 = time.Now()
		// } else {
		// 	lastCaller, _ := getLastCaller(ctx, queue, agentList[i]["name"])
		// 	if lastCaller != "" {
		// 		cidNumber = lastCaller
		// 	}
		// }
		// deltatime0 := time1.Sub(time0).String()
		// dtime1 := time.Now()
		// dtime0 := time.Date(dtime1.Year(), dtime1.Month(), dtime1.Day(), 0, 0, 0, 0, time.UTC)
		// deltatime := dtime1.Sub(dtime0).String()
		// wg := sync.WaitGroup{}

		// wg.Add(4)
		// var lostCall, inboundCall, outboundCall, ans int64
		// go func() { lostCall, _ = getCallCount(ctx, queue, agentList[i]["name"], "NO_ANSWER", dtime0, dtime1) }()
		// go func() { inboundCall, _ = getOutboundCount(ctx, extention, dtime0, dtime1) }()
		// go func() {
		// 	outboundCall, _ = getCallCount(ctx, queue, agentList[i]["name"], "NORMAL_CLEARING", dtime0, dtime1)
		// }()
		// go func() { ans, _ = getCallCount(ctx, queue, agentList[i]["name"], "NORMAL_CLEARING", dtime0, dtime1) }()

		// wg.Wait()

		activeCaller := ""
		bridgeEpoch := 0
		lastBridgeDuration := ""
		lastBridgeDateTime := ""
		if len(member) > 0 {
			activeCaller = member["cid_number"]
			sessionUUID = member["session_uuid"]
			bridgeEpoch, _ = strconv.Atoi(member["bridge_epoch"])
		}

		if activeCaller == "" {
			if _, ok := lastC2A[agentList[i]["name"]]; ok {
				activeCaller = lastC2A[agentList[i]["name"]]
				lastBridgeDateTime = lastBDDatetime[agentList[i]["name"]]
				lastBridgeDuration = lastBD[agentList[i]["name"]]
			}
		} else {
			endTimeEpoch := endTime.Unix()
			lastBridgeDurationSec := int(endTimeEpoch) - bridgeEpoch
			lastBridgeDuration = (time.Duration(lastBridgeDurationSec) * time.Second).String()
			lastBridgeDateTime = fmt.Sprint(time.Unix(int64(bridgeEpoch), 0))

		}

		var outboundCall int
		var answerCall int
		var noAnswerCall int
		var dateOfEnter2Queue time.Time
		var presenceTimeDuration string
		for _, r := range resGroupList {
			if r.CCAgent == agentList[i]["name"] {
				noAnswerCall = int(r.NoAnswerCount)
				answerCall = int(r.AnsweredCount)
				outboundCall = int(r.OutboundCount)
				tmp, err := time.Parse("2006-01-02 15:04:05", r.MaxEnterStart)
				if err == nil {
					presenceTimeDuration = endTime.Sub(tmp).String()
					dateOfEnter2Queue = tmp
				}
			}
		}
		tier := findTier(tierList, agentList[i]["name"])
		status := getAgentCurrentStatus(ctx, extention)
		ag := AgentInfo{
			UUID:                     agentList[i]["name"],
			Extension:                extention,
			State:                    tier["state"],
			LostCall:                 int64(noAnswerCall),
			InboundCall:              int64(answerCall),
			OutboundCall:             int64(outboundCall),
			AnswerCall:               int64(answerCall),
			Status:                   status,
			LastStatusChangeDuration: presenceTimeDuration,
			LastBridgeDuration:       lastBridgeDuration,
			DateOfEnterToQueue:       dateOfEnter2Queue,
			ActiveCall:               cidNumber,
			SessionUUID:              sessionUUID,
			LastBridgeTime:           lastBridgeDateTime,
			Name:                     getAgentNameByUUID(agentList[i]["name"], ag),
		}
		resp = append(resp, ag)
	}

	tagents := len(resp)
	if tagents == 0 {
		return nil, nil
	}
	p.TotalCount = int64(tagents)
	startIndex := (p.Page - 1) * p.PageSize
	if startIndex >= tagents {
		return nil, errors.NewErrorf("Invalid page number")
	}
	endIndex := startIndex + p.PageSize
	if endIndex > tagents {
		endIndex = tagents
	}

	agentInfoPerPage := resp[startIndex:endIndex]

	agentDetails := &AgentDetails{
		AgentInformation:     agentInfoPerPage,
		ActiveAndTotalAgents: activeAgents,
	}

	return agentDetails, nil

}

func findTier(tiers []map[string]string, uuid string) map[string]string {

	for _, t := range tiers {
		if t["agent"] == uuid {
			return t
		}
	}

	return map[string]string{}
}

func getLastCaller(ctx context.Context, queue, uuid string) (string, error) {
	var lastCaller string
	err := db.GetSQLDB(ctx, config.Get().FreeSwitchDB.DBName).Table(consts.CDRTableName).Where("cc_queue = ? AND cc_agent = ? ", queue, (uuid)).Order("cc_start_time desc").Order("end_stamp DESC").Select("caller_id_number").Scan(&lastCaller).Error
	if err != nil {
		return "", errors.NewByError(err)
	}
	return lastCaller, nil
}

func convertToUnicode(name string) string {
	runeName, _ := utf8.DecodeRuneInString(name)
	unicodeName := fmt.Sprintf("%U", runeName)
	return unicodeName
}

func getCallCount(ctx context.Context, queue, uuid, filter string, start, end time.Time) (int64, error) {
	var count int64
	err := db.GetSQLDB(ctx, config.Get().FreeSwitchDB.DBName).Table(consts.CDRTableName).Where("cc_queue = ? AND cc_agent = ? AND start_stamp >= ?  AND start_stamp <= ?  AND hangup_cause = ? ", queue, (uuid), start, end, filter).Count(&count).Error
	if err != nil {
		return 0, errors.NewByError(err)
	}
	return count, nil
}

func getOutboundCount(ctx context.Context, extension string, start, end time.Time) (int64, error) {
	var count int64
	err := db.GetSQLDB(ctx, config.Get().FreeSwitchDB.DBName).Table(consts.CDRTableName).Where("caller_id_number = ? AND start_stamp >= ?  AND start_stamp <= ? ", extension, start, end).Count(&count).Error
	if err != nil {
		return 0, errors.NewByError(err)
	}
	return count, nil
}

// GetAllAgentByUUID :
func GetAllAgentByUUID(ctx context.Context, uuid []string, selectStr string) ([]Agent, error) {
	q := db.GetSQLDB(ctx, config.Get().FusionDB.DBName).Table(callCenterAgentTableName)
	if len(uuid) > 0 {
		q = q.Where("call_center_agent_uuid in (?) ", uuid)
	}
	agents := []Agent{}
	if selectStr != "" {
		q = q.Select(selectStr)
	}
	err := q.Find(&agents).Error
	if err != nil {
		return nil, errors.NewByError(err)
	}
	return agents, nil
}

func getAgentNameByUUID(uuid string, agents []Agent) string {
	for _, a := range agents {
		if a.CallCenterAgentUUID == uuid {
			return a.AgentName
		}
	}
	return ""
}

func getAgentContactByUUID(uuid string, agents []Agent) string {
	for _, a := range agents {
		if a.CallCenterAgentUUID == uuid {
			return a.AgentContact
		}
	}
	return ""
}

func lastCallerToAgent(ctx context.Context) ([]CDR, error) {
	db := db.GetSQLDB(ctx, config.Get().FreeSwitchDB.DBName)

	subquery := db.Table(consts.CDRTableName).
		Select("cc_agent, MAX(end_stamp) AS last_bridge_agent_date").
		Where("cc_cause = ?", "answered").
		Group("cc_agent")

	resp := []CDR{}
	err := db.Table(consts.CDRTableName).
		Joins("JOIN (?) AS last_calls ON "+consts.CDRTableName+".cc_agent = last_calls.cc_agent AND "+consts.CDRTableName+".end_stamp = last_calls.last_bridge_agent_date", subquery).
		Find(&resp).Error
	if err != nil {
		return nil, errors.NewByError(err)
	}

	return resp, nil
}

func getMemberByAgent(members []map[string]string, agentUUID string) map[string]string {
	for _, m := range members {
		if m["serving_agent"] == agentUUID {
			return m
		}
	}

	return nil
}

func getAgentCurrentStatus(ctx context.Context, extensionNumber string) string {
	historyDB, err := db.GETRedisDB("agent-history")
	if err != nil {
		return extension.UserOfflineStatus
	}

	key := extension.CurrentStatusKey(extensionNumber)

	status := historyDB.Client.Get(ctx, key).Val()
	if status != "" {
		return status
	}

	return extension.UserOfflineStatus
}
