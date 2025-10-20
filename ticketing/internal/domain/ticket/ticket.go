package ticket

import (
	"bytes"
	"company/ipcc/aecbase/errors"
	"company/ipcc/aecbase/jwt"
	"company/ipcc/aecbase/log"
	"company/ipcc/aecbase/web"
	"company/ipcc/ticketing/config"
	"company/ipcc/ticketing/internal/domain/flowform"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"mime/multipart"
	"net/http"
	"net/url"
	"reflect"
	"strconv"
	"strings"
	"time"

	"github.com/labstack/echo/v4"
)

// TicketList use for filter ticket list
type TicketList struct {
	From           string
	To             string
	Status         string
	StatusCategory string
	IssueType      string
	Priority       string
	Fields         map[string]interface{}
	CSV            string
	SLA            struct {
		Name   string
		Status uint
	}
}

// JiraTicket :
type JiraTicket struct {
	Summary     string                 `json:"summary"`
	Description string                 `json:"description"`
	IssueType   string                 `json:"issuetype"`
	PriorityID  string                 `json:"priority"`
	Fields      map[string]interface{} `json:"fields"`
}

// Comment :
type Comment struct {
	Body        string `json:"body"`
	Created     string `json:"created"`
	CreatorName string `json:"creatorName"`
	CreatorID   string `json:"creatorId"`
}

// Attachment :
type Attachment struct {
	FileName  string `json:"filename"`
	Created   string `json:"created"`
	Size      int64  `json:"size"`
	Thumbnail string `json:"thumbnail"`
	Content   string `json:"content"`
	MimeType  string `json:"mimeType"`
}
type jiraCreateTicketResp struct {
	ID   string `json:"id"`
	Key  string `json:"key"`
	Self string `json:"self"`
}

type parseResponse struct {
	ID     string                 `json:"id"`
	Key    string                 `json:"key"`
	Fields map[string]interface{} `json:"fields"`
}

// CommentBody :
type CommentBody struct {
	UserID       string `json:"userId"`
	UserFullname string `json:"userFullname"`
	Msg          string `json:"msg"`
}

// parseResponseSearch :
type parseResponseSearch struct {
	Expand    string          `json:"expand,omitempty" structs:"expand,omitempty"`
	StartAt   int             `json:"startAt,omitempty" structs:"startAt,omitempty"`
	MaxResult int             `json:"maxResults,omitempty" structs:"maxResults,omitempty"`
	Total     int             `json:"total,omitempty" structs:"total,omitempty"`
	Issues    []parseResponse `json:"issues,omitempty" structs:"issues,omitempty"`
}

// UpdateTicket :
type UpdateTicket struct {
	Comment        string
	TransitionID   string
	TransitionTo   string
	AssigneeToName string
	AssigneeToID   string
	TicketKey      string
	History        string
}

type updateStatus struct {
	Update *update                `json:"update,omitempty"`
	Fields map[string]interface{} `json:"fields,omitempty"`
}

type update struct {
	Comment []commentUpdateStatus `json:"comment"`
}

type commentUpdateStatus struct {
	Add struct {
		Body string `json:"body"`
	} `json:"add"`
}

type transition struct {
	ID string `json:"id"`
}

// CreateTicket : create jira ticket
func (f *JiraTicket) CreateTicket(ctx context.Context) (string, error) {
	user, ok := ctx.Value("user-token").(*jwt.UserToken)
	assignee, _ := f.Fields[assigneeNameKey].(string)
	assigneeID, _ := f.Fields[assigneeIDKey].(string)
	if !ok {
		return "", errors.New("user not logged in")
	}

	delay := delayForCreateTicket(ctx, f.Fields)

	f.Fields["delay"] = strconv.Itoa(delay)
	resp := new(jiraCreateTicketResp)
	reqBody, err := f.createBody(ctx)
	if err != nil {
		return "", errors.NewByError(err)
	}

	headers := []string{"Content-Type", "application/json"}

	if err := sendJiraRequest(ctx, http.MethodPost, config.GetJira().CreateTicketAPI, reqBody, resp, headers...); err != nil {
		return "", errors.NewByError(err)
	}

	history := History{
		Action:         actionCreate,
		TransitionFrom: "",
		TransitionTo:   "ایجاد تیکت",
		By:             user.ID,
		ByFullname:     user.Fullname,
		Description:    f.Description,
		To:             assigneeID,
		ToFullname:     assignee,
		ReferenceDate:  time.Now(),
		ActionGroup:    "",
	}

	if err := history.updateHistory(ctx, map[string]any{"key": resp.Key}); err != nil {
		ctx = log.SetResponseBodyToLoggerContext(ctx, err.Error())
		ctx = log.SetRequestBodyToLoggerContext(ctx, history)
		log.Error(ctx, "error in update history")
	}

	return resp.Key, nil
}

