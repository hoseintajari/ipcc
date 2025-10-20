package callforward

import (
	"company/ipcc/aecbase/web"
	"company/ipcc/contactCenter/internal/domain/callforward"
	"context"

	"github.com/labstack/echo/v4"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func restOfCallForward(c callforward.CallForward) echo.Map {
	return echo.Map{
		"id":          c.ID,
		"blind":       c.Blind,
		"extension":   c.Extension,
		"name":        c.Name,
		"type":        c.Type,
		"extensionId": c.ID,
		"createdAt":   c.CreatedAt,
	}

}

func (f *form) upsertCallForward(ctx context.Context) error {
	c := new(callforward.CallForward)
	c.Blind = f.Blind
	c.Type = f.Type
	c.Extension = f.Extension
	c.ExtensionID = f.ExtensionID
	c.Name = f.Name
	c.ID = f.ID
	return c.Upsert(ctx)
}

func listCallForward(ctx context.Context, search string, p *web.Pagination) ([]echo.Map, error) {
	cs := new(callforward.CallForwards)

	if err := cs.List(ctx, search, p); err != nil {
		return nil, err
	}

	resp := make([]echo.Map, 0)

	for i := 0; i < len(*cs); i++ {
		resp = append(resp, restOfCallForward((*cs)[i]))
	}

	return resp, nil
}

func getCallForward(ctx context.Context, id primitive.ObjectID) (echo.Map, error) {
	c := new(callforward.CallForward)
	c.ID = id

	if err := c.Get(ctx); err != nil {
		return nil, err
	}

	return restOfCallForward(*c), nil
}

func removeCallForward(ctx context.Context, id primitive.ObjectID) error {
	c := new(callforward.CallForward)
	c.ID = id

	return c.Remove(ctx)
}

func checkForCallforward(ctx context.Context, id primitive.ObjectID, destination, direction string) error {
	c := new(callforward.CallForward)
	c.ID = id

	return c.Transfer(ctx, destination, direction)
}
