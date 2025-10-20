package agent

import (
	"bytes"
	"company/ipcc/aecbase/db"
	"company/ipcc/aecbase/errors"
	"company/ipcc/aecbase/jwt"
	"company/ipcc/aecbase/web"
	"company/ipcc/contactCenter/config"
	"company/ipcc/contactCenter/internal/domain/command"
	"company/ipcc/contactCenter/internal/domain/consts"
	freeswitchdomain "company/ipcc/contactCenter/internal/domain/freeswitchDomain"
	"context"
	"fmt"
	"mime/multipart"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/tealeg/xlsx"
)

// Agent represents an agent in the contact center.
type Agent struct {
	UUID                   string `gorm:"column:call_center_agent_uuid;primaryKey"`
	DomainUUID             string
	AgentName              string
	AgentCallTimeout       string
	AgentType              string
	AgentContact           string
	AgentStatus            string
	AgentNoAnswerDelayTime string
	AgentMaxNoAnswer       string
	AgentWrapUpTime        string
	AgentRejectDelayTime   string
	AgentBusyDelayTime     string
	AgentRecord            string
	InsertDate             time.Time
	UserID                 string
}
type AgentDailyState struct {
	CallerIDName      string
	DestinationNumber string
	CallDuration      int64
	AcwDuration       float64
	CallCount         int64 `gorm:"-"`
}

// Agents represents a list of agents.
type Agents []Agent

// Upsert inserts or updates the agent in the database.
func (a *Agent) Upsert(ctx context.Context) error {
	a.AgentCallTimeout = "30"
	a.AgentType = "callback"
	a.AgentContact = "user/" + a.AgentContact + "@" + config.Get().CallCenter.Context
	a.AgentStatus = "Available"
	a.AgentNoAnswerDelayTime = "30"
	a.AgentMaxNoAnswer = "100"
	a.AgentWrapUpTime = "10"
	a.AgentRejectDelayTime = "90"
	a.AgentBusyDelayTime = "90"
	a.AgentRecord = "true"
	uuidStr := a.UUID
	if uuidStr == "" {
		uuidStr = uuid.New().String()
	}
	if a.isDuplicate(ctx) {
		return errors.New(errors.AgentExist)
	}

	var err error
	a.DomainUUID, err = freeswitchdomain.DomainUUID(ctx)
	if err != nil {
		return errors.NewByError(err)
	}
	if err := a.saveInFreeSwitch(ctx, uuidStr, a.UUID != ""); err != nil {
		return errors.NewByError(err)
	}
	dbConn := db.GetSQLDB(ctx, config.Get().FusionDB.DBName).Table(consts.FusionAgentTableName)
	if a.UUID != "" {
		if err := dbConn.Where("call_center_agent_uuid = ?", a.UUID).Omit("insert_date").Save(a).Error; err != nil {
			return errors.NewByError(err)
		}
		return nil
	}
	a.InsertDate = time.Now()

	a.UUID = uuidStr
	if err := dbConn.Create(a).Error; err != nil {
		return errors.NewByError(err)
	}

	return nil
}

// List returns a list of agents.
func (as *Agents) List(ctx context.Context, p *web.Pagination, name string) error {
	dbConn := db.GetSQLDB(ctx, config.Get().FusionDB.DBName).Table(consts.FusionAgentTableName).
		Where("user_id is not null or user_id != ?", "")
	if name != "" {
		dbConn = dbConn.Where("agent_name ILIKE ?", "%"+name+"%")
	}
	if err := dbConn.Count(&p.TotalCount).Error; err != nil {
		return errors.NewByError(err)
	}

	err := dbConn.Offset(p.Offset).Limit(p.Limit).Order("insert_date desc").Find(as).Error
	if err != nil {
		return errors.NewByError(err)
	}

	for i := range *as {
		(*as)[i].AgentContact = extractExtension((*as)[i].AgentContact)
	}
	return nil
}