// createBody : create jira request body
func (f *JiraTicket) createBody(ctx context.Context) (map[string]interface{}, error) {
	projectKey := config.GetJira().ProjectKey
	m := make(map[string]interface{}, 0)
	summary := findSummary(f.Fields)
	f.Summary = summary
	formMap, err := f.parseInputForm(ctx)
	if err != nil {
		return nil, errors.NewByError(err)
	}
	jiraConf := config.GetJira()
	for tType, fields := range jiraConf.CreateTicketBody {
		keyMap := make(map[string]interface{})
		unKnowFields := make([]string, 0)
		switch reflect.TypeOf(fields).Kind().String() {
		case "slice":
			fieldSlice, ok := fields.([]interface{})
			if !ok {
				continue
			}
			for _, i := range fieldSlice {
				ff, ok := i.(string)
				if !ok {
					continue
				}
				field := loadConfigCfByField(ff)
				if field == nil {
					return nil, errors.New("error in get jira fields form config")
				}
				formValue := getValueFromMap(formMap, field.Title)
				if formValue != nil {
					keyMap[field.Field] = createField(field, formValue)
				} else {
					unKnowFields = append(unKnowFields, field.Field)
				}
			}

		case "string":
			ff, ok := fields.(string)
			if !ok {
				continue
			}
			field := loadConfigCfByField(ff)
			if field == nil {
				return nil, errors.New("error in get jira fields form config")
			}
			formValue := getValueFromMap(formMap, field.Title)
			if field.Title == "project" {
				m[tType] = createField(field, projectKey)
			} else {
				m[tType] = formValue
			}
		}
		unKnowFields2 := make([]string, 0)

		for _, unKey := range unKnowFields {
			field := loadConfigCfByField(unKey)
			if field == nil {
				return nil, errors.New("error in get jira fields form config")
			}

			if unKey == "project" {
				keyMap[field.Field] = createField(field, projectKey)
			} else {
				fieldMap, ok := getValueFromMap(formMap, "fields").(map[string]interface{})
				if !ok {
					continue
				}
				for k, f := range fieldMap {
					if k == field.Title {
						keyMap[field.Field] = f
						keyMap[field.Field] = createField(field, f)

					} else {
						unKnowFields2 = append(unKnowFields2, unKey)
					}
				}
			}
		}

		m[tType] = keyMap
	}

	return m, nil
}

func (f *JiraTicket) parseInputForm(ctx context.Context) (map[string]interface{}, error) {
	var form map[string]interface{}
	user, ok := ctx.Value("user-token").(*jwt.UserToken)

	if !ok {
		return nil, errors.New(errors.UserNotLogin)
	}
	// fill wanted fields
	f.Fields[loadConfigCfByTitle(reportIDKey).Title] = user.ID
	f.Fields[loadConfigCfByTitle(reportNameKey).Title] = user.Fullname
	marshal, _ := json.Marshal(f)

	if err := json.Unmarshal(marshal, &form); err != nil {
		return nil, errors.NewByError(err)
	}

	return form, nil
}

func getValueFromMap(m map[string]interface{}, mapKey string) interface{} {
	for key, value := range m {
		if key == mapKey {
			return value
		}
	}
	return nil
}

