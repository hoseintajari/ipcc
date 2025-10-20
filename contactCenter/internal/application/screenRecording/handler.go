package screenRecording

import (
	"company/ipcc/aecbase/errors"
	"company/ipcc/aecbase/response"

	"github.com/labstack/echo/v4"
)

func uploadRecord(c echo.Context) error {
	direction := c.QueryParam("direction")
	number := c.QueryParam("number")
	f, err := c.FormFile("file")
	if err != nil {
		return response.Response{
			HTTPStatusCode: 400,
			ErrorMessage:   errors.New(errors.Unprocessable),
			DebugMessage:   err,
		}.JSON(c)
	}

	if err = insert(c.Request().Context(), f, direction, number); err != nil {
		return response.Response{
			HTTPStatusCode: 400,
			ErrorMessage:   errors.New(errors.SaveData),
			DebugMessage:   err,
		}.JSON(c)
	}
	return response.Response{
		HTTPStatusCode: 200,
		AdditionalInfo: echo.Map{"msg": "Done"},
	}.JSON(c)

}

func playScreenRecord(c echo.Context) error {

	path := c.QueryParam("file_name")

	if err := validatePath(path); err != nil {
		return response.Response{
			HTTPStatusCode: 400,
			ErrorMessage:   errors.New(errors.Validation),
			DebugMessage:   err,
		}.JSON(c)
	}

	filePath, err := get(path)
	if err != nil {
		return response.Response{
			HTTPStatusCode: 400,
			ErrorMessage:   errors.New(errors.NotFound),
			DebugMessage:   err,
		}.JSON(c)
	}

	return c.Stream(200, "video/webm", filePath)

}