// GetByUUID returns an agent by UUID.
func (a *Agent) GetByUUID(ctx context.Context, uuid string) error {
	err := db.GetSQLDB(ctx, config.Get().FusionDB.DBName).Table(consts.FusionAgentTableName).Where("call_center_agent_uuid = ?", uuid).First(a).Error
	if err != nil {
		return errors.NewByError(err)
	}
	a.AgentContact = extractExtension(a.AgentContact)
	return nil
}

// GetByUserID returns an agent by userID.
func (a *Agent) GetByUserID(ctx context.Context, userID string) error {
	err := db.GetSQLDB(ctx, config.Get().FusionDB.DBName).Table(consts.FusionAgentTableName).Where("user_id = ?", userID).First(a).Error
	if err != nil {
		return errors.NewByError(err)
	}
	a.AgentContact = extractExtension(a.AgentContact)
	return nil
}

// DeleteByUUID deletes an agent by UUID.
func (a *Agent) DeleteByUUID(ctx context.Context) error {
	if err := a.removeFromFreeSwitch(ctx); err != nil {
		return errors.NewByError(err)
	}
	if err := db.GetSQLDB(ctx, config.Get().FusionDB.DBName).Table(consts.FusionAgentTableName).Where("call_center_agent_uuid = ?", a.UUID).Delete(a).Error; err != nil {
		return errors.NewByError(err)
	}

	return nil
}

func extractExtension(contact string) string {
	contact = strings.TrimPrefix(contact, "user/")
	contact = strings.TrimSuffix(contact, "@"+config.Get().CallCenter.Context)
	return contact
}

func (a *Agent) Extension() string {
	contact := strings.TrimPrefix(a.AgentContact, "user/")
	contact = strings.TrimSuffix(contact, "@"+config.Get().CallCenter.Context)
	return contact
}

func (a *Agent) isDuplicate(ctx context.Context) bool {
	dbConn := db.GetSQLDB(ctx, config.Get().FusionDB.DBName).Table(consts.FusionAgentTableName)
	dbConn = dbConn.Where("agent_contact = ? OR user_id = ?", a.AgentContact, a.UserID)

	if a.UUID != "" {
		dbConn = dbConn.Where("call_center_agent_uuid != ?", a.UUID)
	}
	var count int64
	err := dbConn.Count(&count).Error
	if err != nil || count > 0 {
		return true
	}
	return false
}

func (a *Agent) saveInFreeSwitch(ctx context.Context, uuid string, isUpdate bool) error {
	cmd := "callcenter_config agent "

	if !isUpdate {
		args := fmt.Sprintf(`add %s '%s'`, uuid, a.AgentType)
		if err := command.RunCommand(ctx, cmd, args); err != nil && !strings.Contains(err.Error(), "already exists") {
			return errors.NewByError(err)
		}
	}

	args := fmt.Sprintf(`set status %s '%s'`, uuid, a.AgentStatus)
	if err := command.RunCommand(ctx, cmd, args); err != nil {
		return errors.NewByError(err)
	}

	contact := getAgentContact(a.AgentContact, a.AgentCallTimeout, config.Get().CallCenter.Context)
	args = fmt.Sprintf(`set contact %s  '%s'`, uuid, contact)
	if err := command.RunCommand(ctx, cmd, args); err != nil {
		return errors.NewByError(err)
	}

	args = fmt.Sprintf(`set reject_delay_time %s %s`, uuid, a.AgentStatus)
	if err := command.RunCommand(ctx, cmd, args); err != nil {
		return errors.NewByError(err)
	}

	args = fmt.Sprintf(`set busy_delay_time %s %s`, uuid, a.AgentStatus)
	if err := command.RunCommand(ctx, cmd, args); err != nil {
		return errors.NewByError(err)
	}

	args = fmt.Sprintf(`set no_answer_delay_time %s %s`, uuid, a.AgentStatus)
	if err := command.RunCommand(ctx, cmd, args); err != nil {
		return errors.NewByError(err)
	}

	args = fmt.Sprintf(`set max_no_answer %s %s`, uuid, a.AgentStatus)
	if err := command.RunCommand(ctx, cmd, args); err != nil {
		return errors.NewByError(err)
	}

	args = fmt.Sprintf(`set wrap_up_time %s %s`, uuid, a.AgentStatus)
	if err := command.RunCommand(ctx, cmd, args); err != nil {
		return errors.NewByError(err)
	}
	args = fmt.Sprintf("reload %s", uuid)

	if err := command.RunCommand(ctx, cmd, args); err != nil {
		return errors.NewByError(err)
	}
	return nil

}

