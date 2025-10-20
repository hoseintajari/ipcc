package upload

import (
	"company/ipcc/aecbase/web"
	"company/ipcc/ticketing/internal/domain/upload"
	"context"
	"net/http"

	"github.com/labstack/echo/v4"
)

func uploadFiles(c echo.Context, field string) ([]echo.Map, error) {

	files, err := upload.Upload(c, field)
	if err != nil {
		return nil, err
	}
	var result []echo.Map
	for _, f := range files {
		result = append(result, f.Rest())
	}
	return result, nil

}

func loadByPath(ctx context.Context, path string) (echo.Map, error) {

	f, err := upload.LoadFileByPath(ctx, path)
	if err != nil {
		return nil, err
	}

	return f.Rest(), nil
}

func list(ctx context.Context, p *web.Pagination) ([]echo.Map, error) {

	files, err := upload.List(ctx, p)
	if err != nil {
		return nil, err
	}

	var result []echo.Map
	for _, f := range files {
		result = append(result, f.Rest())
	}

	return result, nil
}

func remove(ctx context.Context, path string) error {

	return upload.RemoveFile(ctx, path)
}

func download(ctx context.Context, path string) (string, string, error) {
	return upload.DownloadFile(ctx, path)
}

func getFile(ctx context.Context, path string) string {
	return upload.GetFile(ctx, path)
}

func getJiraFile(ctx context.Context, address string) (*http.Response, error) {
	return upload.GetJiraFile(ctx, address)
}
