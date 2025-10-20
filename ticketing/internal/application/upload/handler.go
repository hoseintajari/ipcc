package upload

import (
	"company/ipcc/aecbase/errors"
	"company/ipcc/aecbase/response"
	"company/ipcc/aecbase/web"
	"fmt"
	"io"
	"strings"

	"github.com/labstack/echo/v4"
)

func uploadFile(c echo.Context) error {
	files, err := uploadFiles(c, "files")

	if err != nil {
		return response.Response{
			HTTPStatusCode: 400,
			ErrorMessage:   errors.New(errors.UploadFailed),
			DebugMessage:   err,
		}.JSON(c)
	}

	return response.Response{
		HTTPStatusCode: 200,
		AdditionalInfo: echo.Map{"data": files},
	}.JSON(c)
}

func loadFileByPath(c echo.Context) error {
	path := c.QueryParam("path")

	file, err := loadByPath(c.Request().Context(), path)

	if err != nil {
		return response.Response{
			HTTPStatusCode: 400,
			ErrorMessage:   errors.New(errors.NotFound),
			DebugMessage:   err,
		}.JSON(c)
	}

	return response.Response{
		HTTPStatusCode: 200,
		AdditionalInfo: echo.Map{"data": file},
	}.JSON(c)
}

func fileList(c echo.Context) error {
	p := web.NewPagination(c)

	files, err := list(c.Request().Context(), &p)

	if err != nil {
		return response.Response{
			HTTPStatusCode: 400,
			ErrorMessage:   errors.New(errors.NotFound),
			DebugMessage:   err,
		}.JSON(c)
	}

	return response.Response{
		HTTPStatusCode: 200,
		AdditionalInfo: echo.Map{"data": files, "pagination": p},
	}.JSON(c)
}

func removeFile(c echo.Context) error {
	path := c.QueryParam("path")
	err := remove(c.Request().Context(), path)

	if err != nil {
		return response.Response{
			HTTPStatusCode: 400,
			ErrorMessage:   errors.New(errors.DeleteData),
			DebugMessage:   err,
		}.JSON(c)
	}

	return response.Response{
		HTTPStatusCode: 200,
		AdditionalInfo: echo.Map{"msg": "Done"},
	}.JSON(c)
}

func downloadFile(c echo.Context) error {
	path := c.QueryParam("path")
	isJira := c.QueryParam("jira") == "true"
	if isJira && path != "" {
		res, err := getJiraFile(c.Request().Context(), path)
		if err != nil {
			return response.Response{
				HTTPStatusCode: 400,
				ErrorMessage:   errors.New(errors.NotFound),
				DebugMessage:   err,
			}.JSON(c)
		}
		urlParts := strings.Split(path, "/")
		filename := urlParts[len(urlParts)-1]
		c.Response().Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%s", filename))
		c.Response().Header().Set("Content-Type", res.Header.Get("Content-Type"))

		_, err = io.Copy(c.Response().Writer, res.Body)
		if err != nil {
			return response.Response{
				HTTPStatusCode: 400,
				ErrorMessage:   errors.New(errors.NotFound),
				DebugMessage:   err,
			}.JSON(c)
		}

		return nil
	}
	fileName, path, err := download(c.Request().Context(), path)

	if err != nil {
		return response.Response{
			HTTPStatusCode: 400,
			ErrorMessage:   errors.New(errors.NotFound),
			DebugMessage:   err,
		}.JSON(c)
	}

	return c.Attachment(path, fileName)
}

func serveFile(c echo.Context) error {
	filename := c.QueryParam("filename")
	isJira := c.QueryParam("jira") == "true"

	if isJira {
		res, err := getJiraFile(c.Request().Context(), filename)
		if err != nil {
			return response.Response{
				HTTPStatusCode: 400,
				ErrorMessage:   errors.New(errors.NotFound),
				DebugMessage:   err,
			}.JSON(c)
		}
		return c.Stream(200, res.Header.Get("Content-Type"), res.Body)
	}

	path := getFile(c.Request().Context(), filename)
	return c.File(path)
}