func (a *Agent) removeFromFreeSwitch(ctx context.Context) error {
	cmd := "callcenter_config agent "
	args := fmt.Sprintf(`del %s `, a.UUID)
	if err := command.RunCommand(ctx, cmd, args); err != nil {
		return errors.NewByError(err)
	}
	return nil
}

func getAgentContact(agentContact, agentCallTimeout, domainName string) string {
	confirm := fmt.Sprintf("group_confirm_file=custom/press_1_to_accept_this_call.wav,group_confirm_key=1,group_confirm_read_timeout=2000,leg_timeout=%s", agentCallTimeout)

	if !strings.Contains(agentContact, "}") {
		if !strings.Contains(strings.ToLower(agentContact), "sofia/gateway") {
			agentContact = fmt.Sprintf("{call_timeout=%s,sip_invite_domain=%s}%s", agentCallTimeout, domainName, agentContact)
		} else {
			agentContact = fmt.Sprintf("{%s,call_timeout=%s,sip_invite_domain=%s}%s", confirm, agentCallTimeout, domainName, agentContact)
		}
	} else {
		position := strings.LastIndex(agentContact, "}")
		first := agentContact[:position]
		last := agentContact[position:]

		var callTimeout, sipInviteDomain string
		if !strings.Contains(strings.ToLower(agentContact), "call_timeout") {
			callTimeout = fmt.Sprintf(",call_timeout=%s", agentCallTimeout)
		}
		if !strings.Contains(strings.ToLower(agentContact), "sip_invite_domain") {
			sipInviteDomain = fmt.Sprintf(",sip_invite_domain=%s", domainName)
		}

		if !strings.Contains(strings.ToLower(agentContact), "sofia/gateway") {
			agentContact = fmt.Sprintf("%s%s%s%s", first, sipInviteDomain, callTimeout, last)
		} else {
			agentContact = fmt.Sprintf("%s,%s%s%s%s", first, confirm, sipInviteDomain, callTimeout, last)
		}
	}

	return agentContact
}

// InsertByExcel inserts agents by excel file.
func InsertByExcel(ctx context.Context, file *multipart.FileHeader) (*bytes.Buffer, bool, error) {
	as := new(Agents)

	if err := as.readExcelFile(file); err != nil {
		return nil, false, errors.NewByError(err)
	}

	if len(*as) == 0 {
		return nil, false, errors.New(errors.NoDataFound)
	}

	hasError := false

	excel := xlsx.NewFile()
	sheet, _ := excel.AddSheet("Sheet1")
	row := sheet.AddRow()
	row.AddCell().SetString("userID")
	row.AddCell().SetString("agentName")
	row.AddCell().SetString("error")
	for _, e := range *as {
		if err := e.Upsert(ctx); err != nil {
			hasError = true
			row = sheet.AddRow()
			row.AddCell().SetString(e.UserID)
			row.AddCell().SetString(e.AgentName)
			row.AddCell().SetString(err.Error())
		}
	}

	if hasError {
		buf := new(bytes.Buffer)
		if err := excel.Write(buf); err != nil {
			return nil, false, errors.NewByError(err)
		}
		return buf, true, nil
	}

	return nil, false, nil
}

func (as *Agents) readExcelFile(file *multipart.FileHeader) error {
	f, err := file.Open()
	if err != nil {
		return errors.NewByError(err)
	}
	defer f.Close()

	xlFile, err := xlsx.OpenReaderAt(f, file.Size)
	if err != nil {
		return errors.NewByError(err)
	}

	for _, sh := range xlFile.Sheets {
		for i, r := range sh.Rows {
			a := Agent{}
			if i == 0 {
				continue
			}
			if len(r.Cells) < 2 {
				continue
			}
			a.UserID = r.Cells[0].String()
			a.AgentName = r.Cells[1].String()
			a.AgentContact = r.Cells[2].String()

			(*as) = append((*as), a)
		}
	}

	return nil
}

