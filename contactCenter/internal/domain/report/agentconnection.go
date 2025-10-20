package report

import (
	"bytes"
	"company/ipcc/aecbase/db"
	"company/ipcc/aecbase/errors"
	"company/ipcc/aecbase/shared"
	"company/ipcc/aecbase/translate"
	"company/ipcc/aecbase/validator"
	"company/ipcc/aecbase/web"
	"company/ipcc/contactCenter/config"
	"company/ipcc/contactCenter/internal/domain/agent"
	calldata "company/ipcc/contactCenter/internal/domain/callData"
	"company/ipcc/contactCenter/internal/domain/consts"
	"company/ipcc/contactCenter/internal/domain/extension"
	"company/ipcc/contactCenter/internal/integration/grpc/client"
	"company/ipcc/contactCenter/internal/integration/grpc/pb"
	"context"
	"encoding/csv"
	"encoding/json"
	"strconv"
	"sync"
	"time"

	ptime "github.com/yaa110/go-persian-calendar"
)

type AgentConnection struct {
	Start           string `json:"start"`
	End             string `json:"end"`
	UserID          string `json:"userId"`
	FileName        string `json:"fileName"`
	ExtensionNumber string `json:"-"`
	AgentUUID       string `json:"-"`
}

type AgentConnectionDaily struct {
	Start           string `json:"start"`
	End             string `json:"end"`
	UserID          string `json:"userId"`
	FileName        string `json:"fileName"`
	ExtensionNumber string `json:"-"`
	AgentUUID       string `json:"-"`
}

type AgentConnectionCDR struct {
	TalkDuration            float64
	AvgTalkDuration         float64
	OccupancyDuration       float64
	OccupancyRate           string
	ACWDuration             float64
	CallAnsweredCount       float64
	ACWCount                float64
	OutboundCount           float64
	AgentDirectionExtension string
}

type AgentConnectionCDRDaily struct {
	TalkDuration            float64
	AvgTalkDuration         float64
	OccupancyDuration       float64
	OccupancyRate           string
	ACWDuration             float64
	CallAnsweredCount       float64
	ACWCount                float64
	OutboundCount           float64
	AgentDirectionExtension string
	Date                    string
}

type AgentConnectionReport struct {
	AgentConnectionCDR
	Extension             string
	StaffDuration         int
	BusyDuration          int
	LeaveDuration         int
	WorkTime              int
	BusyCount             int
	LeaveCount            int
	HoldCount             int
	ThreePartyCount       int
	InternalTransferCount int
	TransferOutCount      int
	AutoOutboundCount     int
	Supervisor            string
	Fullname              string `json:"fullName"`
}

type AgentConnectionReportDaily struct {
	AgentConnectionCDRDaily
	Extension             string
	StaffDuration         int
	BusyDuration          int
	LeaveDuration         int
	WorkTime              int
	BusyCount             int
	LeaveCount            int
	HoldCount             int
	ThreePartyCount       int
	InternalTransferCount int
	TransferOutCount      int
	AutoOutboundCount     int
	Supervisor            string
	Fullname              string `json:"fullName"`
}

// Validate : validate wait time in date
func (f *AgentConnection) Validate(ctx context.Context) error {
	if err := validator.ValidateStruct(f); err != nil {
		return err
	}

	_, err := time.ParseInLocation("2006-01-02 15:04", f.Start, time.Local)
	if err != nil {
		return errors.NewByError(err)
	}
	end, err := time.ParseInLocation("2006-01-02 15:04", f.End, time.Local)
	if err != nil {
		return errors.NewByError(err)
	}
	f.End = end.Add(1 * time.Minute).Format("2006-01-02 15:04")

	return nil
}

// FromMap : convert filter map to struct
func (f *AgentConnection) FromMap(ctx context.Context, filterMap map[string]interface{}, fileName string) error {
	b, err := json.Marshal(filterMap)
	if err != nil {
		return errors.NewByError(err)
	}

	if err := json.Unmarshal(b, f); err != nil {
		return errors.NewByError(err)
	}

	f.FileName = fileName
	return nil

}

// Validate : validate wait time in date
func (f *AgentConnectionDaily) Validate(ctx context.Context) error {
	if err := validator.ValidateStruct(f); err != nil {
		return errors.NewByError(err)
	}

	_, err := time.ParseInLocation("2006-01-02 15:04", f.Start, time.Local)
	if err != nil {
		return errors.NewByError(err)
	}

	end, err := time.ParseInLocation("2006-01-02 15:04", f.End, time.Local)
	if err != nil {
		return errors.NewByError(err)
	}
	f.End = end.Add(1 * time.Minute).Format("2006-01-02 15:04")

	return nil
}

