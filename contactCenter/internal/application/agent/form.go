package agent

import (
	"company/ipcc/aecbase/validator"
	"company/ipcc/contactCenter/internal/domain/agent"

	"github.com/labstack/echo/v4"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type form struct {
	UserID       string `json:"userId" validate:"required"`
	Fullname     string `json:"fullname" validate:"required"`
	UUID         string `json:"uuid"`
	AgentContact string `json:"agent_contact" validate:"required"`
}

func (f *form) validate() error {
	return validator.ValidateStruct(f)
}

type agentGroupForm struct {
	Value string             `json:"value" validate:"required"`
	ID    primitive.ObjectID `json:"id"`
}

func (f *agentGroupForm) validate() error {
	if err := validator.ValidateStruct(f); err != nil {
		return err
	}
	return nil

}

func restOfAgentGroup(r agent.AgentGroup) echo.Map {
	return echo.Map{
		"id":        r.ID,
		"value":     r.Value,
		"createdAt": r.CreatedAt,
	}
}

func restOfAgentGroups(rs agent.AgentGroups) []echo.Map {
	resp := make([]echo.Map, 0)

	for _, u := range rs {
		resp = append(resp, restOfAgentGroup(u))
	}

	return resp
}
