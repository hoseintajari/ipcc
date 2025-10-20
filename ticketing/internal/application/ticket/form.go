package ticket

import (
	"company/ipcc/aecbase/errors"
	"company/ipcc/aecbase/validator"
	"strconv"
	"strings"
)

type createTicketForm struct {
	Description string `json:"description" form:"description"`
	IssueType   string `json:"issueType" form:"issueType" validate:"required"`
	PriorityID  string `json:"priorityId" form:"priorityId"`
	Fields      string `json:"fields" form:"fields"`
}

type ticketListForm struct {
	From           string                 `json:"from"`
	To             string                 `json:"to"`
	Status         string                 `json:"status"`
	StatusCategory string                 `json:"statusCategory"`
	IssueType      string                 `json:"issueType"`
	Priority       string                 `json:"priority"`
	Fields         map[string]interface{} `json:"fields"`
	CSV            string                 `json:"csv"`
	SLA            sla                    `json:"sla"`
}

type sla struct {
	Name   string `json:"name"`
	Status uint   `json:"status"`
}

type updateTicketForm struct {
	Comment        string `json:"comment"`
	TransitionID   string `json:"transition_id"`
	TransitionTo   string `json:"transitionTo"`
	AssigneeToID   string `json:"assigneeId"`
	AssigneeToName string `json:"assigneeName"`
	TicketKey      string `json:"key" validate:"required"`
}

// SLAForm :
type slaForm struct {
	ID       int       `json:"id"`
	Subjects []subject `json:"subjects" validate:"dive,required"`
}

// Subject :
type subject struct {
	StatusID    string `json:"statusId" validate:"required"`
	StatusName  string `json:"statusName" validate:"required"`
	SubjectL1ID string `json:"subjectL1Id" validate:"required"`
	SubjectL2ID string `json:"subjectL2Id" validate:"required"`
	SubjectL3ID string `json:"subjectL3Id"`
	Duration    int    `json:"duration" validate:"min=1"`
	CalendarID  int    `json:"calendarId"`
	Delay       int    `json:"delay" validate:"min=1"`
}

func validateKey(key string) error {
	if strings.TrimSpace(key) == "" {
		return errors.New(errors.KeyRequired)
	}
	return nil
}

func (f *createTicketForm) validate() error {
	return validator.ValidateStruct(f)
}

func (f *updateTicketForm) validate() error {

	if err := validator.ValidateStruct(f); err != nil {
		return err
	}
	if strings.TrimSpace(f.TransitionID) == "" && strings.TrimSpace(f.AssigneeToID) == "" && strings.TrimSpace(f.Comment) == "" {
		return errors.New(errors.InputRequired)
	}

	if strings.TrimSpace(f.AssigneeToID) != "" && strings.TrimSpace(f.AssigneeToName) == "" {
		return errors.New(errors.AssigneeRequired)
	}

	if f.TransitionID != "" && f.TransitionTo == "" {
		return errors.New(errors.TransitionEndpointsRequired)
	}

	return nil
}

func (f *slaForm) validate() error {
	err := validator.ValidateStruct(f)
	if err != nil {
		return err
	}

	if len(f.Subjects) == 0 {
		return errors.New(errors.SubjectRequired)
	}

	return nil
}

func validateID(idStr string) (int, error) {
	return strconv.Atoi(idStr)
}
