package ticket

import (
	"bytes"
	"company/ipcc/aecbase/db"
	"company/ipcc/aecbase/errors"
	"company/ipcc/aecbase/translate"
	"company/ipcc/ticketing/config"
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"reflect"
	"strings"
	"time"

	"github.com/bsm/redislock"
	"github.com/labstack/echo/v4"
	ptime "github.com/yaa110/go-persian-calendar"
)

const (
	ticketRedisDB    = "ticket"
	requiredFormKey  = "requiredForm"
	statusKey        = "status"
	statusIDKey      = "statusId"
	issueTypeKey     = "issueType"
	reportIDKey      = "reporterId"
	reportNameKey    = "reporterName"
	assigneeNameKey  = "assigneeName"
	assigneeIDKey    = "assigneeId"
	subjectL3Key     = "subjectLevel3Name"
	subjectL1Key     = "subjectLevel1Name"
	subjectL2Key     = "subjectLevel2Name"
	subjectL1IDKey   = "subjectLevel1Id"
	subjectL2IDKey   = "subjectLevel2Id"
	subjectL3IDKey   = "subjectLevel3Id"
	pluginKey        = "com.atlassian.servicedesk"
	startFactoryKey  = "issue-created-sla-condition-factory"
	stopFactoryKey   = "status-sla-condition-factory"
	startConditionID = "issue-created-hit-condition"
	stopName         = "Entered Status: "
	startName        = "Issue Created"
	slaName          = "SLA-Prefix-123SLA"
	historyKey       = "history"
	delayKey         = "delay"
	priorityIDKey    = "priorityId"
	createdKey       = "created"
)

var (
	excludeTicketKeys = []string{priorityIDKey, assigneeIDKey, reportIDKey, statusIDKey, requiredFormKey, issueTypeKey, subjectL1IDKey, subjectL2IDKey, subjectL3IDKey, historyKey, "sla", "history-Object", "id"}
)

// Model :
type Model struct {
	Data interface{}
}

// SendFile :
type SendFile struct {
	File *bytes.Buffer
	Name string
}

func isNull(str string) bool {
	return strings.TrimSpace(str) == ""
}

func selectInLoop(data interface{}, field string) *Model {
	if data == nil {
		return &Model{
			Data: nil,
		}
	}
	// "status": "status.statusCategory.name",
	if isNull(field) {
		return &Model{
			Data: nil,
		}
	}

	dataByte, err := json.Marshal(data)
	if err != nil {
		return &Model{
			Data: nil,
		}
	}
	var ProcessData map[string]interface{}
	if err := json.Unmarshal(dataByte, &ProcessData); err != nil {
		return &Model{
			Data: nil,
		}
	}

	model := new(Model)

	for i, j := range ProcessData {
		if field == i {
			model.Data = j
			return model
		}
	}

	return &Model{
		Data: nil,
	}
}

func exportJiraFields() string {
	mapF := []string{}
	cnf := config.GetJira()
	for _, f := range cnf.JiraRest {
		mapF = append(mapF, selectFields(f))
	}

	return strings.Join(mapF, "&fields=")
}

func selectFields(str string) string {
	return strings.Split(str, ".")[0]
}

func (f *TicketList) createJQLLoadTickets(userID string, isAdmin bool) string {
	cnf := config.GetJira()
	jql := `project="` + cnf.ProjectKey + `"`

	if f.Status != "" {
		jql = jql + ` AND status="` + f.Status + `"`
	}

	if f.SLA.Status != 0 {
		tmp := slaJQL(slaName, f.SLA.Status)
		if tmp != "" {
			jql = jql + ` AND ` + tmp
		}
	}

	if !isAdmin && userID != "" {
		jql = jql + ` AND ` + filterByUser(userID)

	}
	if f.IssueType != "" {
		jql = jql + ` AND issuetype="` + f.IssueType + `"`
	}

	if f.StatusCategory != "" {
		jql = jql + ` AND statusCategory="` + f.StatusCategory + `"`
	}

	if f.From != "" {
		jql = jql + ` AND created>"` + f.From + `"`
	}

	if f.To != "" {
		t, err := time.Parse("2006-01-02", f.To)
		if err == nil {
			t = t.AddDate(0, 0, 1)
			f.To = t.Format("2006-01-02")
		}
		jql = jql + ` AND created<"` + f.To + `"`
	}

	if f.Priority != "" {
		jql = jql + ` AND priority="` + f.Priority + `"`
	}

	if f.Fields != nil {
		jql = jql + createJqlFields(f.Fields)
	}

	jql += " order by created desc"

	return jql

}