// FromMap : convert filter map to struct
func (f *AgentConnectionDaily) FromMap(ctx context.Context, filterMap map[string]interface{}, fileName string) error {
	b, err := json.Marshal(filterMap)
	if err != nil {
		return errors.NewByError(err)
	}

	if err := json.Unmarshal(b, f); err != nil {
		return errors.NewByError(err)
	}

	f.FileName = fileName
	return nil

}

func (f *AgentConnection) GenerateReport(ctx context.Context, p *web.Pagination) (any, *bytes.Buffer, string, error) {
	f.setAgentID(ctx)
	wg := sync.WaitGroup{}
	wg.Add(3)
	var err1, err2, err3, err4 error
	var callDatas []calldata.AgentConnectionReport
	var users []*pb.User
	var agentConnCDR []AgentConnectionCDR
	var userStatus []extension.AgentConnection

	if f.FileName != "" {
		p.Limit = 0
		p.Offset = 0
	}
	users, err1 = getAllUser(ctx, f.UserID, p)
	if err1 != nil {
		return nil, nil, "", err1
	}

	if len(users) == 0 {
		return []AgentConnectionReport{}, nil, "", nil
	}

	userExtension := []string{}
	if f.FileName == "" {
		for _, u := range users {
			userExtension = append(userExtension, u.Extension)
		}
	}

	go func() {
		callDatas, err2 = f.getUserCallData(ctx, userExtension)
		wg.Done()
	}()

	go func() {
		userStatus, err3 = f.getUserStatus(ctx, userExtension)
		wg.Done()
	}()

	go func() {
		agentConnCDR, err4 = f.getAgentConnectionFromCDR(ctx, userExtension)
		wg.Done()
	}()

	wg.Wait()

	if err2 != nil {
		return nil, nil, "", errors.NewErrorf("error geting call data for report %s", err2.Error())
	}

	if err3 != nil {
		return nil, nil, "", errors.NewErrorf("error geting user status for report %s", err3.Error())
	}

	if err4 != nil {
		return nil, nil, "", errors.NewErrorf("error geting agent CDR for report %s", err4.Error())
	}

	resp := mergeAgentConnectionReport(users, userStatus, agentConnCDR, callDatas)

	if f.FileName != "" {
		buff, err := writeToCSV(ctx, resp)
		return nil, buff, "csv", err
	}
	return resp, nil, "", nil

}

func (f *AgentConnection) getAgentConnectionFromCDR(ctx context.Context, extensions []string) ([]AgentConnectionCDR, error) {
	dbConn := db.GetSQLDB(ctx, config.Get().FreeSwitchDB.DBName)
	agentConns := []AgentConnectionCDR{}
	dbConn = dbConn.Table(consts.CDRTableName).Select(
		`agent_direction_extension,
		sum(record_ms/1000) as talk_duration,
		avg(record_ms)/1000 avg_talk_duration ,
		COUNT(CASE WHEN direction = 'outbound' THEN 1 END) AS outbound_count,
		COUNT(CASE WHEN  cc_cause = 'answered' THEN 1 END) AS call_answered_count,
		SUM(EXTRACT(EPOCH FROM end_stamp) - EXTRACT(EPOCH FROM start_stamp)) AS occupancy_duration,
		SUM(EXTRACT(EPOCH FROM end_stamp) - EXTRACT(EPOCH FROM start_stamp) - (record_ms/1000)) AS acw_duration,
		COUNT(CASE WHEN (EXTRACT(EPOCH FROM end_stamp) - EXTRACT(EPOCH FROM start_stamp) - (record_ms/1000)) > 0 THEN 1 END) AS acw_count
		`)

	if f.End != "" {
		dbConn = dbConn.Where("start_stamp <= ? ", f.End)
	}
	if f.Start != "" {
		dbConn = dbConn.Where("start_stamp >= ?", f.Start)
	}
	if len(extensions) > 0 {
		dbConn = dbConn.Where("agent_direction_extension in ? ", extensions)
	}

	dbConn = dbConn.Where("agent_direction_extension != ?", "")

	dbConn = dbConn.Group("agent_direction_extension")

	err := dbConn.Find(&agentConns).Error
	if err != nil {
		return nil, errors.NewByError(err)
	}

	return agentConns, nil
}