func createField(field *config.LoadCustomField, value interface{}) interface{} {
	if field == nil {
		return nil
	}

	switch field.Type {
	case "string":
		return value
	case "map":
		valueMap := make(map[string]interface{})
		fieldMap, ok := field.MapValue.(string)
		if !ok {
			return nil
		}
		valueMap[fieldMap] = value
		return valueMap
	case "[]string":
		valueMap := make([]string, 0)
		v, ok := value.(string)
		if !ok {
			return nil
		}
		valueMap = append(valueMap, v)
		return valueMap
	case "[]int":
		valueMap := make([]int, 0)
		v, ok := value.(int)
		if !ok {
			return nil
		}
		valueMap = append(valueMap, v)
		return valueMap
	case "int":
		return value
	case "[]float":
		valueMap := make([]float64, 0)
		v, ok := value.(float64)
		if !ok {
			return nil
		}
		valueMap = append(valueMap, v)
		return valueMap
	default:
		return nil
	}
}

func loadConfigCfByField(field string) *config.LoadCustomField {
	cnf := config.GetJira()
	for _, cm := range cnf.CustomFields {
		if cm.Field == field {
			return &cm
		}
	}
	return nil
}

func loadConfigCfByTitle(title string) *config.LoadCustomField {
	cnf := config.GetJira()
	for _, cm := range cnf.CustomFields {
		if cm.Title == title {
			return &cm
		}
	}
	return nil
}

// GetOneTicket get ticket detail
func GetOneTicket(ctx context.Context, ticketKey string) (map[string]any, error) {

	tmp := new(parseResponse)
	url := fmt.Sprintf("%s/%s?expand=attachments,sla", config.GetJira().JiraFindIssueAPI, ticketKey)
	headers := []string{"Content-Type", "application/json"}
	if err := sendJiraRequest(ctx, http.MethodGet, url, nil, tmp, headers...); err != nil {
		return nil, errors.NewByError(err)
	}

	attachs, _ := getAttachment(tmp.Fields["attachment"])
	comments, _ := getComments(tmp.Fields["comment"])

	resp := tmp.RestJira(ctx, true)

	//addComment
	resp["comments"] = comments
	//addAttachment
	resp["attachments"] = attachs

	return resp, nil
}

// RestJira : rest ticket to map
// reqForm : add required form to map
func (ts *parseResponseSearch) RestJira(ctx context.Context, reqForm bool) []echo.Map {
	resp := make([]echo.Map, 0)

	for _, t := range ts.Issues {
		resp = append(resp, t.RestJira(ctx, reqForm))
	}

	return resp
}

// RestJira : rest ticket to map
// reqForm : add required form to map
func (t *parseResponse) RestJira(ctx context.Context, reqForm bool) echo.Map {

	ticMap := echo.Map{
		"id":  t.ID,
		"key": t.Key,
	}
	cnf := config.GetJira()
	for jiraKey, jiraValue := range t.Fields {
		for restKey, restValue := range cnf.JiraRest {
			parseValue := strings.Split(restValue, ".")
			lenvalue := len(parseValue)
			if lenvalue > 1 {
				if jiraKey == parseValue[0] {
					var data interface{}
					var model = jiraValue
					for i := 1; i < lenvalue; i++ {
						data = selectInLoop(model, parseValue[i]).Data
						model = data
					}
					ticMap[restKey] = data
				}
			} else {
				if jiraKey == restValue {
					ticMap[restKey] = jiraValue
				}
			}

		}
	}

	if reqForm {
		statusID, _ := ticMap[statusIDKey].(string)
		issueType, _ := ticMap[issueTypeKey].(string)

		reqForm := flowform.RequiredForm(ctx, issueType, statusID, t.Key)

		ticMap[requiredFormKey] = reqForm
	}

	ticMap["sla"] = getSLA(t.Fields)
	ticMap["history-Object"], ticMap["history"], _ = getHistory(t.Fields)
	ticMap["delayPenalty"] = getDelayPenalty(ctx, t.Fields)
	return ticMap
}

