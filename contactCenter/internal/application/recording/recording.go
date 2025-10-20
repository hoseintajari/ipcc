package recording

import (
	"company/ipcc/aecbase/web"
	"company/ipcc/contactCenter/internal/domain/recording"
	"context"
	"mime/multipart"

	"github.com/labstack/echo/v4"
)

func restOfRecording(r *recording.Recording) echo.Map {
	return echo.Map{
		"uuid":                  r.UUID,
		"recording_name":        r.RecordingName,
		"recording_description": r.RecordingDescription,
		"full_path":             r.FullPath,
		"play_voice_path":       r.PlayVoicePath,
	}
}

func (f *form) insert(ctx context.Context, file *multipart.FileHeader) error {

	rec := new(recording.Recording)
	rec.RecordingName = f.RecordingName
	rec.RecordingDescription = f.RecordingDescription
	return rec.Upsert(ctx, file)

}

func (f *form) update(ctx context.Context) error {
	rec := new(recording.Recording)
	rec.UUID = f.UUID
	rec.RecordingName = f.RecordingName
	rec.RecordingDescription = f.RecordingDescription
	return rec.Upsert(ctx, nil)
}

func listRecordings(ctx context.Context, p *web.Pagination, name string) ([]echo.Map, error) {
	rec := new(recording.Recordings)
	err := rec.List(ctx, p, name)
	if err != nil {
		return nil, err
	}

	var result []echo.Map
	for _, r := range *rec {
		result = append(result, restOfRecording(&r))
	}
	return result, nil
}

func getByUUID(ctx context.Context, uuid string) (echo.Map, error) {
	rec := new(recording.Recording)
	rec.UUID = uuid
	err := rec.Load(ctx)
	if err != nil {
		return nil, err
	}
	return restOfRecording(rec), nil
}

func deleteRecording(ctx context.Context, uuid string) error {
	rec := new(recording.Recording)
	rec.UUID = uuid
	return rec.Delete(ctx)
}