func (f *AgentConnection) setAgentID(ctx context.Context) {
	if f.UserID == "" {
		return
	}

	ag := new(agent.Agent)

	if err := ag.GetByUserID(ctx, f.UserID); err != nil {
		return
	}

	f.AgentUUID = ag.UUID
	f.ExtensionNumber = ag.Extension()

	return
}

func (f *AgentConnectionDaily) setAgentID(ctx context.Context) {
	if f.UserID == "" {
		return
	}

	ag := new(agent.Agent)

	if err := ag.GetByUserID(ctx, f.UserID); err != nil {
		return
	}

	f.AgentUUID = ag.UUID
	f.ExtensionNumber = ag.Extension()

	return
}

func (f *AgentConnection) getUserCallData(ctx context.Context, extensions []string) ([]calldata.AgentConnectionReport, error) {
	start, err := time.ParseInLocation("2006-01-02 15:04", f.Start, time.Local)
	if err != nil {
		start = time.Now().AddDate(0, -1, 0)
	}
	end, err := time.ParseInLocation("2006-01-02 15:04", f.End, time.Local)
	if err != nil {
		end = time.Now()
	}

	return calldata.AgentCallDataReport(ctx, start, end, extensions)
}

func (f *AgentConnectionDaily) getUserCallDataDaily(ctx context.Context, extensions []string) ([]calldata.AgentConnectionReportDaily, error) {
	start, err := time.ParseInLocation("2006-01-02 15:04", f.Start, time.Local)
	if err != nil {
		start = time.Now().AddDate(0, -1, 0)
	}
	end, err := time.ParseInLocation("2006-01-02 15:04", f.End, time.Local)
	if err != nil {
		end = time.Now()
	}

	return calldata.AgentCallDataReportDaily(ctx, start, end, extensions)
}

func getAllUser(ctx context.Context, userID string, p *web.Pagination) ([]*pb.User, error) {
	limit, offset := 0, 0
	if p != nil {
		limit = p.Limit
		offset = p.Offset
	}
	resp, err := client.GetAllUser(ctx, userID, true, int64(limit), int64(offset))
	if err != nil {
		return nil, errors.NewByError(err)
	}
	if p != nil {
		p.TotalCount = resp.TotalCount
	}

	return resp.Users, nil
}

func (f *AgentConnection) getUserStatus(ctx context.Context, extensions []string) ([]extension.AgentConnection, error) {
	start, err := time.ParseInLocation("2006-01-02 15:04", f.Start, time.Local)
	if err != nil {
		start = time.Now().AddDate(0, -1, 0)
	}
	end, err := time.ParseInLocation("2006-01-02 15:04", f.End, time.Local)
	if err != nil {
		end = time.Now()
	}

	return extension.AgentConnectionReport(ctx, start, end, extensions)
}

func (f *AgentConnectionDaily) getUserStatusDaily(ctx context.Context, extensions []string, p *web.Pagination) (map[string]extension.AgentConnectionDailyReport, error) {
	start, err := time.ParseInLocation("2006-01-02 15:04", f.Start, time.Local)
	if err != nil {
		start = time.Now().AddDate(0, -1, 0)
	}
	end, err := time.ParseInLocation("2006-01-02 15:04", f.End, time.Local)
	if err != nil {
		end = time.Now()
	}

	return extension.AgentConnectionReportDaily(ctx, start, end, extensions, p)
}

