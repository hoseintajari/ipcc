package ticket

import (
	"company/ipcc/aecbase/errors"
	"company/ipcc/aecbase/log"
	"company/ipcc/aecbase/rest"
	"company/ipcc/ticketing/config"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// Project represents a Jira Project.
type Project struct {
	Expand      string      `json:"expand,omitempty" structs:"expand,omitempty"`
	Self        string      `json:"self,omitempty" structs:"self,omitempty"`
	ID          string      `json:"id,omitempty" structs:"id,omitempty"`
	Key         string      `json:"key,omitempty" structs:"key,omitempty"`
	Description string      `json:"description,omitempty" structs:"description,omitempty"`
	IssueTypes  []IssueType `json:"issueTypes,omitempty" structs:"issueTypes,omitempty"`
	URL         string      `json:"url,omitempty" structs:"url,omitempty"`
	Name        string      `json:"name,omitempty" structs:"name,omitempty"`
}

// IssueType represents a type of a Jira issue.
// Typical types are "Request", "Bug", "Story", ...
type IssueType struct {
	Self        string   `json:"self,omitempty" structs:"self,omitempty"`
	ID          string   `json:"id,omitempty" structs:"id,omitempty"`
	Description string   `json:"description,omitempty" structs:"description,omitempty"`
	IconURL     string   `json:"iconUrl,omitempty" structs:"iconUrl,omitempty"`
	Name        string   `json:"name,omitempty" structs:"name,omitempty"`
	Subtask     bool     `json:"subtask,omitempty" structs:"subtask,omitempty"`
	AvatarID    int      `json:"avatarId,omitempty" structs:"avatarId,omitempty"`
	Statuses    []Status `json:"statuses,omitempty" structs:"statuses,omitempty"`
}

// Priority represents a priority of a Jira issue.
// Typical types are "Normal", "Moderate", "Urgent", ...
type Priority struct {
	Self        string `json:"self,omitempty" structs:"self,omitempty"`
	IconURL     string `json:"iconUrl,omitempty" structs:"iconUrl,omitempty"`
	Name        string `json:"name,omitempty" structs:"name,omitempty"`
	ID          string `json:"id,omitempty" structs:"id,omitempty"`
	StatusColor string `json:"statusColor,omitempty" structs:"statusColor,omitempty"`
	Description string `json:"description,omitempty" structs:"description,omitempty"`
}

type jiraError struct {
	ErrorMessages []string `json:"errorMessages"`
	Errors        any      `json:"errors"`
}

type transitions struct {
	Transitions []Transition `json:"transitions"`
}

// Transition represents an issue transition in Jira
type Transition struct {
	ID   string `json:"id" structs:"id"`
	Name string `json:"name" structs:"name"`
	To   Status `json:"to" structs:"status"`
}

// Status represents the current status of a Jira issue.
// Typical status are "Open", "In Progress", "Closed", ...
// Status can be user defined in every Jira instance.
type Status struct {
	Self           string         `json:"self" structs:"self"`
	IssueTypeID    string         `json:"issueTypeId" structs:"issueTypeId"`
	Description    string         `json:"description" structs:"description"`
	IconURL        string         `json:"iconUrl" structs:"iconUrl"`
	Name           string         `json:"name" structs:"name"`
	ID             string         `json:"id" structs:"id"`
	StatusCategory StatusCategory `json:"statusCategory" structs:"statusCategory"`
}

// StatusCategory represents the category a status belongs to.
// Those categories can be user defined in every Jira instance.
type StatusCategory struct {
	Self      string `json:"self" structs:"self"`
	ID        int    `json:"id" structs:"id"`
	Name      string `json:"name" structs:"name"`
	Key       string `json:"key" structs:"key"`
	ColorName string `json:"colorName" structs:"colorName"`
}

func jiraBasicAuthHeader() string {
	cnf := config.GetJira()
	return "Basic " + base64.StdEncoding.EncodeToString([]byte(cnf.Username+":"+cnf.Password))
}

func sendJiraRequest(ctx context.Context, method, url string, body any, resp any, header ...string) error {
	start := time.Now()

	cnf := config.GetJira()
	req := new(rest.Request)
	req.SetBody(body)
	req.SetContext(ctx)
	req.SetMethod(method)
	req.SetHeader("Authorization", jiraBasicAuthHeader())
	req.SetHeader("X-Atlassian-Token", "no-check")
	req.SetHeader(header...)
	req.SetURL(cnf.JiraBaseURL + url)
	res, err := req.Send()
	end := time.Now()

	log.SetUrlToLoggerContext(ctx, url)
	log.SetLayerTypeToLoggerContext(ctx, log.GetTypeValueDomain())
	log.SetMethodToLoggerContext(ctx, method)
	log.SetStartTimeToLoggerContext(ctx, start)
	log.SetLatencyToLoggerContext(ctx, end.Sub(start).String())
	if body != nil {
		log.SetRequestBodyToLoggerContext(ctx, body)
	}
	if err != nil {
		log.SetStatusCodeToLoggerContext(ctx, 400)
		log.Error(ctx, "Error sending request to Jira")
		return err
	}
	log.SetStatusCodeToLoggerContext(ctx, res.StatusCode)

	tmp, err := io.ReadAll(res.Body)
	if err != nil {
		log.Error(ctx, "Error reading response body from Jira")
		return err
	}

	if res.StatusCode != 200 && res.StatusCode != 201 && res.StatusCode != 204 {
		jError := new(jiraError)
		err = json.Unmarshal(tmp, jError)
		if err != nil {
			log.SetResponseBodyToLoggerContext(ctx, string(tmp))
			log.Error(ctx, "Error unmarshalling response error from Jira")
			return err
		}
		err = errors.New("error get data from jira")
		if len(jError.ErrorMessages) > 0 {
			err = errors.New(jError.ErrorMessages[0])
		} else if jError.Errors != nil {
			err = errors.NewErrorf("%v", jError.Errors)
		}
		return err
	}

	if resp == nil {
		return nil
	}

	err = json.Unmarshal(tmp, resp)
	if err != nil {
		log.SetResponseBodyToLoggerContext(ctx, string(tmp))
		log.Error(ctx, "Error unmarshalling response body from Jira")
		return err
	}

	if end.Sub(start).Milliseconds() > cnf.SlowRequestThreshold {
		if len(tmp) < 500000 { //500kb
			log.SetResponseBodyToLoggerContext(ctx, string(tmp))
		}
		log.Warn(ctx, "Jira request took longer than 500ms")
	}

	return nil

}

// GetProjectIssueTypes return issue types of project
func GetProjectIssueTypes(ctx context.Context) ([]IssueType, error) {
	p := new(Project)
	cnf := config.GetJira()
	url := cnf.GetProjectInfoAPI + "/" + cnf.ProjectKey
	headers := []string{"Content-Type", "application/json"}
	err := sendJiraRequest(ctx, http.MethodGet, url, nil, p, headers...)
	if err != nil {
		return nil, errors.NewByError(err)
	}
	return p.IssueTypes, nil
}

// GetProjectPriorities return priority of project
func GetProjectPriorities(ctx context.Context) ([]Priority, error) {
	p := []Priority{}
	cnf := config.GetJira()
	url := cnf.JiraPriorityAPI
	headers := []string{"Content-Type", "application/json"}

	err := sendJiraRequest(ctx, http.MethodGet, url, nil, &p, headers...)
	if err != nil {
		return nil, errors.NewByError(err)
	}
	return p, nil
}

// GetTicketTransition return transaction of ticket
func GetTicketTransition(ctx context.Context, ticketKey string) ([]Transition, error) {
	p := new(transitions)
	cnf := config.GetJira()
	url := fmt.Sprintf("%s/%s/transitions", cnf.JiraFindIssueAPI, ticketKey)
	headers := []string{"Content-Type", "application/json"}

	err := sendJiraRequest(ctx, http.MethodGet, url, nil, p, headers...)
	if err != nil {
		return nil, errors.NewByError(err)
	}
	return p.Transitions, nil
}

// GetProjectStatus return statuses of issue type
func GetProjectStatus(ctx context.Context, issueType string) ([]Status, error) {
	url := config.GetJira().GetProjectInfoAPI + "/" + config.GetJira().ProjectKey + "/statuses"
	tmp := []IssueType{}

	err := sendJiraRequest(ctx, http.MethodGet, url, nil, &tmp)
	if err != nil {
		return nil, errors.NewByError(err)
	}

	resp := []Status{}
	for _, v := range tmp {
		if v.ID == issueType || issueType == "" {
			for _, s := range v.Statuses {
				s.IssueTypeID = v.ID
				resp = append(resp, s)
			}
		}
	}

	return resp, nil
}

// GetCalendars : return jira sla calendars
func GetCalendars(ctx context.Context) (any, error) {

	return config.GetJira().Calendars, nil
}