func createContact(extension string) string {
	return fmt.Sprintf("user/%s@%s", extension, config.Get().CallCenter.Context)
}

// LoadAgentByExtension :
func (a *Agent) LoadAgentByExtension(ctx context.Context, extension string) error {
	contact := createContact(extension)
	dbConn := db.GetSQLDB(ctx, config.Get().FusionDB.DBName).Table(consts.FusionAgentTableName)
	if err := dbConn.Where("agent_contact = ?", contact).First(a).Error; err != nil {
		return errors.NewByError(err)
	}

	return nil

}

// RemoveOldUserID remove old foreign key
func (a *Agent) RemoveOldUserID(ctx context.Context) error {
	dbConn := db.GetSQLDB(ctx, config.Get().FusionDB.DBName).Table(consts.FusionAgentTableName).Where("user_id = ? ", a.UserID)
	if a.UUID != "" {
		dbConn = dbConn.Where("call_center_agent_uuid != ? ", a.UUID)
	}

	if err := dbConn.UpdateColumn("user_id", nil).Error; err != nil {
		return errors.NewByError(err)
	}
	return nil
}

func LastCall(ctx context.Context) (*AgentDailyState, error) {
	user, ok := ctx.Value("user-token").(*jwt.UserToken)

	if !ok {
		return nil, errors.New(errors.UserNotLogin)
	}

	extension := user.Properties["extensionNumber"]
	start := time.Now().Format("2006-01-02")

	wg := sync.WaitGroup{}
	var count int64
	var err1, err2, err3 error
	var destinationNumber string
	resp := new(AgentDailyState)

	wg.Add(3)
	go func() {
		defer wg.Done()
		dbConn := db.GetSQLDB(ctx, config.Get().FreeSwitchDB.DBName).Table(consts.CDRTableName)
		dbConn = dbConn.Where("agent_direction_extension = ? AND start_stamp >= ? ", extension, start)
		var totalCount int64
		if err := dbConn.Count(&totalCount).Error; err != nil {
			err1 = errors.NewByError(err)
		}
		count = totalCount
	}()

	go func() {
		var tmp struct {
			CallerIDName      string
			DestinationNumber string
		}
		defer wg.Done()
		dbConn := db.GetSQLDB(ctx, config.Get().FreeSwitchDB.DBName).Table(consts.CDRTableName)
		dbConn = dbConn.Where("agent_direction_extension = ? AND start_stamp >= ? ", extension, start)
		err := dbConn.Select(`
		caller_id_name AS caller_id_name ,
		destination_number AS destination_number	`).Order("start_stamp desc").Find(&tmp).Error
		if err != nil {
			err2 = errors.NewByError(err)
		}
		if tmp.DestinationNumber == extension {
			destinationNumber = tmp.CallerIDName
			return
		}
		destinationNumber = tmp.DestinationNumber
	}()

	go func() {
		defer wg.Done()
		dbConn := db.GetSQLDB(ctx, config.Get().FreeSwitchDB.DBName).Table(consts.CDRTableName)
		dbConn = dbConn.Where("agent_direction_extension = ? AND start_stamp >= ? ", extension, start)
		err := dbConn.Select(`
		SUM(EXTRACT(EPOCH FROM end_stamp) - EXTRACT(EPOCH FROM start_stamp) - (record_ms/1000)) AS acw_duration,
		SUM(duration) AS call_duration `).Find(resp).Error
		if err != nil {
			err3 = errors.NewByError(err)
		}
	}()
	wg.Wait()

	if err1 != nil {
		return nil, err1
	}
	if err2 != nil {
		return nil, err2
	}
	if err3 != nil {
		return nil, err3
	}

	resp.DestinationNumber = destinationNumber

	resp.CallCount = count

	return resp, nil

}