func mergeAgentConnectionReport(users []*pb.User, userStatus []extension.AgentConnection, agentConnCDR []AgentConnectionCDR, callDatas []calldata.AgentConnectionReport) []AgentConnectionReport {
	resp := []AgentConnectionReport{}
	for i := 0; i < len(users); i++ {
		tmp := AgentConnectionReport{}
		tmp.AgentDirectionExtension = users[i].Extension
		tmp.Fullname = users[i].Fullname
		tmp.Supervisor = users[i].SupervisorFullname
		tmp.Extension = users[i].Extension
		cdr, ok := findAgentConnCDR(tmp.AgentDirectionExtension, agentConnCDR)
		if ok {
			tmp.ACWCount = cdr.ACWCount
			tmp.ACWDuration = cdr.ACWDuration
			tmp.TalkDuration = cdr.TalkDuration
			tmp.AvgTalkDuration = cdr.AvgTalkDuration
			tmp.OccupancyDuration = cdr.OccupancyDuration
			tmp.OutboundCount = cdr.OutboundCount
			tmp.CallAnsweredCount = cdr.CallAnsweredCount
		}
		statuses := findUserStatus(tmp.AgentDirectionExtension, userStatus)
		for j := 0; j < len(statuses); j++ {
			if statuses[j].Type == extension.BusyType {
				tmp.BusyCount = statuses[j].TotalCount
				tmp.BusyDuration = int(statuses[j].Duration)
			}
			if statuses[j].Type == extension.LeaveType {
				tmp.LeaveCount = statuses[j].TotalCount
				tmp.LeaveDuration = int(statuses[j].Duration)
			}

			if statuses[j].Type == extension.StaffType {
				tmp.StaffDuration = int(statuses[j].Duration)
			}
		}
		tmp.WorkTime = tmp.StaffDuration - tmp.LeaveDuration - tmp.BusyDuration
		if tmp.WorkTime < 0 {
			tmp.WorkTime = 0
		}
		if tmp.WorkTime > 0 {
			tmp.OccupancyRate = strconv.FormatFloat(tmp.OccupancyDuration/float64(tmp.WorkTime), 'f', 2, 64) + "%"
		} else {
			tmp.OccupancyRate = "0.00%"
		}

		data := findCallData(tmp.AgentDirectionExtension, callDatas)

		for j := 0; j < len(data); j++ {
			if data[j].Type == string(calldata.Listening) || data[j].Type == string(calldata.Conference) || data[j].Type == string(calldata.Guidance) {
				tmp.ThreePartyCount = data[j].TotalCount
			}
			if data[j].Type == string(calldata.TransferToInternalCall) {
				tmp.InternalTransferCount = data[j].TotalCount
			}
			if data[j].Type == string(calldata.TransferToOut) {
				tmp.TransferOutCount = data[j].TotalCount
			}
			if data[j].Type == string(calldata.HoldCall) {
				tmp.HoldCount = data[j].TotalCount
			}
			if data[j].Type == string(calldata.TransferToAuto) {
				tmp.AutoOutboundCount = data[j].TotalCount
			}

		}

		resp = append(resp, tmp)
	}

	return resp
}

func findAgentConnCDR(extension string, cdrs []AgentConnectionCDR) (*AgentConnectionCDR, bool) {
	for i := 0; i < len(cdrs); i++ {
		if cdrs[i].AgentDirectionExtension == extension {
			return &cdrs[i], true
		}
	}

	return nil, false
}

func findUserStatus(extensionNumber string, userStatuses []extension.AgentConnection) []extension.AgentConnection {
	resp := []extension.AgentConnection{}
	for i := 0; i < len(userStatuses); i++ {
		if userStatuses[i].Extension == extensionNumber {
			resp = append(resp, userStatuses[i])
		}
	}

	return resp
}

func findCallData(extension string, data []calldata.AgentConnectionReport) []calldata.AgentConnectionReport {
	resp := []calldata.AgentConnectionReport{}
	for i := 0; i < len(data); i++ {
		if extension == data[i].Extension {
			resp = append(resp, data[i])
		}
	}

	return resp
}

func findUserStatusByDate(extensionNumber, date string, userStatuses []extension.AgentConnectionDaily) []extension.AgentConnectionDaily {
	resp := []extension.AgentConnectionDaily{}
	for i := 0; i < len(userStatuses); i++ {
		if userStatuses[i].Extension == extensionNumber && userStatuses[i].Date == date {
			resp = append(resp, userStatuses[i])
		}
	}

	return resp
}

func findCallDataByDate(extension, date string, data []calldata.AgentConnectionReportDaily) []calldata.AgentConnectionReportDaily {
	resp := []calldata.AgentConnectionReportDaily{}
	for i := 0; i < len(data); i++ {
		if extension == data[i].Extension && data[i].Date == date {
			resp = append(resp, data[i])
		}
	}

	return resp
}

func findAgentConnCDRDaily(extension, date string, agentConnCDR []AgentConnectionCDRDaily) AgentConnectionCDRDaily {
	for i := 0; i < len(agentConnCDR); i++ {
		if extension == agentConnCDR[i].AgentDirectionExtension && agentConnCDR[i].Date == date {
			return agentConnCDR[i]
		}
	}

	return AgentConnectionCDRDaily{}
}

