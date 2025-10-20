package longpolling

import (
	"company/ipcc/contactCenter/internal/domain/longpolling"
	"context"
)

func longPolling(ctx context.Context) (any, error) {
	return longpolling.GetLongPolling(ctx)
}