// List ticket list by filter
// reqForm : add required form to response map
func (f *TicketList) List(ctx context.Context, p *web.Pagination, reqForm bool) ([]echo.Map, error) {
	resp := new(parseResponseSearch)
	userToken, ok := ctx.Value("user-token").(*jwt.UserToken)
	if !ok {
		return nil, errors.New("user not logged in")
	}
	uRl := fmt.Sprintf("%s", config.GetJira().JiraSearchAPI)
	jql := f.createJQLLoadTickets(userToken.ID, userToken.IsAdmin)
	makeURL := url.QueryEscape(jql)
	// uRl += fmt.Sprintf("?expand=slas&startAt=%d&maxResults=%d&fields=%s&", p.Offset, p.Limit, exportJiraFields())
	uRl += fmt.Sprintf("?expand=slas&startAt=%d&maxResults=%d&", p.Offset, p.Limit)
	uRl += fmt.Sprintf("jql=%s", makeURL)
	headers := []string{"Content-Type", "application/json"}
	if err := sendJiraRequest(ctx, http.MethodGet, uRl, nil, resp, headers...); err != nil {
		return nil, errors.NewByError(err)
	}
	p.TotalCount = int64(resp.Total)
	return resp.RestJira(ctx, reqForm), nil

}

// Update update assignee and status of ticket
func (f *UpdateTicket) Update(ctx context.Context) error {

	lock, err := lockTicket(ctx, f.TicketKey)
	if err != nil {
		return errors.NewByError(err)
	}

	defer lock.Release(ctx)
	t, err := GetOneTicket(ctx, f.TicketKey)

	if err != nil {
		return errors.NewByError(err)
	}

	userToken, ok := ctx.Value("user-token").(*jwt.UserToken)
	if !ok {
		return errors.New(errors.UserNotLogin)
	}

	h := History{
		Action:        actionUpdateAssignee,
		TransitionTo:  f.TransitionTo,
		By:            userToken.ID,
		ByFullname:    userToken.Fullname,
		Description:   f.Comment,
		To:            f.AssigneeToID,
		ToFullname:    f.AssigneeToName,
		ReferenceDate: time.Now(),
		ActionGroup:   "",
	}

	body, ok, isAssignee := f.createUpdateBody(ctx)
	cnf := config.GetJira()
	url := fmt.Sprintf("%s/%s", cnf.JiraFindIssueAPI, f.TicketKey)
	headers := []string{"Content-Type", "application/json"}
	if ok {
		err := sendJiraRequest(ctx, http.MethodPut, url, body, nil, headers...)
		if err != nil {
			return errors.NewByError(err)
		}
	}

	if f.TransitionID == "" {
		if isAssignee {
			if err := h.updateHistory(ctx, t); err != nil {
				ctx = log.SetResponseBodyToLoggerContext(ctx, err.Error())
				ctx = log.SetRequestBodyToLoggerContext(ctx, h)
				log.Error(ctx, "error in update history")
			}
		}
		return nil
	}

	reqForm, _ := t[requiredFormKey].([]map[string]interface{})
	if len(reqForm) > 0 {
		return errors.New("ticket required form not completed")
	}

	req := make(map[string]string)
	req["transition"] = f.TransitionID
	url = fmt.Sprintf("%s/%s/transitions", cnf.JiraFindIssueAPI, f.TicketKey)

	if err := sendJiraRequest(ctx, http.MethodPost, url, req, nil, headers...); err != nil {
		return errors.NewByError(err)
	}

	h.Action = actionUpdateStatus
	if err := h.updateHistory(ctx, t); err != nil {
		ctx = log.SetResponseBodyToLoggerContext(ctx, err.Error())
		ctx = log.SetRequestBodyToLoggerContext(ctx, h)
		log.Error(ctx, "error in update history")
	}

	return nil
}

// AttachFile attach file to jira ticket
func AttachFile(ctx context.Context, ticketKey string, filesHeader []*multipart.FileHeader) ([]Attachment, error) {
	cnf := config.GetJira()
	url := fmt.Sprintf("%s/%s/attachments", cnf.JiraFindIssueAPI, ticketKey)
	files := []SendFile{}
	for _, f := range filesHeader {
		tmp, err := createFileBody(f)
		if err != nil {
			return nil, errors.NewByError(err)
		}
		files = append(files, *tmp)
	}
	payload := &bytes.Buffer{}
	writer := multipart.NewWriter(payload)
	for _, f := range files {
		if f.File == nil {
			continue
		}
		part1, err := writer.CreateFormFile("file", f.Name)
		if err != nil {
			return nil, errors.NewByError(err)
		}
		_, err = io.Copy(part1, f.File)
		if err != nil {
			return nil, errors.NewByError(err)
		}
	}

	resp := []Attachment{}

	writer.Close()
	headers := []string{"Content-Type", writer.FormDataContentType()}
	err := sendJiraRequest(ctx, http.MethodPost, url, payload, &resp, headers...)
	if err != nil {
		return nil, errors.NewByError(err)
	}

	for i := 0; i < len(resp); i++ {
		if resp[i].Thumbnail != "" {
			resp[i].Thumbnail = fmt.Sprintf("%s%s?filename=%s&jira=true", config.Get().BaseAddress, "/api/ticketing/v1/file/serve", resp[i].Thumbnail)
		}
		if resp[i].Content != "" {
			resp[i].Content = fmt.Sprintf("%s%s?path=%s&jira=true", config.Get().BaseAddress, "/api/ticketing/v1/file/download", resp[i].Content)
		}
	}

	return resp, nil

}