func writeToCSV(ctx context.Context, data []AgentConnectionReport) (*bytes.Buffer, error) {
	buffer := bytes.NewBuffer(nil)
	buffer.Write([]byte{0xEF, 0xBB, 0xBF}) //for unicode utf-8
	csvWriter := csv.NewWriter(buffer)

	if len(data) < 1 {
		return buffer, nil
	}

	Keys := []string{"fullname", "extension", "supervisor", "talkDuration", "talkDurationToString", "avgTalkDuration", "avgTalkDurationToString", "OccupancyDuration", "OccupancyDurationToString", "OccupancyRate", "ACWDuration", "ACWDurationToString", "callAnsweredCount", "ACWCount", "outboundCount", "staffDuration", "staffDurationToString", "busyDurationAgent", "busyDurationAgentToString", "leaveDuration", "leaveDurationToString", "workTime", "workTimeToString", "busyCount", "leaveCount", "holdCount", "threePartyCount", "internalTransferCount", "transferOutCount", "autoOutboundCount"}
	keyTranslate := []string{}
	for _, key := range Keys {
		keyTranslate = append(keyTranslate, translate.Translate(ctx, key))
	}
	if err := csvWriter.Write(keyTranslate); err != nil {
		return buffer, errors.NewByError(err)
	}

	for i := 0; i < len(data); i++ {
		row := []string{}
		row = append(row, data[i].Fullname, data[i].Extension, data[i].Supervisor, strconv.FormatFloat(data[i].TalkDuration, 'f', 2, 64), shared.DurationToDate(data[i].TalkDuration), strconv.FormatFloat(data[i].AvgTalkDuration, 'f', 2, 64), shared.DurationToDate(data[i].AvgTalkDuration), strconv.FormatFloat(data[i].OccupancyDuration, 'f', 2, 64), shared.DurationToDate(data[i].OccupancyDuration), data[i].OccupancyRate, strconv.FormatFloat(data[i].ACWDuration, 'f', 2, 64), shared.DurationToDate(data[i].ACWDuration), strconv.FormatFloat(data[i].CallAnsweredCount, 'f', 2, 64), strconv.FormatFloat(data[i].ACWCount, 'f', 2, 64), strconv.FormatFloat(data[i].OutboundCount, 'f', 2, 64), strconv.Itoa(data[i].StaffDuration), shared.DurationToDate(float64(data[i].StaffDuration)), strconv.Itoa(data[i].BusyDuration), shared.DurationToDate(float64(data[i].BusyDuration)))
		row = append(row, strconv.Itoa(data[i].LeaveDuration), shared.DurationToDate(float64(data[i].LeaveDuration)), strconv.Itoa(data[i].WorkTime), shared.DurationToDate(float64(data[i].WorkTime)), strconv.Itoa(data[i].BusyCount), strconv.Itoa(data[i].LeaveCount), strconv.Itoa(data[i].HoldCount), strconv.Itoa(data[i].ThreePartyCount), strconv.Itoa(data[i].InternalTransferCount), strconv.Itoa(data[i].TransferOutCount), strconv.Itoa(data[i].AutoOutboundCount))
		csvWriter.Write(row)
	}

	csvWriter.Flush()

	return buffer, nil
}

func (f *AgentConnectionDaily) GenerateReport(ctx context.Context, p *web.Pagination) (any, *bytes.Buffer, string, error) {
	f.setAgentID(ctx)
	wg := sync.WaitGroup{}
	wg.Add(2)
	var err, err1, err2 error
	var callDatas []calldata.AgentConnectionReportDaily
	// var users []*pb.User
	var agentConnCDR []AgentConnectionCDRDaily
	var userStatus map[string]extension.AgentConnectionDailyReport
	userExtensions := []string{}
	if f.ExtensionNumber != "" {
		userExtensions = append(userExtensions, f.ExtensionNumber)
	}
	if f.FileName != "" {
		p.Limit = 0
		p.Offset = 0
	}

	userStatus, err = f.getUserStatusDaily(ctx, userExtensions, p)
	if err != nil {
		return nil, nil, "", errors.NewByError(err)
	}

	if len(userStatus) == 0 {
		return []AgentConnectionReportDaily{}, nil, "", nil
	}

	dates := []time.Time{}

	if f.FileName == "" && f.ExtensionNumber == "" {
		for _, u := range userStatus {
			// for _, v := range u {
			userExtensions = append(userExtensions, u.Extension)
			tmp, err := time.ParseInLocation("2006-01-02", u.Date, time.Local)
			if err == nil {
				dates = append(dates, tmp)
			}
			// }
		}
	}

	min, max := minMaxTimes(dates)
	f.Start = min.Format("2006-01-02 15:04")
	f.End = max.AddDate(0, 0, 1).Format("2006-01-02 15:04")

	go func() {
		callDatas, err2 = f.getUserCallDataDaily(ctx, userExtensions)
		wg.Done()
	}()

	go func() {
		agentConnCDR, err1 = f.getAgentConnectionFromCDRDaily(ctx, userExtensions, nil)
		wg.Done()
	}()

	// go func() {
	// 	users, err4 = getAllUser(ctx, f.UserID, nil)
	// 	wg.Done()
	// }()

	wg.Wait()

	if err2 != nil {
		return nil, nil, "", errors.NewErrorf("error getting call data for report %s", err2.Error())
	}

	if err1 != nil {
		return nil, nil, "", errors.NewErrorf("error getting user cdr for report %s", err1.Error())
	}

	// if err4 != nil {
	// 	return nil, nil, "", errors.NewErrorf("error getting agent CDR for report %s", err4.Error())
	// }

	resp := mergeAgentConnectionReportDaily(userStatus, agentConnCDR, callDatas)

	if f.FileName != "" {
		buff, err := writeToCSVAgentConnectionDaily(ctx, resp)
		return nil, buff, "csv", err
	}
	return resp, nil, "", nil
}

