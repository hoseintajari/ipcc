package domain

import (
	"company/ipcc/contactCenter/internal/domain/extension"
	"context"
)

// CreateIndex :
func CreateIndex() {
	extension.CreateHistoryIndex(context.Background())
}
