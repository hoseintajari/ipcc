package screenRecording

import (
	"bytes"
	"company/ipcc/contactCenter/internal/domain/screenRecord"
	"context"
	"mime/multipart"
)

func insert(ctx context.Context, file *multipart.FileHeader, direction, number string) error {

	return screenRecord.Save(ctx, file, direction, number)
}

func get(fileName string) (*bytes.Buffer, error) {
	return screenRecord.GetByName(fileName)
}