func (f *AgentConnectionDaily) getAgentConnectionFromCDRDaily(ctx context.Context, extensions []string, p *web.Pagination) ([]AgentConnectionCDRDaily, error) {
	dbConn := db.GetSQLDB(ctx, config.Get().FreeSwitchDB.DBName).Table(consts.CDRTableName)
	agentConns := []AgentConnectionCDRDaily{}

	if f.End != "" {
		dbConn = dbConn.Where("start_stamp <= ? ", f.End)
	}
	if f.Start != "" {
		dbConn = dbConn.Where("start_stamp >= ?", f.Start)
	}
	if len(extensions) > 0 {
		dbConn = dbConn.Where("agent_direction_extension in ? ", extensions)
	}

	dbConn = dbConn.Where("agent_direction_extension != ?", "")

	if f.FileName == "" && p != nil {
		err := dbConn.Select("count(distinct (agent_direction_extension,Date(start_stamp))) as total_count").Find(&p.TotalCount).Error
		if err != nil {
			return nil, err
		}
		dbConn = dbConn.Offset(p.Offset).Limit(p.Limit)

	}

	dbConn = dbConn.Group("agent_direction_extension,Date(start_stamp)")

	err := dbConn.Select(
		`agent_direction_extension,TO_CHAR(Date(start_stamp), 'YYYY-MM-DD') AS date,
		sum(record_ms/1000) as talk_duration,
		avg(record_ms)/1000 avg_talk_duration ,
		COUNT(CASE WHEN direction = 'outbound' THEN 1 END) AS outbound_count,
		COUNT(CASE WHEN  cc_cause = 'answered' THEN 1 END) AS call_answered_count,
		SUM(EXTRACT(EPOCH FROM end_stamp) - EXTRACT(EPOCH FROM start_stamp)) AS occupancy_duration,
		SUM(EXTRACT(EPOCH FROM end_stamp) - EXTRACT(EPOCH FROM start_stamp) - (record_ms/1000)) AS acw_duration,
		COUNT(CASE WHEN (EXTRACT(EPOCH FROM end_stamp) - EXTRACT(EPOCH FROM start_stamp) - (record_ms/1000)) > 0 THEN 1 END) AS acw_count
		`).Order("agent_direction_extension,date desc").Scan(&agentConns).Error

	return agentConns, err
}

