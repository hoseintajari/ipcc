package ticket

import (
	"company/ipcc/aecbase/errors"
	"company/ipcc/ticketing/config"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/labstack/echo/v4"
)

const (
	actionUpdateStatus   = "updateStatus"
	actionUpdateAssignee = "updateAssignee"
	actionCreate         = "createTicket"
)

type (
	//History ticket history
	History struct {
		Action         string    `json:"action"`
		TransitionFrom string    `json:"transitionFrom"`
		TransitionTo   string    `json:"transitionTo"`
		By             string    `json:"by"`
		ByFullname     string    `json:"byFullName"`
		Description    string    `json:"description"`
		To             string    `json:"assigneeTo"`
		ToFullname     string    `json:"assigneeToFullName"`
		ReferenceDate  time.Time `json:"referenceDate"`
		ActionGroup    string    `json:"actionGroup"`
		StatusID       string    `json:"statusId"`
		StatusName     string    `json:"statusName"`
	}
	//Histories ticket Histories
	Histories []History
)

// Serialize : serialize histories
func (hs *Histories) Serialize() (string, error) {
	b, err := json.Marshal(hs)

	return string(b), err
}

// Deserialize : deserialize histories
func (hs *Histories) Deserialize(data string) error {
	return json.Unmarshal([]byte(data), hs)
}

func filterByUser(id string) string {

	if id == "" {
		return ""
	}

	field := loadConfigCfByTitle(historyKey)
	if field == nil {
		return ""
	}

	byFilter := fmt.Sprintf(`cf[%s] %s 'by:"%s"'`, numberOfCustomField(field), field.Operation, id)
	assigneeFilter := fmt.Sprintf(`cf[%s] %s 'assigneeTo:"%s"'`, numberOfCustomField(field), field.Operation, id)

	return fmt.Sprintf(` (%s OR %s) `, byFilter, assigneeFilter)
}

func (hs *Histories) rest() []echo.Map {
	result := make([]echo.Map, len(*hs))
	for i, h := range *hs {
		tmp := Histories{}
		if len(*hs)-1 != i {
			tmp = (*hs)[i+1:]
		}

		result[len(*hs)-i-1] = echo.Map{
			"transitionFrom":     h.TransitionFrom,
			"transitionTo":       h.TransitionTo,
			"by":                 h.By,
			"byFullName":         h.ByFullname,
			"description":        h.Description,
			"assigneeTo":         h.To,
			"assigneeToFullName": h.ToFullname,
			"referenceDate":      h.ReferenceDate,
			"actionGroup":        h.ActionGroup,
			"statusId":           h.StatusID,
			"statusName":         h.StatusName,
			"referenceTime":      calculateReferenceTime(tmp, h),
		}
	}
	return result
}

func calculateReferenceTime(hs Histories, h History) float64 {

	for _, tmp := range hs {
		if tmp.Action == actionUpdateAssignee || tmp.Action == actionUpdateStatus {
			return tmp.ReferenceDate.Sub(h.ReferenceDate).Seconds()
		}
	}

	return time.Since(h.ReferenceDate).Seconds()

}

func getHistory(fields map[string]interface{}) (Histories, []echo.Map, error) {

	history, ok := fields[loadConfigCfByTitle(historyKey).Field].(string)
	if !ok {
		return nil, nil, errors.NewErrorf("history not found")
	}

	histories := Histories{}
	if err := histories.Deserialize(history); err != nil {
		return nil, nil, errors.NewErrorf("error deserialize history : %v", err)
	}
	return histories, histories.rest(), nil
}

func (h History) updateHistory(ctx context.Context, tic map[string]any) error {
	history := new(Histories)

	statusID, _ := tic[statusIDKey].(string)
	statusName, _ := tic[statusKey].(string)
	oldHistories, _ := tic["history-Object"].(Histories)
	h.StatusID = statusID
	h.StatusName = statusName
	lastAction := ""
	if len(oldHistories) > 0 {
		lastAction = oldHistories[len(oldHistories)-1].TransitionTo

	}
	if h.TransitionTo != "" {
		h.TransitionFrom = lastAction
	}
	(*history) = append(*history, oldHistories...)
	(*history) = append(*history, h)

	historyStr, err := history.Serialize()
	if err != nil {
		return errors.NewErrorf("error serialize history : %v", err)
	}
	f := &UpdateTicket{
		History: historyStr,
	}
	body, _, _ := f.createUpdateBody(ctx)
	cnf := config.GetJira()
	url := fmt.Sprintf("%s/%v", cnf.JiraFindIssueAPI, tic["key"])
	headers := []string{"Content-Type", "application/json"}

	if err := sendJiraRequest(ctx, http.MethodPut, url, body, nil, headers...); err != nil {
		return errors.NewByError(err)
	}

	return nil

}