func (f *TicketList) getTicketTotalCount(ctx context.Context, uRl, jql string) (int, error) {
	tmpURL := uRl + fmt.Sprintf("?maxResults=%d&fields=%s&", 1, "keys") + jql
	headers := []string{"Content-Type", "application/json"}
	resp := new(parseResponseSearch)
	if err := sendJiraRequest(ctx, http.MethodGet, tmpURL, nil, resp, headers...); err != nil {
		return 0, errors.NewByError(err)
	}
	return resp.Total, nil
}

// TicketExcelList ticket list by filter for excel
func (f *TicketList) TicketExcelList(ctx context.Context, p *web.Pagination) (*bytes.Buffer, error) {
	tmp := new(parseResponseSearch)
	userToken, ok := ctx.Value("user-token").(*jwt.UserToken)
	if !ok {
		return nil, errors.New(errors.UserNotLogin)
	}
	uRl := fmt.Sprintf("%s", config.GetJira().JiraSearchAPI)
	jql := f.createJQLLoadTickets(userToken.ID, userToken.IsAdmin)
	makeURL := url.QueryEscape(jql)
	uRl += fmt.Sprintf("?startAt=%d&maxResults=%d&fields=%s&", p.Offset, p.Limit, exportJiraFields())
	uRl += fmt.Sprintf("jql=%s", makeURL)

	headers := []string{"Content-Type", "application/json"}

	if err := sendJiraRequest(ctx, http.MethodGet, uRl, nil, tmp, headers...); err != nil {
		return nil, errors.NewByError(err)
	}

	if tmp.Total == 0 {
		return bytes.NewBuffer(nil), nil
	}
	possibleCount := config.GetJira().MaxTicketSearchCount
	if tmp.Total >= config.GetJira().MaxTicketExportGoroutine*possibleCount {
		return nil, errors.New("you reached max ticket count")
	}
	numGoroutine := config.GetJira().MaxTicketExportGoroutine
	countPerThread := int(math.Ceil(float64(tmp.Total) / float64(numGoroutine)))
	if tmp.Total%numGoroutine != 0 {
		numGoroutine++
	}

	tics := make([]echo.Map, 0)
	ch := make(chan []echo.Map, numGoroutine)
	chError := make(chan error, numGoroutine)
	for i := 0; i < numGoroutine; i++ {
		start := (i) * countPerThread
		limit := countPerThread
		go func(c context.Context, start, limit int) {
			p := &web.Pagination{
				Limit:  limit,
				Offset: start,
			}

			tmp, err := f.List(c, p, false)
			if err != nil {
				chError <- err
			} else {
				chError <- nil
			}

			ch <- tmp
		}(ctx, start, limit)
	}

	for i := 0; i < numGoroutine; i++ {
		err := <-chError
		if err != nil {
			return nil, errors.NewByError(err)
		}
	}

	for i := 0; i < numGoroutine; i++ {
		tics = append(tics, <-ch...)
	}

	return exportTicket(ctx, tics)

}