func mergeAgentConnectionReportDaily(userStatus map[string]extension.AgentConnectionDailyReport, agentConnCDR []AgentConnectionCDRDaily, callDatas []calldata.AgentConnectionReportDaily) []AgentConnectionReportDaily {
	resp := []AgentConnectionReportDaily{}
	for _, status := range userStatus {
		tmp := AgentConnectionReportDaily{}
		tmp.Date = status.Date
		tmp.AgentDirectionExtension = status.Extension
		tmp.Fullname = status.FullName
		tmp.Supervisor = status.SupervisorName
		tmp.Extension = status.Extension
		tmp.LeaveCount = status.LeaveTotalCount
		tmp.LeaveDuration = int(status.LeaveDuration)
		tmp.BusyCount = status.BusyTotalCount
		tmp.BusyDuration = int(status.BusyDuration)
		tmp.StaffDuration = int(status.LoginDuration)

		tmp.WorkTime = tmp.StaffDuration - tmp.LeaveDuration - tmp.BusyDuration
		if tmp.WorkTime < 0 {
			tmp.WorkTime = 0
		}
		if tmp.WorkTime > 0 {
			tmp.OccupancyRate = strconv.FormatFloat(tmp.OccupancyDuration/float64(tmp.WorkTime), 'f', 2, 64) + "%"
		} else {
			tmp.OccupancyRate = "0%"
		}
		data := findCallDataByDate(tmp.AgentDirectionExtension, tmp.Date, callDatas)
		for j := 0; j < len(data); j++ {
			if data[j].Type == string(calldata.Listening) || data[j].Type == string(calldata.Conference) || data[j].Type == string(calldata.Guidance) {
				tmp.ThreePartyCount = data[j].TotalCount
			}
			if data[j].Type == string(calldata.TransferToInternalCall) {
				tmp.InternalTransferCount = data[j].TotalCount
			}
			if data[j].Type == string(calldata.TransferToOut) {
				tmp.TransferOutCount = data[j].TotalCount
			}
			if data[j].Type == string(calldata.HoldCall) {
				tmp.HoldCount = data[j].TotalCount
			}
			if data[j].Type == string(calldata.TransferToAuto) {
				tmp.AutoOutboundCount = data[j].TotalCount
			}

		}

		cdr := findAgentConnCDRDaily(tmp.AgentDirectionExtension, tmp.Date, agentConnCDR)
		tmp.ACWCount = cdr.ACWCount
		tmp.ACWDuration = cdr.ACWDuration
		tmp.TalkDuration = cdr.TalkDuration
		tmp.AvgTalkDuration = cdr.AvgTalkDuration
		tmp.OccupancyDuration = cdr.OccupancyDuration
		tmp.OutboundCount = cdr.OutboundCount
		tmp.CallAnsweredCount = cdr.CallAnsweredCount
		tmp.AgentDirectionExtension = cdr.AgentDirectionExtension
		resp = append(resp, tmp)

	}

	// for i := 0; i < len(agentConnCDR); i++ {
	// 	tmp := AgentConnectionReportDaily{}
	// 	tmp.ACWCount = agentConnCDR[i].ACWCount
	// 	tmp.ACWDuration = agentConnCDR[i].ACWDuration
	// 	tmp.TalkDuration = agentConnCDR[i].TalkDuration
	// 	tmp.AvgTalkDuration = agentConnCDR[i].AvgTalkDuration
	// 	tmp.OccupancyDuration = agentConnCDR[i].OccupancyDuration
	// 	tmp.OutboundCount = agentConnCDR[i].OutboundCount
	// 	tmp.CallAnsweredCount = agentConnCDR[i].CallAnsweredCount
	// 	tmp.AgentDirectionExtension = agentConnCDR[i].AgentDirectionExtension
	// 	tmp.Date = agentConnCDR[i].Date
	// 	u, ok := findUser(tmp.AgentDirectionExtension, users)
	// 	if ok {
	// 		tmp.AgentDirectionExtension = u.Extension
	// 		tmp.Fullname = u.Fullname
	// 		tmp.Supervisor = u.SupervisorFullname
	// 		tmp.Extension = u.Extension
	// 	}
	// 	statuses := findUserStatusByDate(tmp.AgentDirectionExtension, tmp.Date, userStatus)
	// 	for j := 0; j < len(statuses); j++ {
	// 		if statuses[j].Type == extension.BusyType {
	// 			tmp.BusyCount = statuses[j].TotalCount
	// 			tmp.BusyDuration = int(statuses[j].Duration)
	// 		}
	// 		if statuses[j].Type == extension.LeaveType {
	// 			tmp.LeaveCount = statuses[j].TotalCount
	// 			tmp.LeaveDuration = int(statuses[j].Duration)
	// 		}

	// 		if statuses[j].Type == extension.StaffType {
	// 			tmp.StaffDuration = statuses[j].TotalCount
	// 		}
	// 	}

	// 	tmp.WorkTime = tmp.StaffDuration - tmp.LeaveDuration - tmp.BusyDuration
	// 	if tmp.WorkTime < 0 {
	// 		tmp.WorkTime = 0
	// 	}
	// 	if tmp.WorkTime > 0 {
	// 		tmp.OccupancyRate = strconv.FormatFloat(tmp.OccupancyDuration/float64(tmp.WorkTime), 'f', 2, 64) + "%"
	// 	} else {
	// 		tmp.OccupancyRate = "0%"
	// 	}

	// 	data := findCallDataByDate(tmp.AgentDirectionExtension, tmp.Date, callDatas)

	// 	for j := 0; j < len(data); j++ {
	// 		if data[j].Type == string(calldata.Listening) || data[j].Type == string(calldata.Conference) || data[j].Type == string(calldata.Guidance) {
	// 			tmp.ThreePartyCount = data[j].TotalCount
	// 		}
	// 		if data[j].Type == string(calldata.TransferToInternalCall) {
	// 			tmp.InternalTransferCount = data[j].TotalCount
	// 		}
	// 		if data[j].Type == string(calldata.TransferToOut) {
	// 			tmp.TransferOutCount = data[j].TotalCount
	// 		}
	// 		if data[j].Type == string(calldata.HoldCall) {
	// 			tmp.HoldCount = data[j].TotalCount
	// 		}
	// 		if data[j].Type == string(calldata.TransferToAuto) {
	// 			tmp.AutoOutboundCount = data[j].TotalCount
	// 		}

	// 	}

	// 	resp = append(resp, tmp)
	// }

	return resp
}

