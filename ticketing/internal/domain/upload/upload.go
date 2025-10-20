package upload

import (
	"company/ipcc/aecbase/errors"
	"company/ipcc/aecbase/rest"
	"company/ipcc/aecbase/uploader"
	"company/ipcc/aecbase/web"
	"company/ipcc/ticketing/config"
	"context"
	"net/http"
	"strings"

	"github.com/labstack/echo/v4"
)

// Upload : upload files
func Upload(c echo.Context, field string) ([]uploader.File, error) {

	f, err := uploader.Upload(c, field)
	return f, errors.NewByError(err)
}

// LoadFileByPath :
func LoadFileByPath(ctx context.Context, path string) (*uploader.File, error) {
	f := new(uploader.File)
	if err := f.LoadByPath(ctx, path); err != nil {
		return nil, errors.NewByError(err)
	}
	return f, nil

}

// List : list files
func List(ctx context.Context, p *web.Pagination) ([]uploader.File, error) {
	return uploader.LoadFiles(ctx, p, ""), nil
}

// RemoveFile : remove file
func RemoveFile(ctx context.Context, path string) error {
	f := new(uploader.File)
	if err := f.LoadByPath(ctx, path); err != nil {
		return errors.NewByError(err)
	}
	if err := f.Delete(ctx); err != nil {
		return errors.NewByError(err)
	}
	return nil
}

// DownloadFile : download file
func DownloadFile(ctx context.Context, path string) (string, string, error) {
	tmp := strings.Split(path, "/")
	fileName := tmp[len(tmp)-1]
	file, err := LoadFileByPath(ctx, path)
	if err == nil {
		fileName = file.OriginalName
	}
	path = config.Get().UploadPath + "/" + path

	return fileName, path, nil
}

// GetFile : get file for serve
func GetFile(ctx context.Context, path string) string {
	return uploader.GetFile(ctx, path)
}

// GetJiraFile stream jira file
func GetJiraFile(ctx context.Context, url string) (*http.Response, error) {
	req := rest.Request{}
	req.SetContext(ctx)
	req.SetMethod(http.MethodGet)
	req.SetURL(url)
	req.SetBasic(config.GetJira().Username, config.GetJira().Password)
	req.SetHeader("X-Atlassian-Token", "no-check")

	resp, err := req.Send()
	if err != nil {
		return nil, errors.NewByError(err)
	}
	return resp, nil
}
