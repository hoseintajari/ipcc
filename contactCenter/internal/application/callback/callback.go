package callback

import (
	"company/ipcc/contactCenter/internal/domain/callback"
	"context"

	"github.com/labstack/echo/v4"
)

func rest(s *callback.Setting) echo.Map {
	return echo.Map{
		"id":            s.ID.Hex(),
		"startTime":     s.StartTime,
		"startWorkTime": s.StartWorkTime,
		"endWorkTime":   s.EndWorkTime,
		"enable":        s.Enable,
		"queueIds":      s.QueueIDs,
	}
}

func (f *form) upsertCallBack(ctx context.Context) error {
	c := &callback.Setting{
		ID:            f.ID,
		StartWorkTime: f.StartWorkTime,
		EndWorkTime:   f.EndWorkTime,
		Enable:        f.Enable,
		QueueIDs:      f.QueueIDs,
	}

	return c.Upsert(ctx)
}

func getCallBack(ctx context.Context) (echo.Map, error) {
	c := new(callback.Setting)
	err := c.Load(ctx)
	if err != nil {
		return nil, err
	}
	return rest(c), nil
}