func minMaxTimes(times []time.Time) (min time.Time, max time.Time) {
	if len(times) == 0 {
		return time.Time{}, time.Time{} // Return zero values if the slice is empty
	}
	min = times[0]
	max = times[0]

	for _, t := range times[1:] {
		if t.Before(min) {
			min = t
		}
		if t.After(max) {
			max = t
		}
	}

	return min, max
}

func writeToCSVAgentConnectionDaily(ctx context.Context, data []AgentConnectionReportDaily) (*bytes.Buffer, error) {
	buffer := bytes.NewBuffer(nil)
	buffer.Write([]byte{0xEF, 0xBB, 0xBF}) //for unicode utf-8
	csvWriter := csv.NewWriter(buffer)

	if len(data) < 1 {
		return buffer, nil
	}

	Keys := []string{"fullname", "date", "extension", "supervisor", "talkDuration", "talkDurationToString", "avgTalkDuration", "avgTalkDurationToString", "OccupancyDuration", "OccupancyDurationToString", "OccupancyRate", "ACWDuration", "ACWDurationToString", "callAnsweredCount", "ACWCount", "outboundCount", "staffDuration", "staffDurationToString", "busyDurationAgent", "busyDurationAgentToString", "leaveDuration", "leaveDurationToString", "workTime", "workTimeToString", "busyCount", "leaveCount", "holdCount", "threePartyCount", "internalTransferCount", "transferOutCount", "autoOutboundCount"}
	keyTranslate := []string{}
	for _, key := range Keys {
		keyTranslate = append(keyTranslate, translate.Translate(ctx, key))
	}
	if err := csvWriter.Write(keyTranslate); err != nil {
		return buffer, err
	}

	for i := 0; i < len(data); i++ {
		row := []string{}
		tmp, err := time.ParseInLocation("2006-01-02", data[i].Date, time.Local)
		date := ""
		if err == nil {
			date = ptime.New(tmp.Local()).Format("yyyy-MM-dd")
		}
		row = append(row, data[i].Fullname, date, data[i].Extension, data[i].Supervisor, strconv.FormatFloat(data[i].TalkDuration, 'f', 2, 64), shared.DurationToDate(data[i].TalkDuration), strconv.FormatFloat(data[i].AvgTalkDuration, 'f', 2, 64), shared.DurationToDate(data[i].AvgTalkDuration), strconv.FormatFloat(data[i].OccupancyDuration, 'f', 2, 64), shared.DurationToDate(data[i].OccupancyDuration), data[i].OccupancyRate, strconv.FormatFloat(data[i].ACWDuration, 'f', 2, 64), shared.DurationToDate(data[i].ACWDuration), strconv.FormatFloat(data[i].CallAnsweredCount, 'f', 2, 64), strconv.FormatFloat(data[i].ACWCount, 'f', 2, 64), strconv.FormatFloat(data[i].OutboundCount, 'f', 2, 64), strconv.Itoa(data[i].StaffDuration), shared.DurationToDate(float64(data[i].StaffDuration)), strconv.Itoa(data[i].BusyDuration), shared.DurationToDate(float64(data[i].BusyDuration)))
		row = append(row, strconv.Itoa(data[i].LeaveDuration), shared.DurationToDate(float64(data[i].LeaveDuration)), strconv.Itoa(data[i].WorkTime), shared.DurationToDate(float64(data[i].WorkTime)), strconv.Itoa(data[i].BusyCount), strconv.Itoa(data[i].LeaveCount), strconv.Itoa(data[i].HoldCount), strconv.Itoa(data[i].ThreePartyCount), strconv.Itoa(data[i].InternalTransferCount), strconv.Itoa(data[i].TransferOutCount), strconv.Itoa(data[i].AutoOutboundCount))
		csvWriter.Write(row)
	}

	csvWriter.Flush()

	return buffer, nil
}
