package ticket

import (
	"bytes"
	"company/ipcc/aecbase/web"
	"company/ipcc/ticketing/internal/domain/ticket"
	"context"
	"encoding/json"
	"mime/multipart"

	"github.com/labstack/echo/v4"
)

func (f *createTicketForm) createTicket(ctx context.Context) (string, error) {
	fields := make(map[string]interface{})

	if err := json.Unmarshal([]byte(f.Fields), &fields); err != nil {
		return "", err
	}
	req := new(ticket.JiraTicket)
	req.Description = f.Description
	req.Fields = fields
	req.IssueType = f.IssueType
	req.PriorityID = f.PriorityID

	return req.CreateTicket(ctx)
}

func findOneTicket(ctx context.Context, ticketKey string) (map[string]interface{}, error) {

	return ticket.GetOneTicket(ctx, ticketKey)
}

func (f *ticketListForm) listTicket(ctx context.Context, p *web.Pagination) ([]echo.Map, error) {
	req := new(ticket.TicketList)
	req.Fields = f.Fields
	req.From = f.From
	req.Priority = f.Priority
	req.Status = f.Status
	req.StatusCategory = f.StatusCategory
	req.To = f.To
	req.IssueType = f.IssueType
	req.CSV = f.CSV
	req.SLA.Name = f.SLA.Name
	req.SLA.Status = f.SLA.Status

	return req.List(ctx, p, true)
}

func (f *ticketListForm) exportTickets(ctx context.Context, p *web.Pagination) (*bytes.Buffer, error) {
	req := new(ticket.TicketList)
	req.Fields = f.Fields
	req.From = f.From
	req.Priority = f.Priority
	req.Status = f.Status
	req.StatusCategory = f.StatusCategory
	req.To = f.To
	req.IssueType = f.IssueType
	req.CSV = f.CSV
	req.SLA.Name = f.SLA.Name
	req.SLA.Status = f.SLA.Status
	return req.TicketExcelList(ctx, p)
}

func (f *updateTicketForm) updateTicket(ctx context.Context) error {
	req := new(ticket.UpdateTicket)
	req.Comment = f.Comment
	req.AssigneeToID = f.AssigneeToID
	req.AssigneeToName = f.AssigneeToName
	req.TicketKey = f.TicketKey
	req.TransitionID = f.TransitionID
	req.TransitionTo = f.TransitionTo
	return req.Update(ctx)
}

func attach(ctx context.Context, ticketKey string, files []*multipart.FileHeader) (any, error) {
	return ticket.AttachFile(ctx, ticketKey, files)
}