func getAttachment(a interface{}) ([]Attachment, error) {
	r, err := json.Marshal(a)
	if err != nil {
		return nil, errors.NewByError(err)
	}

	resp := []Attachment{}
	err = json.Unmarshal(r, &resp)
	if err != nil {
		return nil, errors.NewByError(err)
	}
	for i := 0; i < len(resp); i++ {
		if resp[i].Thumbnail != "" {
			resp[i].Thumbnail = fmt.Sprintf("%s%s?filename=%s&jira=true", config.Get().BaseAddress, "/api/ticketing/v1/file/serve", resp[i].Thumbnail)
		}
		if resp[i].Content != "" {
			resp[i].Content = fmt.Sprintf("%s%s?path=%s&jira=true", config.Get().BaseAddress, "/api/ticketing/v1/file/download", resp[i].Content)
		}
	}
	return resp, nil
}

func getComments(a interface{}) ([]Comment, error) {
	x, _ := a.(map[string]interface{})["comments"]
	r, err := json.Marshal(x)
	if err != nil {
		return nil, errors.NewByError(err)
	}

	comments := []Comment{}
	err = json.Unmarshal(r, &comments)
	if err != nil {
		return nil, errors.NewByError(err)
	}

	for i := 0; i < len(comments); i++ {
		tmp := new(CommentBody)
		err := json.Unmarshal([]byte(comments[i].Body), tmp)
		if err == nil {
			comments[i].Body = tmp.Msg
			comments[i].CreatorID = tmp.UserID
			comments[i].CreatorName = tmp.UserFullname
		}
	}
	return comments, nil

}

func (f *UpdateTicket) createComment(ctx context.Context) (string, error) {
	if f.Comment == "" {
		return "", nil
	}
	user, ok := ctx.Value("user-token").(*jwt.UserToken)

	if !ok {
		return "", errors.New("user not logged in")
	}

	tmp := CommentBody{
		UserID:       user.ID,
		UserFullname: user.Fullname,
		Msg:          f.Comment,
	}

	r, err := json.Marshal(tmp)
	if err != nil {
		return "", errors.NewByError(err)
	}

	return string(r), nil

}

func findSummary(fields map[string]interface{}) string {
	summary, _ := fields[subjectL3Key].(string)

	if summary == "" {
		summary, _ = fields[subjectL2Key].(string)
	}

	return summary
}

func getDelayPenalty(ctx context.Context, fields map[string]interface{}) int {
	field := loadConfigCfByTitle(delayKey)
	if field == nil {
		return 0
	}

	delayStr, ok := fields[field.Field].(string)
	if !ok {
		return 0
	}

	delay, err := strconv.Atoi(delayStr)
	if err != nil {
		ctx = log.SetRequestBodyToLoggerContext(ctx, delayStr)
		ctx = log.SetResponseBodyToLoggerContext(ctx, err.Error())
		log.Error(ctx, "error convert delay to int")
		return 0
	}
	s := getSLA(fields)

	if s == nil {
		return 0
	}
	var sla struct {
		OngoingCycle struct {
			RemainingTime struct {
				Millis int64 `json:"millis"`
			} `json:"remainingTime"`
		} `json:"ongoingCycle"`
		CompletedCycles []struct {
			RemainingTime struct {
				Millis int64 `json:"millis"`
			} `json:"remainingTime"`
		} `json:"completedCycles"`
	}

	b, err := json.Marshal(s)
	if err != nil {
		ctx = log.SetRequestBodyToLoggerContext(ctx, s)
		ctx = log.SetResponseBodyToLoggerContext(ctx, err.Error())
		log.Error(ctx, "error in marshal sla")
		return 0
	}

	if err := json.Unmarshal(b, &sla); err != nil {
		ctx = log.SetRequestBodyToLoggerContext(ctx, s)
		ctx = log.SetResponseBodyToLoggerContext(ctx, err.Error())
		log.Error(ctx, "error in unmarshal sla")
		return 0
	}

	remainTime := int64(0)
	if sla.OngoingCycle.RemainingTime.Millis < 0 {
		remainTime = sla.OngoingCycle.RemainingTime.Millis
	}
	if len(sla.CompletedCycles) > 0 && sla.CompletedCycles[0].RemainingTime.Millis < 0 {
		remainTime = sla.CompletedCycles[0].RemainingTime.Millis
	}

	if remainTime < 0 {
		//remainTime is in millisecond
		tmp := (float64(remainTime) / float64(1000*60*60))
		return int(float64(delay) * tmp)
	}

	return 0
}