func createJqlFields(Fields map[string]interface{}) string {
	jql := ""
	for field1, field2 := range Fields {
		f := loadConfigCfByName(field1)
		if f == nil {
			continue
		}
		j := generateTypesOfJQL(f, field2)
		if j != "" {

			jql = jql + ` AND ` + j
		}
	}

	return jql
}

func loadConfigCfByName(name string) *config.LoadCustomField {
	cnf := config.GetJira()
	for _, cm := range cnf.CustomFields {
		if cm.Title == name {
			return &cm
		}
	}
	return nil
}

func generateTypesOfJQL(obj *config.LoadCustomField, x interface{}) string {
	jql := ""

	switch reflect.TypeOf(x).String() {
	case "string":
		if reflect.ValueOf(x).String() != "" {
			jql = `cf[` + numberOfCustomField(obj) + `]` + obj.Operation + `"` + reflect.ValueOf(x).String() + `"`
		}
	case "[]string":
		val, ok := x.([]string)
		if ok {
			jql = `cf[` + numberOfCustomField(obj) + `] IN (` + fmt.Sprintf(`"%s"`, strings.Join(val, `","`)) + `)`

		}
	default:
		return jql
	}
	return jql
}

func numberOfCustomField(obj *config.LoadCustomField) string {
	if obj.Field != "" {
		return strings.Split(obj.Field, "_")[1]
	}
	return ""
}

func (f *UpdateTicket) createUpdateBody(ctx context.Context) (*updateStatus, bool, bool) {
	body := new(updateStatus)
	isOk := false
	isAssignee := false
	if m, err := f.createComment(ctx); m != "" && err == nil {
		body.Update = new(update)
		comment := new(commentUpdateStatus)
		comment.Add.Body, _ = f.createComment(ctx)
		body.Update.Comment = append(body.Update.Comment, *comment)
		isOk = true
	}
	if f.AssigneeToID != "" {
		body.Fields = make(map[string]interface{})
		body.Fields[loadConfigCfByTitle(assigneeIDKey).Field] = f.AssigneeToID
		body.Fields[loadConfigCfByTitle(assigneeNameKey).Field] = f.AssigneeToName
		isOk = true
		isAssignee = true
	}
	if f.History != "" {
		body.Fields = make(map[string]interface{})
		body.Fields[loadConfigCfByTitle(historyKey).Field] = f.History
		isOk = true

	}

	return body, isOk, isAssignee
}

func createFileBody(file *multipart.FileHeader) (*SendFile, error) {

	f, err := file.Open()
	if err != nil {
		return nil, err
	}

	byt, err := io.ReadAll(f)
	if err != nil {
		return nil, err
	}

	return &SendFile{File: bytes.NewBuffer(byt), Name: file.Filename}, nil
}

func exportTicket(ctx context.Context, tickets []echo.Map) (*bytes.Buffer, error) {

	buff := bytes.NewBuffer(nil)
	buff.Write([]byte{0xEF, 0xBB, 0xBF}) //for unicode utf-8

	f := csv.NewWriter(buff)

	keysMap := make(map[string]bool)
	keys := []string{}
	for _, tic := range tickets {
		for key := range tic {
			if excludeCSVTicketKey(key) {
				continue
			}

			if !keysMap[key] {
				keysMap[key] = true
				keys = append(keys, key)
			}
		}
	}
	header := make([]string, 0, len(keys))
	for _, key := range keys {
		header = append(header, translate.Translate(ctx, key))
	}
	f.Write(header)
	for _, tic := range tickets {
		row := make([]string, 0, len(keys))
		for _, key := range keys {
			value := tic[key]
			if value == nil {
				row = append(row, "")
			} else {
				if key == createdKey {
					t, err := persianDate(value)
					if err == nil {
						value = t.Format("yyyy-MM-dd HH:mm")
					}
				}
				row = append(row, fmt.Sprintf("%v", value))
			}
		}
		f.Write(row)
	}

	f.Flush()

	return buff, nil
}

// Ping :
func Ping() error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	return sendJiraRequest(ctx, http.MethodGet, config.GetJira().MySelfAPI, nil, nil)

}

func lockTicket(ctx context.Context, key string) (*redislock.Lock, error) {
	db, err := db.GETRedisDB(ticketRedisDB)

	if err != nil {
		return nil, err
	}
	ttl := 10 * time.Second
	return db.Lock(key, ttl)

}

func excludeCSVTicketKey(key string) bool {
	for _, k := range excludeTicketKeys {
		if k == key {
			return true
		}
	}

	return false
}

func persianDate(v interface{}) (ptime.Time, error) {
	str, ok := v.(string)
	if !ok {
		return ptime.Time{}, errors.NewErrorf("invalid date format")
	}

	t, err := time.Parse("2006-01-02T15:04:05.000-0700", str)
	if err != nil {
		return ptime.Time{}, err
	}

	return ptime.New(t), nil
}
