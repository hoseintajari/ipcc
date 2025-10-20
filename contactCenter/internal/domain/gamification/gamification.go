package gamification

import (
	"company/ipcc/aecbase/db"
	"company/ipcc/aecbase/errors"
	"company/ipcc/contactCenter/config"
	"company/ipcc/contactCenter/internal/domain/consts"
	"context"
	"fmt"
	"sort"
	"strings"

	ptime "github.com/yaa110/go-persian-calendar"
)

// AHT : average handling time each agent
type AHT struct {
	AgentName string
	Extension string
	AVGTime   string
	Rank      int
}

// CallCount : call count per agent
type CallCount struct {
	AgentName  string
	Extension  string
	TotalCount int64
	Rank       int
}

// AgentPoll : avg agent poll
type AgentPoll struct {
	AgentName string
	Extension string
	AvgPoll   string
	Rank      int
}

type agentSum struct {
	CCAgent    string
	Sum        int64
	TotalCount int64
}

type agentPoll struct {
	CCAgent    string
	Sum        int64
	TotalCount int64
}

// avgHandlingTime : get users avg handle time and sort ascending
func avgHandlingTime(ctx context.Context) ([]AHT, error) {

	start := ptime.Now().FirstMonthDay().Time().Format("2006-01-02 15:04:05")
	end := ptime.Now().LastMonthDay().Time().Format("2006-01-02 15:04:05")

	ccCause := "answered"

	dbConn := db.GetSQLDB(ctx, config.Get().FreeSwitchDB.DBName).Table(consts.CDRTableName)

	var cdrs []agentSum

	err := dbConn.Where("answer_stamp >= ? AND end_stamp <= ? AND cc_cause = ? ", start, end, ccCause).Group("cc_agent").
		Select("sum(record_ms)/1000 as sum , cc_agent , count(uuid) as total_count").Find(&cdrs).Error
	if err != nil {
		return nil, errors.NewByError(err)
	}

	agentList, err := fusionAgentList(ctx, nil, "call_center_agent_uuid,agent_name,agent_contact")
	if err != nil {
		return nil, errors.NewByError(err)
	}

	agentListMap := make(map[string]fusionAgents)

	for _, a := range agentList {
		agentListMap[a.CallCenterAgentUUID] = a
	}

	sort.Slice(cdrs, func(i, j int) bool {
		tmp := float64(cdrs[i].Sum) / float64(cdrs[i].TotalCount)
		tmp2 := float64(cdrs[j].Sum) / float64(cdrs[j].TotalCount)
		return tmp < tmp2
	})

	resp := []AHT{}

	rank := 0
	prevAvg := -100.0
	for _, c := range cdrs {
		if c.TotalCount == 0 {
			continue
		}
		avg := float64(c.Sum) / float64(c.TotalCount)
		if c.TotalCount < 5 && avg < 0.01 { //ignore zero and less than 5 calls
			continue
		}
		if prevAvg != avg {
			rank++
			prevAvg = avg
		}
		extension := extractExtension(agentListMap[c.CCAgent].AgentContact)
		resp = append(resp, AHT{
			AgentName: agentListMap[c.CCAgent].AgentName,
			Extension: extension,
			AVGTime:   fmt.Sprintf("%.2f", avg),
			Rank:      rank,
		})
	}

	return resp, nil
}

