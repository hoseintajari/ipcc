package subject

import (
	"company/ipcc/aecbase/validator"
)

type subjectForm struct {
	ID              string     `json:"id" form:"id"`
	Title           string     `json:"title" form:"title" validate:"required"`
	Type            string     `json:"type" form:"type"`
	IssueTypeID     string     `json:"issueTypeId" form:"issueTypeId" `
	Description     string     `json:"description" form:"description"`
	Icon            string     `json:"icon" form:"icon"`
	AgentRoleCode   string     `json:"agentRoleCode" form:"agentRoleCode"`
	RolesCode       []string   `json:"rolesCode" form:"rolesCode"`
	Priority        int        `json:"priority" form:"priority"`
	Attachment      Attachment `json:"attachment" form:"attachment"`
	ActionGroups    []string   `json:"actionGroup" form:"actionGroup"`
	IsGeneralTicket bool       `json:"isGeneralTicket" form:"isGeneralTicket"`
}

// Attachment attachment struct
type Attachment struct {
	Description string   `json:"description"`
	Files       []string `json:"files"`
}

func (f *subjectForm) validate() error {
	return validator.ValidateStruct(f)
}
