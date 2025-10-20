package batchcall

import (
	"company/ipcc/aecbase/web"
	"company/ipcc/contactCenter/internal/domain/batchcall"
	"context"
	"mime/multipart"

	"github.com/labstack/echo/v4"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func restBatchCall(b batchcall.BatchCall) echo.Map {
	return echo.Map{
		"id":             b.ID.Hex(),
		"startTime":      b.StartTime,
		"retry":          b.Retry,
		"startWorkTime":  b.StartWorkTime,
		"endWorkTime":    b.EndWorkTime,
		"isCustomerWait": b.IsCustomerWait,
		"queueId":        b.QueueID,
		"enable":         b.Enable,
		"name":           b.Name,
		"phones":         restPhones(b.Phones),
		"done":           b.Done,
	}
}
func rest(bs *batchcall.BatchCalls) []echo.Map {
	var result []echo.Map
	for _, b := range *bs {
		result = append(result, restBatchCall(b))
	}
	return result
}

func restPhones(ps batchcall.Phones) []echo.Map {
	var result []echo.Map
	for _, p := range ps {
		result = append(result, echo.Map{
			"id":          p.ID.Hex(),
			"batchCallId": p.BatchCallID.Hex(),
			"phone":       p.Phone,
			"name":        p.Name,
		})
	}
	return result
}

func (f *form) upsertBatchCall(ctx context.Context, file *multipart.FileHeader) error {

	b := new(batchcall.BatchCall)
	if f.ID == "" {
		b.StartTime = f.StartTime
		b.StartWorkTime = f.StartWorkTime
		b.EndWorkTime = f.EndWorkTime
	}
	b.Retry = f.Retry
	b.IsCustomerWait = f.IsCustomerWait
	b.QueueID = f.QueueID
	b.Enable = f.Enable
	b.Name = f.Name
	b.ID, _ = primitive.ObjectIDFromHex(f.ID)
	if err := b.Upsert(ctx, file); err != nil {
		return err
	}
	return nil

}
func deleteBatchCall(ctx context.Context, id primitive.ObjectID) error {
	b := new(batchcall.BatchCall)
	b.ID = id
	return b.Delete(ctx)
}

func loadBatchCall(ctx context.Context, id primitive.ObjectID, p *web.Pagination) (echo.Map, error) {
	b := new(batchcall.BatchCall)
	b.ID = id
	err := b.Load(ctx, p)
	return restBatchCall(*b), err
}

func listBatchCalls(ctx context.Context, p *web.Pagination) ([]echo.Map, error) {
	bs := new(batchcall.BatchCalls)
	err := bs.List(ctx, p)

	return rest(bs), err
}