// answeredCallCount : return call count per agent
func answeredCallCount(ctx context.Context) ([]CallCount, error) {

	start := ptime.Now().FirstMonthDay().Time().Format("2006-01-02 15:04:05")
	end := ptime.Now().LastMonthDay().Time().Format("2006-01-02 15:04:05")
	ccCause := "answered"

	dbConn := db.GetSQLDB(ctx, config.Get().FreeSwitchDB.DBName).Table(consts.CDRTableName)

	var cdrs []agentSum
	err := dbConn.Where("start_stamp >= ? AND end_stamp <= ? AND cc_cause = ? AND cc_agent is not null", start, end, ccCause).Group("cc_agent").
		Select("count(uuid) as sum , cc_agent").Order("sum desc").Find(&cdrs).Error
	if err != nil {
		return nil, errors.NewByError(err)
	}

	agentList, err := fusionAgentList(ctx, nil, "call_center_agent_uuid,agent_name,agent_contact")
	if err != nil {
		return nil, errors.NewByError(err)
	}

	agentListMap := make(map[string]fusionAgents)

	for _, a := range agentList {
		agentListMap[a.CallCenterAgentUUID] = a
	}

	resp := []CallCount{}
	prevCount := -100
	rank := 0
	for _, c := range cdrs {
		if c.Sum != int64(prevCount) {
			rank++
			prevCount = int(c.Sum)
		}
		extension := extractExtension(agentListMap[c.CCAgent].AgentContact)
		resp = append(resp, CallCount{
			AgentName:  agentListMap[c.CCAgent].AgentName,
			Extension:  extension,
			TotalCount: c.Sum,
			Rank:       rank,
		})
	}

	return resp, nil

}

func avgPollReceived(ctx context.Context) ([]AgentPoll, error) {

	start := ptime.Now().FirstMonthDay().Time().Format("2006-01-02 15:04:05")
	end := ptime.Now().LastMonthDay().Time().Format("2006-01-02 15:04:05")
	dbConn := db.GetSQLDB(ctx, config.Get().FreeSwitchDB.DBName).Table(consts.CDRTableName)

	var cdrs []agentPoll

	err := dbConn.Where("start_stamp >= ? AND end_stamp <= ? AND poll_received is not null AND cc_agent is not null", start, end).Group("cc_agent").
		Select("count(uuid) as total_count , sum(poll_received) as sum , cc_agent").Find(&cdrs).Error
	if err != nil {
		return nil, errors.NewByError(err)
	}
	sort.Slice(cdrs, func(i, j int) bool {
		tmp := float64(cdrs[i].Sum) / float64(cdrs[i].TotalCount)
		tmp2 := float64(cdrs[j].Sum) / float64(cdrs[j].TotalCount)
		return tmp > tmp2
	})
	agentList, err := fusionAgentList(ctx, nil, "call_center_agent_uuid,agent_name,agent_contact")
	if err != nil {
		return nil, errors.NewByError(err)
	}

	agentListMap := make(map[string]fusionAgents)

	for _, a := range agentList {
		agentListMap[a.CallCenterAgentUUID] = a
	}

	resp := []AgentPoll{}
	prevAvg := "-100.0"
	rank := 0
	for _, c := range cdrs {
		if c.TotalCount == 0 {
			continue
		}
		avg := fmt.Sprintf("%.2f", float64(c.Sum)/float64(c.TotalCount))
		extension := extractExtension(agentListMap[c.CCAgent].AgentContact)
		if avg != prevAvg {
			rank++
			prevAvg = avg
		}
		resp = append(resp, AgentPoll{
			AgentName: agentListMap[c.CCAgent].AgentName,
			Extension: extension,
			AvgPoll:   avg,
			Rank:      rank,
		})
	}

	return resp, nil
}

func extractExtension(contact string) string {
	extension := ""
	contacts := strings.Split(contact, "/")
	if len(contacts) > 1 {
		extension = strings.Split(contacts[len(contacts)-1], "@")[0]
	}

	return extension
}

// GetGamificationData : get gamification data
func GetGamificationData(ctx context.Context, extension string) (any, error) {
	resp := make(map[string]interface{})
	aht, err := ahtGamification(ctx, extension)
	if err != nil {
		return nil, errors.NewByError(err)
	}

	resp["averageHandingTime"] = aht
	acc, err := accGamification(ctx, extension)
	if err != nil {
		return nil, errors.NewByError(err)
	}
	resp["answeredCallCount"] = acc

	poll, err := agentPollGamification(ctx, extension)
	if err != nil {
		return nil, errors.NewByError(err)
	}
	resp["averagePoll"] = poll

	return resp, nil
}
