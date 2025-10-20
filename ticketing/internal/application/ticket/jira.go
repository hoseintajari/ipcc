package ticket

import (
	"company/ipcc/ticketing/internal/domain/ticket"
	"context"
)

func issueTypes(ctx context.Context) ([]ticket.IssueType, error) {
	return ticket.GetProjectIssueTypes(ctx)
}

func projectPriority(ctx context.Context) ([]ticket.Priority, error) {
	return ticket.GetProjectPriorities(ctx)
}

func ticketTransition(ctx context.Context, ticketKey string) ([]ticket.Transition, error) {
	return ticket.GetTicketTransition(ctx, ticketKey)
}

func projectStatus(ctx context.Context, issueType string) ([]ticket.Status, error) {
	return ticket.GetProjectStatus(ctx, issueType)
}

func calendars(ctx context.Context) (any, error) {
	return ticket.GetCalendars(ctx)
}

func (form *slaForm) upsertSLA(ctx context.Context) error {

	f := new(ticket.SLACalendar)
	f.ID = form.ID
	for _, s := range form.Subjects {
		f.Subjects = append(f.Subjects, ticket.Subject{
			StatusID:    s.StatusID,
			StatusName:  s.StatusName,
			SubjectL1ID: s.SubjectL1ID,
			SubjectL2ID: s.SubjectL2ID,
			SubjectL3ID: s.SubjectL3ID,
			Duration:    s.Duration,
			CalendarID:  s.CalendarID,
			Delay:       s.Delay,
		})
	}

	return f.UpsertSLA(ctx)
}

func slaList(ctx context.Context) (any, error) {
	return ticket.List(ctx)
}

func deleteSLA(ctx context.Context, id int) error {
	return ticket.RemoveSLA(ctx, id)
}
