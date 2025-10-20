package gamification

import (
	"company/ipcc/contactCenter/internal/domain/gamification"
	"context"
)

func getGamificationData(ctx context.Context, extension string) (any, error) {
	return gamification.GetGamificationData(ctx, extension)
}
